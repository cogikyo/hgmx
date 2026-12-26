package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/cogikyo/hgmx/clientip"
	"github.com/cogikyo/hgmx/pg"
)

const (
	sessionCookie  = "__Host-session"
	ceremonyCookie = "__Host-ceremony"
	codeCookie     = "__Host-code"
)

type session struct {
	id      pg.ID
	created time.Time
	seen    time.Time
	expires time.Time
	user    User
	paired  bool
}

func (s session) recent() bool { return !s.paired && time.Since(s.created) <= recent }

type caller struct {
	host   *host
	app    *app
	token  string
	label  *string
	paired *string
	ip     string
	invite *pg.ID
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

func cookie(name, value string, life time.Duration) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(life / time.Second),
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

func setCookie(w http.ResponseWriter, name, value string, life time.Duration) {
	http.SetCookie(w, cookie(name, value, life))
}

func remember(w http.ResponseWriter, token string, life time.Duration) {
	w.Header().Set("Cache-Control", "no-store")
	setCookie(w, sessionCookie, token, life)
	clearCodeEmail(w)
}

func forget(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	setCookie(w, sessionCookie, "", -time.Second)
	clearCodeEmail(w)
}

var cdnHeaders = [...]string{"CDN-Cache-Control", "Cloudflare-CDN-Cache-Control", "Surrogate-Control"}

// unshared keeps a Require response out of shared caches.
type unshared struct {
	http.ResponseWriter
	renewed bool
	sealed  bool
}

func (w *unshared) seal() {
	if w.sealed {
		return
	}
	w.apply()
	w.sealed = true
}

func (w *unshared) apply() {
	h := w.Header()
	for _, k := range cdnHeaders {
		h.Del(k)
	}
	if w.renewed {
		h.Set("Cache-Control", "no-store")
		return
	}
	h.Set("Cache-Control", personal(h.Values("Cache-Control")))
}

func personal(values []string) string {
	var kept []string
	set, private := false, false
	for _, v := range values {
		for _, d := range directives(v) {
			set = true
			name, _, arg := strings.Cut(d, "=")
			switch strings.ToLower(strings.TrimSpace(name)) {
			case "public", "s-maxage":
				continue
			case "private":
				if arg {
					continue
				}
				private = true
			case "no-store":
				private = private || !arg
			}
			kept = append(kept, d)
		}
	}
	switch {
	case !set:
		return "no-store"
	case !private:
		kept = slices.Insert(kept, 0, "private")
	}
	return strings.Join(kept, ", ")
}

// directives splits a Cache-Control value on commas outside quoted strings.
// It drops empty entries and a trailing entry whose quote never closes.
func directives(v string) []string {
	var out []string
	start, quoted, escaped := 0, false, false
	add := func(d string) {
		if d = strings.TrimSpace(d); d != "" {
			out = append(out, d)
		}
	}
	for i := range len(v) {
		switch c := v[i]; {
		case escaped:
			escaped = false
		case quoted && c == '\\':
			escaped = true
		case c == '"':
			quoted = !quoted
		case c == ',' && !quoted:
			add(v[start:i])
			start = i + 1
		}
	}
	if !quoted {
		add(v[start:])
	}
	return out
}

func (w *unshared) WriteHeader(code int) {
	if code >= 200 || code == http.StatusSwitchingProtocols {
		w.seal()
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *unshared) Write(b []byte) (int, error) {
	w.seal()
	return w.ResponseWriter.Write(b)
}

func (w *unshared) FlushError() error {
	if !w.sealed {
		w.apply()
	}
	err := http.NewResponseController(w.ResponseWriter).Flush()
	if !errors.Is(err, http.ErrNotSupported) {
		w.sealed = true
	}
	return err
}

func (w *unshared) Flush() { w.FlushError() }

func (w *unshared) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// alive matches sessions that still sign in; with Pair off, that excludes paired sessions.
func (a *Auth) alive(now time.Time) clause.Expr {
	if a.pair {
		return gorm.Expr("(paired IS NULL OR created > ?) AND ?", now.Add(-pairedLife), a.lifetime.alive(now))
	}
	return gorm.Expr("paired IS NULL AND ?", a.lifetime.alive(now))
}

func (a *Auth) renew(w http.ResponseWriter, r *http.Request, s session) bool {
	if s.paired {
		return false
	}
	life := a.lifetime.renewal()
	now := time.Now()
	due := now.Add(life - seenEvery)
	k, err := r.Cookie(sessionCookie)
	if !a.lifetime.Rolling || !s.expires.Before(due) || err != nil {
		return false
	}
	res := a.db.WithContext(r.Context()).Exec("UPDATE auth_sessions SET expires = ? WHERE id = ? AND expires < ? AND ?", now.Add(life), s.id, due, a.alive(now))
	if res.Error != nil {
		panic(res.Error)
	}
	if res.RowsAffected != 1 {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	setCookie(w, sessionCookie, k.Value, life)
	return true
}

func (a *Auth) see(ctx context.Context, s session) (session, error) {
	now := time.Now()
	if now.Sub(s.seen) < seenEvery {
		return s, nil
	}
	res := a.db.WithContext(ctx).Exec("UPDATE auth_sessions SET seen = ? WHERE id = ? AND seen < ? AND ?", now, s.id, now.Add(-seenEvery), a.alive(now))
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
		Paired      bool
	}
	err := db.Raw(`
SELECT s.id, s.created, s.seen, s.expires, s.paired IS NOT NULL AS paired, u.id AS user_id, coalesce(u.email, '') AS email, coalesce(u.username, '') AS username, u.created AS user_created
FROM (SELECT * FROM auth_sessions WHERE token_hash = ? AND origin = ? AND client_id IS NOT DISTINCT FROM ? AND ?) s
JOIN auth_users u ON u.id = s.user_id`,
		hash(c.token), c.host.origin, c.client(), a.alive(now)).Take(&row).Error
	s := session{id: row.ID, created: row.Created, seen: row.Seen, expires: row.Expires, paired: row.Paired, user: User{ID: row.UserID, Email: row.Email, Username: row.Username, Created: row.UserCreated}}
	return s, err
}

func (a *Auth) find(ctx context.Context, c caller) (session, bool, error) {
	if c.token == "" || a.db == nil {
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
	}
	return s, a.access(tx, c.host, s.user)
}

func startSession(tx *gorm.DB, c caller, user pg.ID) (string, error) {
	if err := end(tx, c); err != nil {
		return "", err
	}
	now := time.Now()
	life := sessionLife
	if c.paired != nil {
		life = pairedLife
	}
	t := token()
	err := tx.Exec("INSERT INTO auth_sessions (id, user_id, token_hash, origin, client_id, label, paired, created, seen, expires) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		pg.NewID(), user, hash(t), c.host.origin, c.client(), c.label, c.paired, now, now, now.Add(life)).Error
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
	err := db.Raw("SELECT id, client_id, label, paired, created, seen, expires FROM auth_sessions WHERE user_id = ? AND origin = ? AND ? ORDER BY seen DESC, id",
		user, h.origin, a.alive(now)).Scan(&rows).Error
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
