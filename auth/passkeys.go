package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"

	"github.com/cogikyo/hgmx/pg"
)

const (
	login    = "login"
	register = "register"
)

type passkey struct {
	ID           []byte
	UserID       pg.ID                        `gorm:"not null;index:auth_passkeys_user"`
	Name         string                       `gorm:"not null"`
	Credential   pg.JSON[webauthn.Credential] `gorm:"not null"`
	Created      time.Time                    `gorm:"not null"`
	Used         *time.Time
	SharedHandle []byte
}

func (passkey) TableName() string { return "auth_passkeys" }

type ceremony struct {
	ID        []byte
	Kind      string                        `gorm:"not null;check:auth_ceremonies_kind_check,kind IN ('login', 'register')"`
	Session   pg.JSON[webauthn.SessionData] `gorm:"not null"`
	UserID    *pg.ID
	Library   string    `gorm:"not null"`
	Expires   time.Time `gorm:"not null"`
	ClientID  *string   `gorm:"check:auth_ceremonies_native_scope,(client_id IS NULL AND origin IS NULL AND session_id IS NULL) OR (client_id IS NOT NULL AND origin IS NOT NULL AND ((kind = 'login' AND session_id IS NULL) OR (kind = 'register' AND session_id IS NOT NULL)))"`
	Origin    *string
	SessionID *pg.ID
}

func (ceremony) TableName() string { return "auth_ceremonies" }

func (a *Auth) verifier(c caller) *webauthn.WebAuthn {
	if c.app == nil {
		return a.wa
	}
	return c.app.wa
}

func (c caller) proves(origin string) bool {
	return c.app == nil || slices.Contains(c.app.origins, origin)
}

func (c caller) ceremonyID(t string) []byte {
	id := hash(t)
	if c.invite != nil {
		id = append(id, c.invite.UUID[:]...)
	}
	return id
}

func (a *Auth) saveCeremony(ctx context.Context, c caller, kind string, user, from *pg.ID, s *webauthn.SessionData) (string, error) {
	db := a.db.WithContext(ctx)
	if err := a.sweep(db); err != nil {
		return "", err
	}
	t := token()
	row := ceremony{ID: c.ceremonyID(t), Kind: kind, Session: pg.JSON[webauthn.SessionData]{V: *s}, UserID: user, Library: a.library, Expires: time.Now().Add(ceremonyLife)}
	if c.app != nil {
		row.ClientID, row.Origin, row.SessionID = c.client(), &c.host.origin, from
	}
	return t, db.Create(&row).Error
}

func takeCeremony(db *gorm.DB, c caller, t, kind, library string) (ceremony, bool, error) {
	var row ceremony
	q, args := "DELETE FROM auth_ceremonies WHERE id = ? AND session->>'origin' = ? AND client_id IS NULL RETURNING *", []any{c.ceremonyID(t), c.host.origin}
	if c.app != nil {
		q, args = "DELETE FROM auth_ceremonies WHERE id = ? AND origin = ? AND client_id = ? RETURNING *", append(args, c.app.id)
	}
	if err := db.Raw(q, args...).Scan(&row).Error; err != nil {
		return row, false, err
	}
	return row, row.ID != nil && row.Kind == kind && row.Library == library && time.Now().Before(row.Expires), nil
}

func (a *Auth) ceremony(w http.ResponseWriter, r *http.Request, h *host, kind string) (ceremony, bool) {
	setCookie(w, ceremonyCookie, "", -time.Second)
	cookie, err := r.Cookie(ceremonyCookie)
	if err != nil {
		return ceremony{}, false
	}
	c, ok, err := takeCeremony(a.db.WithContext(r.Context()), browser(r, h), cookie.Value, kind, a.library)
	if err != nil {
		panic(err)
	}
	return c, ok
}

func (a *Auth) beginLogin(ctx context.Context, c caller) (*protocol.CredentialAssertion, string, error) {
	var opts []webauthn.LoginOption
	if c.app == nil {
		opts = append(opts, webauthn.WithLoginOrigin(c.host.origin))
	}
	options, s, err := a.verifier(c).BeginDiscoverableLogin(opts...)
	if err != nil {
		return nil, "", err
	}
	t, err := a.saveCeremony(ctx, c, login, nil, nil, s)
	return options, t, err
}

func (a *Auth) loginBegin(w http.ResponseWriter, r *http.Request, h *host) {
	c := browser(r, h)
	if !h.begins.allow(c.ip) {
		problem(w, errThrottled)
		return
	}
	options, t, err := a.beginLogin(r.Context(), c)
	if err != nil {
		panic(err)
	}
	setCookie(w, ceremonyCookie, t, ceremonyLife)
	writeJSON(w, options)
}

// passkeyLogin answers every refused sign-in with errSignin and logs the cause.
// A specific answer would tell a visitor which passkeys are registered here.
func (a *Auth) passkeyLogin(ctx context.Context, c caller, cer ceremony, fresh bool, body io.Reader) (string, error) {
	t, err := a.checkLogin(ctx, c, cer, fresh, body)
	if _, refused := reasonOf(err); refused {
		level := slog.LevelDebug
		if fresh {
			level = slog.LevelInfo
		}
		slog.Log(ctx, level, "auth: passkey sign-in refused", "cause", err)
		return "", errSignin
	}
	return t, err
}

func (a *Auth) checkLogin(ctx context.Context, c caller, cer ceremony, fresh bool, body io.Reader) (string, error) {
	if !fresh {
		return "", errExpired
	}
	parsed, err := protocol.ParseCredentialRequestResponseBody(body)
	if err != nil {
		return "", fmt.Errorf("%w: unreadable response: %v", errSignin, err)
	}
	if !c.proves(parsed.Response.CollectedClientData.Origin) {
		return "", fmt.Errorf("%w: response from another origin", errSignin)
	}
	var t string
	err = a.loginTx(ctx, c, func(tx *gorm.DB, c caller) error {
		u := &holder{site: a.name}
		var load error
		_, cred, err := a.verifier(c).ValidatePasskeyLogin(func(id, handle []byte) (webauthn.User, error) {
			var k passkey
			if load = tx.Select("user_id").Take(&k, "id = ?", id).Error; load != nil {
				return nil, load
			}
			// Lock user before credential to avoid a cycle with account deletion.
			// KEY SHARE permits passkey removal's NO KEY UPDATE user lock.
			// Fill the username before KEY SHARE to avoid concurrent lock upgrades.
			if load = claim(tx, k.UserID); load != nil {
				return nil, load
			}
			if load = tx.Raw("SELECT "+userColumns+", handle FROM auth_users WHERE id = ? FOR KEY SHARE", k.UserID).Take(u).Error; load != nil {
				return nil, load
			}
			if load = tx.Raw("SELECT * FROM auth_passkeys WHERE id = ? AND user_id = ? FOR NO KEY UPDATE", id, u.ID).Take(&k).Error; load != nil {
				return nil, load
			}
			if k.SharedHandle != nil {
				if c.app != nil || !a.sharedOwner(c.host, u.User) {
					return nil, pg.ErrNotFound
				}
				u.Handle = k.SharedHandle
			}
			if !bytes.Equal(handle, u.Handle) {
				return nil, pg.ErrNotFound
			}
			u.creds = []webauthn.Credential{k.Credential.V}
			return u, nil
		}, cer.Session.V, parsed)
		if load != nil && !errors.Is(load, pg.ErrNotFound) {
			return load
		}
		if err != nil {
			return fmt.Errorf("%w: %v", errSignin, err)
		}
		if err := a.access(tx, c.host, u.User); err != nil {
			return err
		}
		// Validation and row-lock waits can outlive the initial expiry check.
		if !time.Now().Before(cer.Expires) {
			return errExpired
		}
		t, err = finishLogin(tx, c, u.ID, cred)
		return err
	})
	return t, err
}

func (a *Auth) loginFinish(w http.ResponseWriter, r *http.Request, h *host) {
	c, ok := a.ceremony(w, r, h, login)
	t, err := a.passkeyLogin(r.Context(), browser(r, h), c, ok, http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		problem(w, err)
		return
	}
	remember(w, t, sessionLife)
	w.WriteHeader(http.StatusNoContent)
}

func finishLogin(tx *gorm.DB, c caller, user pg.ID, cred *webauthn.Credential) (string, error) {
	res := tx.Model(&passkey{}).Where("id = ? AND user_id = ?", cred.ID, user).
		Updates(map[string]any{"credential": pg.JSON[webauthn.Credential]{V: *cred}, "used": time.Now()})
	if res.Error != nil {
		return "", res.Error
	}
	if res.RowsAffected != 1 {
		return "", pg.ErrNotFound
	}
	return startSession(tx, c, user)
}

func (a *Auth) recentSession(w http.ResponseWriter, r *http.Request, h *host) (session, bool) {
	w.Header().Set("Cache-Control", "no-store")
	s, ok := a.session(r, h)
	if !ok {
		problem(w, errStale)
		return s, false
	}
	if !a.allowed(r, h, s.user) {
		problem(w, errDenied)
		return s, false
	}
	a.touch(r, s)
	if !s.recent() {
		problem(w, a.tooOld(r.Context(), h, s.user))
		return s, false
	}
	return s, true
}

func (a *Auth) tooOld(ctx context.Context, h *host, u User) error {
	p, err := a.loadProfile(a.db.WithContext(ctx), h, u)
	switch {
	case err != nil:
		panic(err)
	case p.linkOnly:
		return errRelink
	}
	return errRecent
}

func (a *Auth) addPage(w http.ResponseWriter, r *http.Request, h *host) {
	v := PasskeyView{Next: next(r.URL.Query().Get("next"))}
	s, ok := a.signedIn(w, r, h, addURL(v.Next))
	if !ok {
		return
	}
	v.Recent = s.recent()
	if !v.Recent {
		v.LinkOnly = errors.Is(a.tooOld(r.Context(), h, s.user), errRelink)
	}
	a.passkeyPage(w, r, h, v)
}

func (a *Auth) beginAdd(ctx context.Context, c caller, s session) (*protocol.CredentialCreation, string, error) {
	u, err := a.registrationHolder(a.db.WithContext(ctx), s.user.ID)
	if err != nil {
		return nil, "", err
	}
	return a.registration(ctx, c, u, &s.id)
}

func (a *Auth) registration(ctx context.Context, c caller, u *holder, from *pg.ID) (*protocol.CredentialCreation, string, error) {
	var exclude []protocol.CredentialDescriptor
	for _, k := range u.creds {
		if compatible(k, a.rp) {
			exclude = append(exclude, k.Descriptor())
		}
	}
	opts := []webauthn.RegistrationOption{webauthn.WithExclusions(exclude)}
	if c.app == nil {
		opts = append(opts, webauthn.WithRegistrationOrigin(c.host.origin))
	}
	options, sd, err := a.verifier(c).BeginRegistration(u, opts...)
	if err != nil {
		return nil, "", err
	}
	t, err := a.saveCeremony(ctx, c, register, &u.ID, from, sd)
	return options, t, err
}

func (a *Auth) addBegin(w http.ResponseWriter, r *http.Request, h *host) {
	s, ok := a.recentSession(w, r, h)
	if !ok {
		return
	}
	c := browser(r, h)
	if !h.begins.allow(c.ip) {
		problem(w, errThrottled)
		return
	}
	options, t, err := a.beginAdd(r.Context(), c, s)
	if err != nil {
		panic(err)
	}
	setCookie(w, ceremonyCookie, t, ceremonyLife)
	writeJSON(w, options)
}

func (a *Auth) finishAdd(ctx context.Context, c caller, s session, cer ceremony, parsed *protocol.ParsedCredentialCreationData) error {
	if !c.proves(parsed.Response.CollectedClientData.Origin) {
		return errUnverified
	}
	db := a.db.WithContext(ctx)
	holder, err := a.registrationHolder(db, s.user.ID)
	if err != nil {
		return err
	}
	cred, err := a.verifier(c).CreateCredential(holder, cer.Session.V, parsed)
	if err != nil {
		return errUnverified
	}
	var name string
	var u User
	err = db.Transaction(func(tx *gorm.DB) error {
		var err error
		if u, err = hold(tx, s.user.ID); err != nil {
			return err
		}
		// Reset may have revoked the session while the ceremony was in flight.
		cur, err := a.live(tx, c, s.user.ID)
		if err != nil {
			return err
		}
		if !cur.recent() {
			return errRecent
		}
		if !time.Now().Before(cer.Expires) || cer.SessionID != nil && cur.id != *cer.SessionID {
			return errExpired
		}
		var n int64
		if err := tx.Model(&passkey{}).Where("user_id = ?", s.user.ID).Count(&n).Error; err != nil {
			return err
		}
		name = fmt.Sprintf("Passkey %d", n+1)
		return savePasskey(tx, s.user.ID, name, cred)
	})
	if errors.Is(err, pg.ErrDuplicate) {
		return errKeyExists
	}
	if err == nil {
		a.notify(a.passkeyMail(ctx, c.host, u.Email, name, true))
	}
	return err
}

func savePasskey(tx *gorm.DB, user pg.ID, name string, cred *webauthn.Credential) error {
	return tx.Create(&passkey{ID: cred.ID, UserID: user, Name: name, Credential: pg.JSON[webauthn.Credential]{V: *cred}, Created: time.Now()}).Error
}

func (a *Auth) addFinish(w http.ResponseWriter, r *http.Request, h *host) {
	c, fresh := a.ceremony(w, r, h, register)
	parsed, parseErr := protocol.ParseCredentialCreationResponseBody(http.MaxBytesReader(w, r.Body, 64<<10))
	s, ok := a.recentSession(w, r, h)
	if !ok {
		return
	}
	if !fresh || c.UserID == nil || *c.UserID != s.user.ID {
		problem(w, errExpired)
		return
	}
	if parseErr != nil {
		problem(w, errUnverified)
		return
	}
	if err := a.finishAdd(r.Context(), browser(r, h), s, c, parsed); err != nil {
		if errors.Is(err, errRecent) {
			err = a.tooOld(r.Context(), h, s.user)
		}
		problem(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func passkeyID(r *http.Request) ([]byte, bool) {
	return parsePasskeyID(r.PathValue("id"))
}

func parsePasskeyID(raw string) ([]byte, bool) {
	id, err := base64.RawURLEncoding.DecodeString(raw)
	return id, err == nil && len(id) > 0
}

func validPasskeyName(name string) bool { return name != "" && len([]rune(name)) <= 64 }

func (a *Auth) renamePasskey(ctx context.Context, c caller, user pg.ID, id []byte, raw string) error {
	name := strings.TrimSpace(raw)
	if !validPasskeyName(name) {
		return errKeyName
	}
	return a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := hold(tx, user); err != nil {
			return err
		}
		cur, err := a.live(tx, c, user)
		if err != nil {
			return err
		}
		if cur.paired {
			return errRecent
		}
		res := tx.Model(&passkey{}).Where("id = ? AND user_id = ?", id, user).Update("name", name)
		if res.Error == nil && res.RowsAffected == 0 {
			return errMissing
		}
		return res.Error
	})
}

func (a *Auth) rename(w http.ResponseWriter, r *http.Request, h *host) {
	s, ok := a.signedIn(w, r, h, accountPath)
	if !ok {
		return
	}
	err := errMissing
	if id, ok := passkeyID(r); ok {
		err = a.renamePasskey(r.Context(), browser(r, h), s.user.ID, id, r.FormValue("name"))
	}
	if a.refused(w, r, h, s, err) {
		return
	}
	toAccount(w, r)
}

func (a *Auth) removePasskey(ctx context.Context, c caller, user pg.ID, id []byte) error {
	var name string
	var u User
	err := a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		if u, err = hold(tx, user); err != nil {
			return err
		}
		if _, err := a.live(tx, c, user); err != nil {
			return err
		}
		var k passkey
		err = tx.Where("id = ? AND user_id = ?", id, user).Take(&k).Error
		if errors.Is(err, pg.ErrNotFound) {
			return errMissing
		}
		if err != nil {
			return err
		}
		n, err := a.methods(tx, c.host, u)
		if err != nil {
			return err
		}
		if a.usable(c.host, u, k) && n <= 1 {
			return errLast
		}
		name = k.Name
		return tx.Delete(&passkey{}, "id = ? AND user_id = ?", id, user).Error
	})
	if err == nil {
		a.notify(a.passkeyMail(ctx, c.host, u.Email, name, false))
	}
	return err
}

func (a *Auth) remove(w http.ResponseWriter, r *http.Request, h *host) {
	s, ok := a.signedIn(w, r, h, accountPath)
	if !ok {
		return
	}
	id, ok := passkeyID(r)
	var err error
	switch {
	case !ok:
		err = errMissing
	case !s.recent():
		err = errRecent
	default:
		err = a.removePasskey(r.Context(), browser(r, h), s.user.ID, id)
	}
	if a.refused(w, r, h, s, err) {
		return
	}
	toAccount(w, r)
}

func encodeID(id []byte) string { return base64.RawURLEncoding.EncodeToString(id) }

func (a *Auth) sharedOwner(h *host, u User) bool {
	_, found := unowned(a.hosts)
	return !found && h.owners.has(u.Email)
}

func (a *Auth) usable(h *host, u User, k passkey) bool {
	return (k.SharedHandle == nil || a.sharedOwner(h, u)) && compatible(k.Credential.V, a.rp)
}

func compatible(c webauthn.Credential, rp string) bool {
	var obj protocol.AttestationObject
	if err := webauthncbor.Unmarshal(c.Attestation.Object, &obj); err != nil || len(obj.RawAuthData) < 32 {
		return false
	}
	sum := sha256.Sum256([]byte(rp))
	return bytes.Equal(obj.RawAuthData[:32], sum[:])
}
