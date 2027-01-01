package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/cogikyo/hgmx/clientip"
	"github.com/cogikyo/hgmx/mail"
	"github.com/cogikyo/hgmx/pg"
)

const (
	signin = "signin"
	link   = "link"
	verify = "verify"

	sendsPerMinute = 1
	sendsPerHour   = 5
	triesPerCode   = 5
	triesPerDay    = 10
)

var digits = regexp.MustCompile(`^[0-9]{6}$`)

func parseCode(raw string) (string, bool) {
	guess := strings.Join(strings.Fields(raw), "")
	return guess, digits.MatchString(guess)
}

type code struct {
	ID        pg.ID
	Origin    string
	Email     string    `gorm:"not null;index:auth_codes_email,priority:1"`
	Purpose   string    `gorm:"not null;check:auth_codes_purpose_check,purpose IN ('signin', 'link', 'verify')"`
	Mac       []byte    `gorm:"not null"`
	Attempts  int       `gorm:"type:integer;not null;default:0"`
	Created   time.Time `gorm:"not null;index:auth_codes_email,priority:2;index:auth_codes_created"`
	Expires   time.Time `gorm:"not null"`
	Consumed  *time.Time
	SessionID *pg.ID
	UserID    *pg.ID `gorm:"index:auth_codes_user"`
}

func (code) TableName() string { return "auth_codes" }

func mac(key []byte, id pg.ID, purpose, email, secret string) []byte {
	m := hmac.New(sha256.New, key)
	fmt.Fprintf(m, "%s\x00%s\x00%s\x00%s", id, purpose, email, secret)
	return m.Sum(nil)
}

func mailSecret(key []byte, c code) string {
	return base64.RawURLEncoding.EncodeToString(mac(key, c.ID, "mail", c.subject(), ""))
}

func (c code) subject() string {
	s := c.Origin + "\x00" + c.Email
	for _, id := range []*pg.ID{c.SessionID, c.UserID} {
		if id != nil {
			s += "\x00" + id.String()
		}
	}
	return s
}

func newCode(tx *gorm.DB, key []byte, c code, secret string, life time.Duration) (code, error) {
	now := time.Now()
	c.ID, c.Created, c.Expires = pg.NewID(), now, now.Add(life)
	c.Mac = mac(key, c.ID, c.Purpose, c.subject(), secret)
	return c, tx.Create(&c).Error
}

func revokeCodes(tx *gorm.DB, u User) error {
	return tx.Exec("UPDATE auth_codes SET consumed = ? WHERE (user_id = ? OR email = ? AND email <> '') AND consumed IS NULL", time.Now(), u.ID, u.Email).Error
}

func throttled(q *gorm.DB, origin, purpose string) (bool, error) {
	now := time.Now()
	var n struct{ Minute, Hour int }
	err := q.Table("auth_codes").
		Select("count(*) FILTER (WHERE created > ?) AS minute, count(*) AS hour", now.Add(-time.Minute)).
		Where("origin = ? AND purpose = ? AND created > ?", origin, purpose, now.Add(-time.Hour)).
		Scan(&n).Error
	return n.Minute >= sendsPerMinute || n.Hour >= sendsPerHour, err
}

func (a *Auth) issueCode(ctx context.Context, h *host, email string, compose func(pin, ticket string) mail.Message) error {
	var pin, ticket string
	var u User
	db := a.db.WithContext(ctx)
	if err := a.sweep(db); err != nil {
		return err
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := lock(tx, email); err != nil {
			return err
		}
		limited, err := throttled(tx.Where("email = ?", email), h.origin, signin)
		if err != nil {
			return err
		}
		if limited {
			return errTooSoon
		}
		// The join returns a row even for unknown addresses, so timing does not give them away.
		if err := tx.Raw("SELECT "+userColumns+" FROM (SELECT) AS one LEFT JOIN auth_users ON email = ?", email).Scan(&u).Error; err != nil {
			return err
		}
		d, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
		if err != nil {
			return err
		}
		pin = fmt.Sprintf("%06d", d.Int64())
		// Undelivered codes keep unknown and refused addresses on the same rate-accounting path.
		c, err := newCode(tx, a.key, code{Origin: h.origin, Email: email, Purpose: signin}, pin, codeLife)
		ticket = c.ID.String() + "." + mailSecret(a.key, c)
		return err
	})
	if err != nil {
		return err
	}
	// Compose unconditionally so timing does not reveal whether the address can sign in.
	m := compose(pin, ticket)
	if h.mode == Open || u.Email != "" && h.admits(u) {
		a.notify(m)
	}
	return nil
}

type verdict int

const (
	accepted verdict = iota
	wrong
	stale
	exhausted
	taken
	unknown
	linked
	denied
)

type verified struct {
	verdict  verdict
	user     User
	token    string
	passkeys bool
}

func enter(tx *gorm.DB, c caller, email string) (verified, error) {
	u, err := findUser(tx, email)
	if errors.Is(err, pg.ErrNotFound) && c.host.mode == Open {
		u, err = createUser(tx, email)
	}
	if errors.Is(err, pg.ErrNotFound) {
		return verified{verdict: stale}, nil
	}
	if err != nil {
		return verified{verdict: stale}, err
	}
	return admit(tx, c, u)
}

func admit(tx *gorm.DB, c caller, u User) (verified, error) {
	v := verified{verdict: stale}
	if !c.host.admits(u) {
		return verified{verdict: denied, user: u}, errDenied
	}
	if err := claim(tx, u.ID); err != nil {
		return v, err
	}
	if err := tx.Raw("SELECT EXISTS (SELECT 1 FROM auth_passkeys WHERE user_id = ?)", u.ID).Scan(&v.passkeys).Error; err != nil {
		return v, err
	}
	var err error
	v.token, err = startSession(tx, c, u.ID)
	v.verdict, v.user = accepted, u
	return v, err
}

func (a *Auth) checkCode(ctx context.Context, k caller, email, guess string) (verified, error) {
	var v verified
	err := a.loginTx(ctx, k, func(tx *gorm.DB, k caller) error {
		if err := lock(tx, email); err != nil {
			return err
		}
		now := time.Now()
		var tries int
		err := tx.Raw("SELECT coalesce(sum(attempts), 0) FROM auth_codes WHERE email = ? AND purpose = ? AND created > ?",
			email, signin, now.Add(-retention)).Scan(&tries).Error
		if err != nil {
			return err
		}
		if tries >= triesPerDay {
			v.verdict = exhausted
			return nil
		}
		var c code
		err = tx.Where("origin = ? AND email = ? AND purpose = ? AND created > ?", k.host.origin, email, signin, now.Add(-retention)).
			Order("created DESC, id DESC").Take(&c).Error
		if errors.Is(err, pg.ErrNotFound) {
			v.verdict = stale
			return nil
		}
		if err != nil {
			return err
		}
		if c.Consumed != nil || !now.Before(c.Expires) || c.Attempts >= triesPerCode {
			v.verdict = stale
			return nil
		}
		if !hmac.Equal(c.Mac, mac(a.key, c.ID, signin, c.subject(), guess)) {
			v.verdict = wrong
			return tx.Exec("UPDATE auth_codes SET attempts = attempts + 1 WHERE id = ?", c.ID).Error
		}
		if err := tx.Exec("UPDATE auth_codes SET consumed = ? WHERE id = ?", now, c.ID).Error; err != nil {
			return err
		}
		v, err = enter(tx, k, email)
		return err
	})
	if err == nil && v.passkeys {
		a.notify(a.signedInMail(ctx, k.host, email))
	}
	return v, admitted(err)
}

func (v verified) codeErr() error {
	switch v.verdict {
	case accepted:
		return nil
	case denied:
		return errDenied
	case wrong:
		return errWrongCode
	case exhausted:
		return errExhausted
	}
	return errOldCode
}

func admitted(err error) error {
	if errors.Is(err, errDenied) {
		return nil
	}
	return err
}

var (
	errMoved = errors.New("auth: the account's email changed; run the command again")
	errKeyed = errors.New("auth: the owner already has a passkey")
)

type linkKind int

const (
	operatorLink linkKind = iota
	resetLink
	enrollLink
)

func (k linkKind) life() time.Duration {
	if k == enrollLink {
		return enrollLife
	}
	return linkLife
}

func issueLink(ctx context.Context, db *gorm.DB, key []byte, h *host, email string, want *pg.ID, kind linkKind) (string, User, error) {
	secret := rand.Text()
	var id pg.ID
	var u User
	db = db.WithContext(ctx)
	if err := sweep(db, library()); err != nil {
		return "", u, err
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := lock(tx, email); err != nil {
			return err
		}
		var err error
		if want != nil {
			u, err = hold(tx, *want)
			if errors.Is(err, pg.ErrNotFound) || err == nil && u.Email != email {
				return errMoved
			}
		} else {
			u, err = findUser(tx, email)
			if errors.Is(err, pg.ErrNotFound) {
				u, err = createUser(tx, email)
			}
			if err == nil {
				u, err = hold(tx, u.ID)
			}
		}
		if err != nil {
			return err
		}
		if !h.admits(u) {
			return errDenied
		}
		switch kind {
		case resetLink:
			for _, q := range []string{"DELETE FROM auth_passkeys WHERE user_id = ?", flowsOf, "DELETE FROM auth_sessions WHERE user_id = ?", "DELETE FROM auth_ceremonies WHERE user_id = ?", "DELETE FROM auth_identities WHERE user_id = ?", "DELETE FROM auth_grants WHERE user_id = ?"} {
				if err := tx.Exec(q, u.ID).Error; err != nil {
					return err
				}
			}
			if err := revokeCodes(tx, u); err != nil {
				return err
			}
		case enrollLink:
			ok, err := keyless(tx, u.ID)
			if err != nil {
				return err
			}
			if !ok {
				return errKeyed
			}
		}
		c, err := newCode(tx, key, code{Origin: h.origin, Email: u.Email, Purpose: link, UserID: &u.ID}, secret, kind.life())
		id = c.ID
		return err
	})
	return id.String() + "." + secret, u, err
}

func parseLink(raw string) (pg.ID, string, bool) {
	idText, secret, _ := strings.Cut(raw, ".")
	id, err := pg.ParseID(idText)
	return id, secret, err == nil && secret != ""
}

// spend consumes link id when secret opens it; callers hold its address lock.
func (a *Auth) spend(tx *gorm.DB, h *host, id pg.ID, secret string) (code, bool, error) {
	var c code
	// Reset may have consumed the link while we waited for the address lock.
	err := tx.Raw("SELECT * FROM auth_codes WHERE id = ? AND origin = ? FOR UPDATE", id, h.origin).Take(&c).Error
	if errors.Is(err, pg.ErrNotFound) {
		return c, false, nil
	}
	if err != nil {
		return c, false, err
	}
	now := time.Now()
	if !a.opens(h, c, secret, now) {
		return c, false, nil
	}
	return c, true, tx.Exec("UPDATE auth_codes SET consumed = ? WHERE id = ?", now, c.ID).Error
}

func (a *Auth) opens(h *host, c code, secret string, now time.Time) bool {
	var valid bool
	if c.Purpose == signin {
		valid = h.mode.codes() && hmac.Equal([]byte(secret), []byte(mailSecret(a.key, c)))
	} else {
		valid = hmac.Equal(c.Mac, mac(a.key, c.ID, c.Purpose, c.subject(), secret))
	}
	return valid && c.Consumed == nil && now.Before(c.Expires)
}

func (a *Auth) redeem(ctx context.Context, r *http.Request, h *host, raw string) (verified, bool, error) {
	v := verified{verdict: stale}
	id, secret, ok := parseLink(raw)
	if !ok {
		return v, false, nil
	}
	db := a.db.WithContext(ctx)
	var c code
	if err := db.Raw("SELECT * FROM auth_codes WHERE id = ? AND origin = ?", id, h.origin).Scan(&c).Error; err != nil {
		return v, false, err
	}
	mailed := c.Purpose == signin
	if !mailed && (c.Purpose != link || c.UserID == nil) || !a.opens(h, c, secret, time.Now()) {
		return v, mailed, nil
	}
	err := a.loginTx(ctx, browser(r, h), func(tx *gorm.DB, k caller) error {
		if err := lock(tx, c.Email); err != nil {
			return err
		}
		var u User
		if !mailed {
			var err error
			if u, err = hold(tx, *c.UserID); err != nil {
				return err
			}
		}
		c, ok, err := a.spend(tx, h, id, secret)
		if err != nil || !ok {
			return err
		}
		if mailed {
			v, err = enter(tx, k, c.Email)
		} else {
			v, err = admit(tx, k, u)
		}
		return err
	})
	if errors.Is(err, pg.ErrNotFound) {
		return verified{verdict: stale}, mailed, nil
	}
	if err != nil || v.verdict != accepted {
		return v, mailed, admitted(err)
	}
	if err := a.sweep(db); err != nil {
		slog.ErrorContext(ctx, "auth: sweep after sign-in link failed", "err", err)
	}
	if mailed && v.passkeys {
		a.notify(a.signedInMail(ctx, h, v.user.Email))
	}
	return v, mailed, nil
}

func codeEmail(r *http.Request) (string, bool) {
	k, err := r.Cookie(codeCookie)
	if err != nil {
		return "", false
	}
	b, err := base64.RawURLEncoding.Strict().DecodeString(k.Value)
	if err != nil {
		return "", false
	}
	return parseEmail(string(b))
}

func setCodeEmail(w http.ResponseWriter, email string) {
	setCookie(w, codeCookie, base64.RawURLEncoding.EncodeToString([]byte(email)), codeLife)
}

func clearCodeEmail(w http.ResponseWriter) {
	setCookie(w, codeCookie, "", -time.Second)
}

func keepCodeEmail(w http.ResponseWriter, r *http.Request, email string) {
	if held, _ := codeEmail(r); held != email {
		setCodeEmail(w, email)
	}
}

func (a *Auth) showCode(w http.ResponseWriter, r *http.Request, h *host) {
	if !h.mode.codes() {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()
	to := next(q.Get("next"))
	email, ok := codeEmail(r)
	if !ok {
		h.toForm(w, r, signinPath, to, nil)
		return
	}
	a.codePage(w, r, h, CodeView{
		Email: email, Next: to, Open: h.mode == Open, Problem: problemText(q.Get("problem")),
		Link: h.googleNeedsEmail && q.Get("link") == googleKind,
	})
}

func (a *Auth) sendCode(w http.ResponseWriter, r *http.Request, h *host) {
	if !h.mode.codes() {
		http.NotFound(w, r)
		return
	}
	to := next(r.FormValue("next"))
	email, ok := parseEmail(r.FormValue("email"))
	if !ok {
		h.toForm(w, r, signinPath, to, errBadEmail)
		return
	}
	if !h.sends.allow(clientip.From(r)) {
		h.toForm(w, r, signinPath, to, errThrottled)
		return
	}
	err := a.issueCode(r.Context(), h, email, func(pin, ticket string) mail.Message {
		return a.codeMail(r.Context(), email, pin, h.origin+"/auth/link?"+url.Values{"next": {to}}.Encode()+"#"+ticket)
	})
	if err == nil {
		setCodeEmail(w, email)
	} else {
		keepCodeEmail(w, r, email)
	}
	h.toForm(w, r, codePath, to, err)
}

func (a *Auth) verifyCode(w http.ResponseWriter, r *http.Request, h *host) {
	if !h.mode.codes() {
		http.NotFound(w, r)
		return
	}
	to := next(r.FormValue("next"))
	email, ok := parseEmail(r.FormValue("email"))
	if !ok {
		h.toForm(w, r, signinPath, to, errBadEmail)
		return
	}
	fail := func(err error) {
		keepCodeEmail(w, r, email)
		h.toForm(w, r, codePath, to, err)
	}
	guess, ok := parseCode(r.FormValue("code"))
	if !ok {
		fail(errBadCode)
		return
	}
	if !h.verifies.allow(clientip.From(r)) {
		fail(errThrottled)
		return
	}
	res, err := a.checkCode(r.Context(), browser(r, h), email, guess)
	if err != nil {
		panic(err)
	}
	switch err := res.codeErr(); {
	case err == nil:
		remember(w, res.token, sessionLife)
		if h.googleNeedsEmail && r.PostForm.Get("link") == googleKind {
			s, ok, err := a.find(r.Context(), caller{host: h, token: res.token})
			if err != nil {
				panic(err)
			}
			if !ok {
				toSignin(w, r, h, to)
				return
			}
			a.startFlow(w, r, h, link, &s.id, to)
			return
		}
		http.Redirect(w, r, to, http.StatusSeeOther)
	case errors.Is(err, errDenied):
		clearCodeEmail(w)
		a.forbid(w, r, h, res.user)
	default:
		fail(err)
	}
}

func (a *Auth) showLink(w http.ResponseWriter, r *http.Request, h *host) {
	a.linkPage(w, r, h, http.StatusOK, next(r.URL.Query().Get("next")), "")
}

func (a *Auth) redeemLink(w http.ResponseWriter, r *http.Request, h *host) {
	v, mailed, err := a.redeem(r.Context(), r, h, r.FormValue("token"))
	if err != nil {
		panic(err)
	}
	switch v.verdict {
	case accepted:
	case denied:
		clearCodeEmail(w)
		a.forbid(w, r, h, v.user)
		return
	default:
		a.linkPage(w, r, h, http.StatusNotFound, next(r.FormValue("next")), "This link has expired or was already used. Ask for a new one.")
		return
	}
	to := addURL("/")
	if mailed {
		to = next(r.FormValue("next"))
	}
	remember(w, v.token, sessionLife)
	http.Redirect(w, r, to, http.StatusSeeOther)
}
