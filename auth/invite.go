package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/cogikyo/hgmx/pg"
)

const (
	invitePath    = prefix + "invite"
	invitePurpose = "guest"
)

// GuestAccess checks the site's roster using only the supplied database handle.
// Return false for a missing or revoked account and propagate database errors.
// Revocation is permanent for that user ID.
type GuestAccess struct {
	Pending  func(db *gorm.DB, user pg.ID) (bool, error) // Read an unexpired pending invitation.
	Activate func(tx *gorm.DB, user pg.ID) (bool, error) // Return true only if the update enrolled one pending guest.
	Allow    func(db *gorm.DB, user pg.ID) (bool, error) // Read enrolled guests FOR SHARE, ignoring invitation expiry.
	Next     string                                      // Local path after registration.
}

type GuestInvite struct {
	UserID  pg.ID
	URL     string // Secret, origin-relative link with the token in its fragment.
	Expires time.Time
}

// ErrInviteRefused means the request cannot issue or accept an invitation.
var ErrInviteRefused = errors.New("auth: invitation refused")

func (a *Auth) access(db *gorm.DB, h *host, u User) error {
	if h.admits(u) {
		return nil
	}
	if a.guests != nil && u.Email == "" {
		ok, err := a.guests.Allow(db, u.ID)
		if err != nil || ok {
			return err
		}
	}
	return errDenied
}

func (a *Auth) allowed(r *http.Request, h *host, u User) bool {
	if a.guests == nil {
		return h.admits(u)
	}
	err := a.access(a.db.WithContext(r.Context()), h, u)
	if err != nil && !errors.Is(err, errDenied) {
		panic(err)
	}
	return err == nil
}

// InviteGuest creates an account and a one-use, 24-hour registration link.
// Only an owner POST from a session not started by pairing can invite.
// The record callback saves the pending guest in tx or rolls back on error.
func (a *Auth) InviteGuest(r *http.Request, record func(tx *gorm.DB, user pg.ID, expires time.Time) error) (GuestInvite, error) {
	h, ok := a.host(r)
	if !ok || a.guests == nil || r.Method != http.MethodPost || record == nil || a.db == nil {
		return GuestInvite{}, ErrInviteRefused
	}
	var out GuestInvite
	err := a.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		s, err := a.lookup(tx, browser(r, h))
		if errors.Is(err, pg.ErrNotFound) {
			return ErrInviteRefused
		}
		if err != nil {
			return err
		}
		if s.paired || !h.owners.has(s.user.Email) {
			return ErrInviteRefused
		}
		u, err := createNamed(tx, "guest")
		if err != nil {
			return err
		}
		now := time.Now().UTC().Truncate(time.Microsecond)
		secret := rand.Text()
		c := code{ID: pg.NewID(), Origin: h.origin, Purpose: link, UserID: &u.ID, Created: now, Expires: now.Add(24 * time.Hour)}
		c.Mac = mac(a.key, c.ID, invitePurpose, c.subject(), secret)
		if err := tx.Create(&c).Error; err != nil {
			return err
		}
		out = GuestInvite{UserID: u.ID, URL: invitePath + "#" + c.ID.String() + "." + secret, Expires: c.Expires}
		return record(tx, u.ID, c.Expires)
	})
	if err != nil {
		return GuestInvite{}, err
	}
	return out, nil
}

func (a *Auth) showInvite(w http.ResponseWriter, r *http.Request, h *host) {
	a.page(w, r, h, http.StatusOK, "Guest invitation", root("invite", h.views.Invite(InviteView{Next: a.guests.Next}), a.script))
}

func (a *Auth) invitation(db *gorm.DB, h *host, raw string) (code, error) {
	id, secret, ok := parseLink(raw)
	if !ok {
		return code{}, ErrInviteRefused
	}
	var c code
	err := db.Where("id = ? AND origin = ? AND purpose = ? AND consumed IS NULL", id, h.origin, link).Take(&c).Error
	if errors.Is(err, pg.ErrNotFound) {
		return code{}, ErrInviteRefused
	}
	if err != nil {
		return code{}, err
	}
	if c.UserID == nil || !time.Now().Before(c.Expires) || !hmac.Equal(c.Mac, mac(a.key, c.ID, invitePurpose, c.subject(), secret)) {
		return code{}, ErrInviteRefused
	}
	return c, nil
}

func (a *Auth) invitee(db *gorm.DB, user pg.ID) (*holder, error) {
	u, err := loadHolder(db, a.name, "id", user)
	if errors.Is(err, pg.ErrNotFound) || err == nil && (u.Email != "" || len(u.creds) != 0) {
		return nil, ErrInviteRefused
	}
	return u, err
}

func (a *Auth) inviteBegin(w http.ResponseWriter, r *http.Request, h *host) {
	c := browser(r, h)
	if !h.begins.allow(c.ip) {
		problem(w, errThrottled)
		return
	}
	var req struct{ Token string }
	if a.db == nil || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil {
		problem(w, ErrInviteRefused)
		return
	}
	db := a.db.WithContext(r.Context())
	inv, err := a.invitation(db, h, req.Token)
	if err != nil {
		problem(w, err)
		return
	}
	u, err := a.invitee(db, *inv.UserID)
	if err != nil {
		problem(w, err)
		return
	}
	ok, err := a.guests.Pending(db, u.ID)
	if err != nil {
		panic(err)
	}
	if !ok || !time.Now().Before(inv.Expires) {
		problem(w, ErrInviteRefused)
		return
	}
	c.invite = &inv.ID
	options, t, err := a.registration(r.Context(), c, u, nil)
	if err != nil {
		panic(err)
	}
	setCookie(w, ceremonyCookie, t, ceremonyLife)
	writeJSON(w, options)
}

func (a *Auth) inviteFinish(w http.ResponseWriter, r *http.Request, h *host) {
	c := browser(r, h)
	if !h.verifies.allow(c.ip) {
		problem(w, errThrottled)
		return
	}
	setCookie(w, ceremonyCookie, "", -time.Second)
	k, err := r.Cookie(ceremonyCookie)
	if err != nil || a.db == nil {
		problem(w, errExpired)
		return
	}
	var req struct {
		Token      string
		Credential json.RawMessage
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req) != nil {
		problem(w, errUnverified)
		return
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(req.Credential)
	if err != nil {
		problem(w, errUnverified)
		return
	}
	var t string
	err = a.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		inv, err := a.invitation(tx.Clauses(clause.Locking{Strength: "UPDATE"}), h, req.Token)
		if err != nil {
			return err
		}
		c.invite = &inv.ID
		cer, ok, err := takeCeremony(tx, c, k.Value, register, a.library)
		if err != nil {
			return err
		}
		if !ok || cer.UserID == nil || *cer.UserID != *inv.UserID {
			return errExpired
		}
		if _, err := hold(tx, *inv.UserID); err != nil {
			return err
		}
		u, err := a.invitee(tx, *inv.UserID)
		if err != nil {
			return err
		}
		cred, err := a.wa.CreateCredential(u, cer.Session.V, parsed)
		if err != nil {
			return errUnverified
		}
		ok, err = a.guests.Activate(tx, u.ID)
		if err != nil {
			return err
		}
		if !ok {
			return ErrInviteRefused
		}
		if err := savePasskey(tx, u.ID, "Passkey 1", cred); err != nil {
			if errors.Is(err, pg.ErrDuplicate) {
				return errKeyExists
			}
			return err
		}
		if t, err = startSession(tx, c, u.ID); err != nil {
			return err
		}
		if err := tx.Model(&inv).Update("consumed", time.Now()).Error; err != nil {
			return err
		}
		now := time.Now()
		if !now.Before(inv.Expires) {
			return ErrInviteRefused
		}
		if !now.Before(cer.Expires) {
			return errExpired
		}
		return nil
	})
	if err != nil {
		problem(w, err)
		return
	}
	remember(w, t, sessionLife)
	w.WriteHeader(http.StatusNoContent)
}
