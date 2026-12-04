package auth

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const day = 24 * time.Hour

func gated(t *testing.T, a *Auth, cookie *http.Cookie, cache string) *http.Response {
	t.Helper()
	h := a.Require(Anyone, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if cache != "" {
			w.Header().Set("Cache-Control", cache)
		}
		io.WriteString(w, "private")
	}))
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "example.com"
	r.AddCookie(cookie)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Result()
}

func served(res *http.Response) bool {
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode == http.StatusOK && string(b) == "private"
}

func renewed(res *http.Response) *http.Cookie {
	for _, k := range res.Cookies() {
		if k.Name == sessionCookie {
			return k
		}
	}
	return nil
}

func aged(t *testing.T, a *Auth, cookie *http.Cookie, created, seen time.Duration) {
	t.Helper()
	now := time.Now()
	err := a.db.Exec("UPDATE auth_sessions SET created = ?, expires = ?, seen = ? WHERE token_hash = ?",
		now.Add(-created), now.Add(sessionLife-created), now.Add(-seen), hash(cookie.Value)).Error
	if err != nil {
		t.Fatal(err)
	}
}

func stored(t *testing.T, a *Auth, cookie *http.Cookie) (seen, expires time.Time) {
	t.Helper()
	var row sessionTable
	if err := a.db.Where("token_hash = ?", hash(cookie.Value)).Take(&row).Error; err != nil {
		t.Fatal(err)
	}
	return row.Seen, row.Expires
}

func TestSessionLifetime(t *testing.T) {
	a := setup(t)
	u, err := createUser(a.db, "op@example.com")
	if err != nil {
		t.Fatal(err)
	}
	cookie := signedIn(t, a, apex, u.ID)
	for _, c := range []struct {
		name          string
		lifetime      Sessions
		created, seen time.Duration
		ok            bool
	}{
		{"default used within 30 days", Sessions{}, 60 * day, 29 * day, true},
		{"default unused 31 days", Sessions{}, 60 * day, 31 * day, false},
		{"default past 90 days", Sessions{}, 100 * day, time.Hour, false},
		{"idle used inside", Sessions{Idle: 10 * day}, 20 * day, 9 * day, true},
		{"idle unused past", Sessions{Idle: 10 * day}, 20 * day, 11 * day, false},
		{"rolling past 90 days", Sessions{Idle: 90 * day, Rolling: true}, 200 * day, day, true},
		{"rolling unused past", Sessions{Idle: 90 * day, Rolling: true}, 200 * day, 91 * day, false},
	} {
		a.lifetime = c.lifetime
		aged(t, a, cookie, c.created, c.seen)
		if got := served(gated(t, a, cookie, "")); got != c.ok {
			t.Errorf("%s: served %v, want %v", c.name, got, c.ok)
		}
	}

	cfg := config()
	cfg.Sessions.Idle = 23 * time.Hour
	if _, err := New(a.db, nil, cfg); err == nil {
		t.Error("New accepted an Idle under a day")
	}
}

func TestRenewal(t *testing.T) {
	a := setup(t)
	a.lifetime = Sessions{Idle: 90 * day, Rolling: true}
	u, err := createUser(a.db, "op@example.com")
	if err != nil {
		t.Fatal(err)
	}
	cookie := signedIn(t, a, apex, u.ID)
	public := "public, max-age=31536000"

	aged(t, a, cookie, 89*day, 10*time.Minute)
	res := gated(t, a, cookie, public)
	if !served(res) || res.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("renewing request: Cache-Control %q, want the handler's public header replaced by no-store", res.Header.Get("Cache-Control"))
	}
	if k := renewed(res); k == nil || k.Value != cookie.Value || k.MaxAge != int((90*day).Seconds()) {
		t.Errorf("legacy row near its end: session cookie %v, want the same token with a 90-day Max-Age", k)
	}
	if _, expires := stored(t, a, cookie); time.Until(expires) < 89*day {
		t.Errorf("renewal left expires at %v", expires)
	}

	res = gated(t, a, cookie, "")
	if !served(res) || res.Header.Get("Cache-Control") != "no-store" || renewed(res) != nil {
		t.Errorf("next request: Cache-Control %q, cookie %v; want no-store and no cookie", res.Header.Get("Cache-Control"), renewed(res))
	}
	if res = gated(t, a, cookie, public); res.Header.Get("Cache-Control") != "private, max-age=31536000" {
		t.Errorf("non-renewing request: handler Cache-Control became %q, want it kept as private", res.Header.Get("Cache-Control"))
	}

	aged(t, a, cookie, 89*day, 2*time.Hour)
	seen, expires := stored(t, a, cookie)
	at(a, apex).allow = func(User) bool { return false }
	res = gated(t, a, cookie, "")
	at(a, apex).allow = nil
	if res.StatusCode != http.StatusForbidden || renewed(res) != nil {
		t.Errorf("refused user: status %d, cookie %v; want 403 and no cookie", res.StatusCode, renewed(res))
	}
	if s, e := stored(t, a, cookie); !s.Equal(seen) || !e.Equal(expires) {
		t.Error("refused user moved seen or expires")
	}

	aged(t, a, cookie, 200*day, 91*day)
	res = gated(t, a, cookie, "")
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Cache-Control") != "no-store" || renewed(res) != nil {
		t.Errorf("expired session: status %d, Cache-Control %q, cookie %v; want 303 no-store and no cookie",
			res.StatusCode, res.Header.Get("Cache-Control"), renewed(res))
	}

	aged(t, a, cookie, 89*day, time.Hour)
	s, err := a.lookup(a.db, caller{host: at(a, apex), token: cookie.Value})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.db.Exec("DELETE FROM auth_sessions WHERE id = ?", s.id).Error; err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(cookie)
	if a.renew(w, r, s) || w.Header().Get("Set-Cookie") != "" {
		t.Error("renewal of a row deleted after lookup set a cookie")
	}
}
