package auth

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/cogikyo/hgmx/mail"
	"github.com/cogikyo/hgmx/render"
	"github.com/cogikyo/hgmx/server"
	"github.com/cogikyo/hgmx/telemetry"
)

func owners(User) bool { return true }

func private(t *testing.T, a *Auth) *Gate {
	t.Helper()
	for _, h := range a.hosts {
		h.allow = owners
	}
	return a.Private()
}

func site(g *Gate, mux *http.ServeMux, log slog.Handler) http.Handler {
	return server.Site{Version: "test", Telemetry: telemetry.Disabled(log), Gate: g.Wrap}.Handler(mux)
}

func leak(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "private") }

func TestPrivateRefusesConfig(t *testing.T) {
	for name, edit := range map[string]func(*Config){
		"nil Allow":  func(c *Config) { c.Hosts[1].Allow = nil },
		"Invite":     func(c *Config) { c.Hosts[0].Mode = Invite },
		"Google":     func(c *Config) { c.Google = buyerConfig().Hosts[0].Google },
		"App.Google": func(c *Config) { c.Hosts[0].Apps = appConfig().Hosts[0].Apps[:1] },
	} {
		t.Run(name, func(t *testing.T) {
			c := config()
			for i := range c.Hosts {
				c.Hosts[i].Allow = owners
			}
			edit(&c)
			a, err := New(nil, &mail.Queue{}, c)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				msg, _ := recover().(string)
				if msg == "" {
					t.Error("Private accepted the config")
				} else if name == "App.Google" && (!strings.Contains(msg, name) || !strings.Contains(msg, iosID)) {
					t.Errorf("Private panic %q, want App.Google and %s", msg, iosID)
				}
			}()
			a.Private()
		})
	}
}

func TestGateRefusesEveryRegistration(t *testing.T) {
	a, err := New(nil, nil, config())
	if err != nil {
		t.Fatal(err)
	}
	g := private(t, a)
	g.Exempt("GET /assets/", http.HandlerFunc(leak))

	strip := http.NewServeMux()
	strip.HandleFunc("GET /doc", leak)
	nested := http.NewServeMux()
	nested.HandleFunc("GET /nested", leak)
	nested.HandleFunc("GET /assets/secret", leak)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /raw", leak)
	mux.HandleFunc("POST /assets/upload", leak)
	mux.Handle("/strip/", http.StripPrefix("/strip", strip))
	mux.Handle("/", nested)
	h := site(g, mux, slog.DiscardHandler)

	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/raw", http.StatusSeeOther},
		{"GET", "/strip/doc", http.StatusSeeOther},
		{"GET", "/nested", http.StatusSeeOther},
		{"POST", "/assets/upload", http.StatusSeeOther},
		{"GET", "/assets/../raw", http.StatusSeeOther},
		{"GET", "/assets/app.css", http.StatusOK},
		{"GET", "/auth/signin", http.StatusOK},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Host = "example.com"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s %s signed out = %d, want %d", tc.method, tc.path, w.Code, tc.want)
		}
		if tc.want == http.StatusSeeOther && !strings.HasPrefix(w.Header().Get("Location"), signinPath+"?") {
			t.Errorf("%s %s signed out went to %q, want sign-in", tc.method, tc.path, w.Header().Get("Location"))
		}
	}
	if got := g.Patterns(); len(got) != 1 || got[0] != "GET /assets/" {
		t.Errorf("Patterns() = %q, want only the site's exemption", got)
	}
}

func TestSigninReloadsHtmx(t *testing.T) {
	a, err := New(nil, nil, config())
	if err != nil {
		t.Fatal(err)
	}
	h := site(private(t, a), http.NewServeMux(), slog.DiscardHandler)
	signin := func(next string) string { return signinPath + "?" + url.Values{"next": {next}}.Encode() }
	for _, tc := range []struct {
		name, method, path string
		header             map[string]string
		code               int
		to                 string
	}{
		{"plain", "GET", "/docs?q=a", nil, http.StatusSeeOther, signin("/docs?q=a")},
		{"boosted", "GET", "/docs?q=a", map[string]string{"HX-Request": "true", "HX-Boosted": "true", "HX-Current-URL": apex + "/home"}, http.StatusNoContent, signin("/docs?q=a")},
		{"widget", "POST", "/docs/save", map[string]string{"HX-Request": "true", "HX-Current-URL": apex + "/docs?q=a#top"}, http.StatusNoContent, signin("/docs?q=a")},
		{"widget on another origin", "POST", "/docs/save", map[string]string{"HX-Request": "true", "HX-Current-URL": "https://evil.example/docs"}, http.StatusNoContent, signin("/docs/save")},
		{"widget on an unsafe path", "POST", "/docs/save", map[string]string{"HX-Request": "true", "HX-Current-URL": apex + "//evil.example/docs"}, http.StatusNoContent, signin("/docs/save")},
		{"boosted form", "POST", "/docs/save", map[string]string{"HX-Request": "true", "HX-Boosted": "true", "HX-Current-URL": apex + "/docs?q=a"}, http.StatusNoContent, signin("/docs?q=a")},
		{"history restore", "GET", "/docs", map[string]string{"HX-History-Restore-Request": "true"}, http.StatusNoContent, signin("/docs")},
		{"boosted sign-in", "GET", signin("/docs"), map[string]string{"HX-Request": "true", "HX-Boosted": "true"}, http.StatusNoContent, signin("/docs")},
		{"stale page on account", "GET", accountPath, map[string]string{"HX-Request": "true", "HGMX-Version": "old"}, http.StatusNoContent, accountPath},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		for k, v := range tc.header {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		got := w.Header().Get("HX-Redirect")
		if tc.code == http.StatusSeeOther {
			got = w.Header().Get("Location")
		}
		if w.Code != tc.code || got != tc.to || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d to %q with Cache-Control %q, want %d to %q no-store", tc.name, w.Code, got, w.Header().Get("Cache-Control"), tc.code, tc.to)
		}
	}
}

func TestRequireCache(t *testing.T) {
	a := setup(t)
	u, err := createUser(a.db, "op@example.com")
	if err != nil {
		t.Fatal(err)
	}
	cookie := signedIn(t, a, apex, u.ID)
	set := func(k, v string) func(http.ResponseWriter) {
		return func(w http.ResponseWriter) { w.Header().Set(k, v) }
	}
	for _, tc := range []struct {
		name   string
		header func(http.ResponseWriter)
		serve  func(http.ResponseWriter)
		want   string
	}{
		{name: "none", want: "no-store"},
		{name: "empty", header: set("Cache-Control", " "), want: "no-store"},
		{name: "public immutable", header: set("Cache-Control", "public, immutable"), want: "private, immutable"},
		{name: "s-maxage", header: set("Cache-Control", "max-age=60, s-maxage=600"), want: "private, max-age=60"},
		{name: "case and spacing", header: set("Cache-Control", " Public ,S-MAXAGE=9,Max-Age=60 "), want: "private, Max-Age=60"},
		{name: "private max-age", header: set("Cache-Control", "private, max-age=60"), want: "private, max-age=60"},
		{name: "no-store", header: set("Cache-Control", "no-store"), want: "no-store"},
		{name: "near-miss names", header: set("Cache-Control", "publicity, no-stored"), want: "private, publicity, no-stored"},
		{name: "CDN-Cache-Control", header: set("CDN-Cache-Control", "max-age=600"), want: "no-store"},
		{name: "Cloudflare-CDN-Cache-Control", header: set("Cloudflare-CDN-Cache-Control", "max-age=600"), want: "no-store"},
		{name: "Surrogate-Control", header: set("Surrogate-Control", "max-age=600"), want: "no-store"},
		{name: "empty return", header: set("Cache-Control", "public, max-age=60"), serve: func(http.ResponseWriter) {}, want: "private, max-age=60"},
		{name: "explicit status", header: set("Cache-Control", "public"), serve: func(w http.ResponseWriter) { w.WriteHeader(http.StatusAccepted) }, want: "private"},
		{name: "flush", header: set("Cache-Control", "public, max-age=5"), serve: func(w http.ResponseWriter) {
			if err := http.NewResponseController(w).Flush(); err != nil {
				t.Errorf("flush: %v", err)
			}
			w.Header().Set("Cache-Control", "public")
			io.WriteString(w, "private")
		}, want: "private, max-age=5"},
	} {
		h := a.Require(Anyone, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if tc.header != nil {
				tc.header(w)
			}
			if tc.serve != nil {
				tc.serve(w)
				return
			}
			io.WriteString(w, "private")
		}))
		r := httptest.NewRequest("GET", "/", nil)
		r.Host = "example.com"
		r.AddCookie(cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		res := w.Result()
		if got := res.Header.Values("Cache-Control"); len(got) != 1 || got[0] != tc.want {
			t.Errorf("%s: Cache-Control %q, want %q", tc.name, got, tc.want)
		}
		for _, k := range cdnHeaders {
			if v := res.Header.Get(k); v != "" {
				t.Errorf("%s: %s %q survived", tc.name, k, v)
			}
		}
	}

	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "example.com"
	w := httptest.NewRecorder()
	a.Require(Anyone, http.HandlerFunc(leak)).ServeHTTP(w, r)
	if w.Code != http.StatusSeeOther || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("signed out: %d with Cache-Control %q, want 303 no-store", w.Code, w.Header().Get("Cache-Control"))
	}
}

func TestGatedRoutePattern(t *testing.T) {
	a := setup(t)
	u, err := createUser(a.db, "op@example.com")
	if err != nil {
		t.Fatal(err)
	}
	cookie := signedIn(t, a, apex, u.ID)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /pages/{id}", leak)
	var log bytes.Buffer
	h := site(private(t, a), mux, slog.NewTextHandler(&log, nil))

	r := httptest.NewRequest("GET", "/pages/7", nil)
	r.Host = "example.com"
	r.AddCookie(cookie)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("signed-in GET /pages/7 = %d, want 200", w.Code)
	}
	if !strings.Contains(log.String(), `pattern="GET /pages/{id}"`) {
		t.Errorf("access log %q missing the gated route's pattern", log.String())
	}
}

func TestPersonal(t *testing.T) {
	for in, want := range map[string]string{
		`private="Set-Cookie", max-age=60`:              `private, max-age=60`,
		`no-cache="X-Foo, private, X-Bar", max-age=60`:  `private, no-cache="X-Foo, private, X-Bar", max-age=60`,
		`no-cache="X-Foo, no-store, X-Bar", max-age=60`: `private, no-cache="X-Foo, no-store, X-Bar", max-age=60`,
		`public="a, b", max-age=60`:                     `private, max-age=60`,
		`no-store=0, max-age=60`:                        `private, no-store=0, max-age=60`,
		`no-cache="a\", public", max-age=1`:             `private, no-cache="a\", public", max-age=1`,
		`max-age=60, no-cache="a, public`:               `private, max-age=60`,
		`Private, max-age=60`:                           `Private, max-age=60`,
		`no-store`:                                      `no-store`,
	} {
		if got := personal([]string{in}); got != want {
			t.Errorf("personal(%q) = %q, want %q", in, got, want)
		}
	}
}

// hints records each header block a handler sends, including informational ones.
type hints struct {
	header http.Header
	codes  []int
	sent   []http.Header
	final  bool
}

func (w *hints) Header() http.Header { return w.header }

func (w *hints) WriteHeader(code int) {
	if w.final {
		return
	}
	w.codes = append(w.codes, code)
	w.sent = append(w.sent, w.header.Clone())
	w.final = code >= 200
}

func (w *hints) Write(b []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	return len(b), nil
}

func TestRequireInformational(t *testing.T) {
	a := setup(t)
	u, err := createUser(a.db, "op@example.com")
	if err != nil {
		t.Fatal(err)
	}
	cookie := signedIn(t, a, apex, u.ID)
	serve := func(handler http.HandlerFunc) *hints {
		r := httptest.NewRequest("GET", "/", nil)
		r.Host = "example.com"
		r.AddCookie(cookie)
		w := &hints{header: http.Header{}}
		a.Require(Anyone, handler).ServeHTTP(w, r)
		return w
	}

	w := serve(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Link", "</a.css>; rel=preload")
		w.WriteHeader(http.StatusEarlyHints)
		if err := render.HTML(w, r, http.StatusOK, templ.Raw("hi")); err != nil {
			t.Error(err)
		}
	})
	if len(w.codes) != 2 || w.codes[0] != http.StatusEarlyHints || w.codes[1] != http.StatusOK {
		t.Fatalf("codes %v, want [103 200]", w.codes)
	}
	if got := w.sent[0].Values("Cache-Control"); len(got) != 0 {
		t.Errorf("103 Cache-Control %q, want none", got)
	}
	if got := w.sent[1].Get("Cache-Control"); got != "private, no-cache" {
		t.Errorf("200 after 103 Cache-Control %q, want private, no-cache", got)
	}

	w = serve(func(w http.ResponseWriter, _ *http.Request) {
		if err := http.NewResponseController(w).Flush(); !errors.Is(err, http.ErrNotSupported) {
			t.Errorf("flush err %v, want ErrNotSupported", err)
		}
		w.Header().Set("Cache-Control", "public, max-age=5")
		io.WriteString(w, "private")
	})
	if got := w.sent[0].Get("Cache-Control"); got != "private, max-age=5" {
		t.Errorf("after an unsupported flush Cache-Control %q, want private, max-age=5", got)
	}
}

func TestRequireRefusalNoStore(t *testing.T) {
	a, err := New(nil, nil, config())
	if err != nil {
		t.Fatal(err)
	}
	gated := a.Require(Anyone, http.HandlerFunc(leak))
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=60")
		gated.ServeHTTP(w, r)
	})
	for host, want := range map[string]int{"example.com": http.StatusSeeOther, "unknown.example": http.StatusMisdirectedRequest} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s signed out: %d with Cache-Control %q, want %d no-store", host, w.Code, w.Header().Get("Cache-Control"), want)
		}
	}
}
