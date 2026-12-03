package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"slices"
	"time"

	"gorm.io/gorm"

	"github.com/cogikyo/hgmx/clientip"
	"github.com/cogikyo/hgmx/pg"
)

const (
	sessionCookie  = "__Host-session"
	ceremonyCookie = "__Host-ceremony"
)

type session struct {
	id      pg.ID
	created time.Time
	seen    time.Time
	expires time.Time
	user    User
}

func (s session) recent() bool { return time.Since(s.created) <= recent }

type caller struct {
	host  *host
	app   *app
	token string
	label *string
	ip    string
}

func browser(r *http.Request, h *host) caller {
	c := caller{host: h, ip: clientip.From(r)}
	if k, err := r.Cookie(sessionCookie); err == nil {
		c.token = k.Value
	}
	return c
}

func (c caller) client() *string {
	if c.app == nil {
		return nil
	}
	return &c.app.id
}

func token() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func setCookie(w http.ResponseWriter, name, value string, life time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(life / time.Second),
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func remember(w http.ResponseWriter, token string, life time.Duration) {
	w.Header().Set("Cache-Control", "no-store")
	setCookie(w, sessionCookie, token, life)
}

func forget(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	setCookie(w, sessionCookie, "", -time.Second)
}

type uncached struct {
	http.ResponseWriter
}

func (w *uncached) mark() { w.Header().Set("Cache-Control", "no-store") }

func (w *uncached) WriteHeader(code int) {
	w.mark()
	w.ResponseWriter.WriteHeader(code)
}

func (w *uncached) Write(b []byte) (int, error) {
	w.mark()
	return w.ResponseWriter.Write(b)
}

func (w *uncached) FlushError() error {
	w.mark()
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *uncached) Flush() { w.FlushError() }

func (w *uncached) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (a *Auth) renew(w http.ResponseWriter, r *http.Request, s session) *uncached {
	life := a.lifetime.renewal()
	now := time.Now()
	due := now.Add(life - seenEvery)
	k, err := r.Cookie(sessionCookie)
	if !a.lifetime.Rolling || !s.expires.Before(due) || err != nil {
		return nil
	}
	res := a.db.WithContext(r.Context()).Exec("UPDATE auth_sessions SET expires = ? WHERE id = ? AND expires < ? AND ?", now.Add(life), s.id, due, a.lifetime.alive(now))
	if res.Error != nil {
		panic(res.Error)
	}
	if res.RowsAffected != 1 {
		return nil
	}
	remember(w, k.Value, life)
	return &uncached{w}
}

func (a *Auth) see(ctx context.Context, s session) (session, error) {
	now := time.Now()
	if now.Sub(s.seen) < seenEvery {
		return s, nil
	}
	res := a.db.WithContext(ctx).Exec("UPDATE auth_sessions SET seen = ? WHERE id = ? AND seen < ? AND ?", now, s.id, now.Add(-seenEvery), a.lifetime.alive(now))
	if res.RowsAffected == 1 {
		s.seen = now
	}
	return s, res.Error
}

func (a *Auth) touch(r *http.Request, s session) session {
	s, err := a.see(r.Context(), s)
	if err != nil {
		panic(err)
	}
	return s
}

func (a *Auth) lookup(db *gorm.DB, c caller) (session, error) {
	if c.token == "" {
		return session{}, pg.ErrNotFound
	}
	now := time.Now()
	var row struct {
		ID          pg.ID
		Created     time.Time
		Seen        time.Time
		Expires     time.Time
		UserID      pg.ID
		Email       string
		Username    string
		UserCreated time.Time
	}
	err := db.Raw(`
SELECT s.id, s.created, s.seen, s.expires, u.id AS user_id, coalesce(u.email, '') AS email, coalesce(u.username, '') AS username, u.created AS user_created
FROM auth_sessions s JOIN auth_users u ON u.id = s.user_id
WHERE s.token_hash = ? AND s.origin = ? AND s.client_id IS NOT DISTINCT FROM ? AND ?`,
		hash(c.token), c.host.origin, c.client(), a.lifetime.alive(now)).Take(&row).Error
	s := session{id: row.ID, created: row.Created, seen: row.Seen, expires: row.Expires, user: User{ID: row.UserID, Email: row.Email, Username: row.Username, Created: row.UserCreated}}
	return s, err
}

func (a *Auth) find(ctx context.Context, c caller) (session, bool, error) {
	if c.token == "" {
		return session{}, false, nil
	}
	db := a.db.WithContext(ctx)
	s, err := a.lookup(db, c)
	if errors.Is(err, pg.ErrNotFound) {
		return session{}, false, nil
	}
	if err != nil {
		return session{}, false, err
	}
	return s, true, nil
}

func checked(r *http.Request, h *host) (session, bool) {
	c, ok := r.Context().Value(sessionKey{}).(cached)
	return c.session, ok && c.host == h
}

func (a *Auth) session(r *http.Request, h *host) (session, bool) {
	if s, ok := checked(r, h); ok {
		return s, true
	}
	s, ok, err := a.find(r.Context(), browser(r, h))
	if err != nil {
		panic(err)
	}
	return s, ok
}

func (a *Auth) current(tx *gorm.DB, c caller, user pg.ID) (session, bool, error) {
	s, err := a.lookup(tx, c)
	if errors.Is(err, pg.ErrNotFound) {
		return session{}, false, nil
	}
	return s, err == nil && s.user.ID == user, err
}

func (a *Auth) live(tx *gorm.DB, c caller, user pg.ID) (session, error) {
	s, ok, err := a.current(tx, c, user)
	switch {
	case err != nil:
		return s, err
	case !ok:
		return s, errStale
	case !c.host.admits(s.user):
		return s, errDenied
	}
	return s, nil
}

func startSession(tx *gorm.DB, c caller, user pg.ID) (string, error) {
	if err := end(tx, c); err != nil {
		return "", err
	}
	now := time.Now()
	t := token()
	err := tx.Exec("INSERT INTO auth_sessions (id, user_id, token_hash, origin, client_id, label, created, seen, expires) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		pg.NewID(), user, hash(t), c.host.origin, c.client(), c.label, now, now, now.Add(sessionLife)).Error
	return t, err
}

func end(db *gorm.DB, c caller) error {
	if c.token == "" {
		return nil
	}
	return db.Exec("DELETE FROM auth_sessions WHERE token_hash = ? AND origin = ? AND client_id IS NOT DISTINCT FROM ?", hash(c.token), c.host.origin, c.client()).Error
}

func (a *Auth) signout(w http.ResponseWriter, r *http.Request, h *host) {
	if c := browser(r, h); c.token != "" {
		if err := end(a.db.WithContext(r.Context()), c); err != nil {
			panic(err)
		}
	}
	forget(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *Auth) signoutOthers(w http.ResponseWriter, r *http.Request, h *host) {
	s, ok := a.signedIn(w, r, h, accountPath)
	if !ok {
		return
	}
	err := a.revoke(r.Context(), browser(r, h), s.user.ID, nil)
	if a.refused(w, r, h, s, err) {
		return
	}
	toAccount(w, r)
}

func (a *Auth) sessions(db *gorm.DB, h *host, user pg.ID) ([]sessionTable, error) {
	var rows []sessionTable
	now := time.Now()
	err := db.Raw("SELECT id, client_id, label, created, seen, expires FROM auth_sessions WHERE user_id = ? AND origin = ? AND ? ORDER BY seen DESC, id",
		user, h.origin, a.lifetime.alive(now)).Scan(&rows).Error
	return slices.DeleteFunc(rows, func(r sessionTable) bool { return r.ClientID != nil && a.apps[*r.ClientID] == nil }), err
}

func (a *Auth) revoke(ctx context.Context, c caller, user pg.ID, id *pg.ID) error {
	return a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := hold(tx, user); err != nil {
			return err
		}
		cur, err := a.live(tx, c, user)
		if err != nil {
			return err
		}
		if id == nil {
			return tx.Exec("DELETE FROM auth_sessions WHERE user_id = ? AND origin = ? AND id <> ?", user, c.host.origin, cur.id).Error
		}
		res := tx.Exec("DELETE FROM auth_sessions WHERE user_id = ? AND origin = ? AND id = ?", user, c.host.origin, *id)
		if res.Error == nil && res.RowsAffected == 0 {
			return errMissing
		}
		return res.Error
	})
}
