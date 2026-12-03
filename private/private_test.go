package private

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/cogikyo/hgmx/auth"
	"github.com/cogikyo/hgmx/server"
	"github.com/cogikyo/hgmx/telemetry"
)

const testOrigin = "http://lab.localhost:8080"

func operatorAuth(t *testing.T) *auth.Auth {
	t.Helper()
	var a *auth.Auth
	var err error
	a, err = auth.New(nil, nil, auth.Config{
		Name: "probe",
		Key:  []byte(strings.Repeat("k", 32)),
		Hosts: []auth.Host{{
			Origin: testOrigin,
			Mode:   auth.Operator,
			Allow:  func(auth.User) bool { return true },
			Layout: func(r *http.Request, title string, body templ.Component) templ.Component {
				_, _ = a.User(r)
				return body
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func wrap(mux *server.Mux) http.Handler {
	return server.Site{
		Version:   "test",
		Telemetry: telemetry.Disabled(slog.DiscardHandler),
	}.Handler(mux.ServeMux())
}

func open(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("secret"))
}

func redirectGate(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/auth/signin?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
	})
}

func authSite(t *testing.T, origin string) Site {
	t.Helper()
	a := operatorAuth(t)
	app := http.NewServeMux()
	app.HandleFunc("GET /{$}", open)

	mux := server.NewMux()
	mux.HandleFunc("GET /assets/", open)
	mux.HandleFunc("GET /favicon.ico", open)
	mux.Handle("/julie/", a.Require(auth.Anyone, http.HandlerFunc(open)))
	mux.Handle("GET /pages/{id}/links", a.Require(auth.Anyone, http.HandlerFunc(open)))
	mux.Handle("GET /files/{rest...}", a.Require(auth.Anyone, http.HandlerFunc(open)))
	mux.Handle("GET /home/{$}", a.Require(auth.Anyone, http.HandlerFunc(open)))

	site := mux.Sub()
	a.Mount(site.ServeMux())
	site.Handle("/", a.Require(auth.Anyone, app))
	mux.Handle("/", site)

	return Site{
		Handler: wrap(mux),
		Mux:     mux,
		Origin:  origin,
		Public:  []string{"GET /assets/", "GET /favicon.ico"},
	}
}

func TestCheck(t *testing.T) {
	cases := []struct {
		name  string
		build func(t *testing.T) Site
		want  []string
	}{
		{
			name:  "real auth operator with Require passes",
			build: func(t *testing.T) Site { return authSite(t, testOrigin) },
		},
		{
			name: "ungated root route fails",
			build: func(t *testing.T) Site {
				s := authSite(t, testOrigin)
				s.Mux.HandleFunc("GET /leak", open)
				return s
			},
			want: []string{"GET /leak: GET /leak answered 200 OK signed out"},
		},
		{
			name: "ungated sub route beside gate fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				site := mux.Sub()
				site.HandleFunc("GET /share", open)
				site.Handle("/", redirectGate(http.HandlerFunc(open)))
				mux.Handle("/", site)
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{"GET /share: GET /share answered 200 OK signed out"},
		},
		{
			name: "ungated sub route listed in Public passes",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				site := mux.Sub()
				site.HandleFunc("GET /share", open)
				site.Handle("/", redirectGate(http.HandlerFunc(open)))
				mux.Handle("/", site)
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin, Public: []string{"GET /share"}}
			},
		},
		{
			name: "404 fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /missing/{id}", http.NotFound)
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{"GET /missing/{id}: GET /missing/hgmx-private answered 404 Not Found signed out"},
		},
		{
			name: "204 with HX-Redirect fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /htmx", func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("HX-Redirect", "/auth/signin")
					w.WriteHeader(http.StatusNoContent)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{"GET /htmx: GET /htmx answered 204 No Content signed out"},
		},
		{
			name: "401 and 403 pass",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /api/unauth", func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusUnauthorized)
				})
				mux.HandleFunc("POST /api/forbid", func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
		},
		{
			name: "303 with external host fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /evil", func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, "https://evil.example/auth/signin", http.StatusSeeOther)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{`GET /evil: GET /evil answered 303 to "https://evil.example/auth/signin" signed out`},
		},
		{
			name: "methodless route gated on GET but open on POST fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("/hook/", func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodGet {
						redirectGate(nil).ServeHTTP(w, r)
						return
					}
					open(w, r)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{"/hook/: POST /hook/hgmx-private answered 200 OK signed out"},
		},
		{
			name: "stale Public entry fails",
			build: func(t *testing.T) Site {
				s := authSite(t, testOrigin)
				s.Public = append(s.Public, "GET /gone")
				return s
			},
			want: []string{`public "GET /gone": not registered`},
		},
		{
			name: "wrong Origin host fails with 421",
			build: func(t *testing.T) Site {
				a := operatorAuth(t)
				mux := server.NewMux()
				mux.Handle("GET /only", a.Require(auth.Anyone, http.HandlerFunc(open)))
				return Site{Handler: wrap(mux), Mux: mux, Origin: "http://other.localhost:8080"}
			},
			want: []string{"GET /only: GET /only answered 421 Misdirected Request signed out"},
		},
		{
			name: "unparseable Origin fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.Handle("GET /only", redirectGate(nil))
				return Site{Handler: wrap(mux), Mux: mux, Origin: "://bad"}
			},
			want: []string{`invalid origin "://bad"`},
		},
		{
			name: "empty mux fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{"no routes recorded"},
		},
		{
			name: "literal sibling shadowing wildcard probe fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.Handle("GET /a/{id}", redirectGate(nil))
				mux.Handle("GET /a/hgmx-private", redirectGate(nil))
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{"GET /a/{id}: GET /a/hgmx-private: probe does not match"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := check(tc.build(t))
			if len(got) != len(tc.want) {
				t.Fatalf("got %d failures %q, want %d %q", len(got), got, len(tc.want), tc.want)
			}
			for i := range tc.want {
				if !strings.Contains(got[i], tc.want[i]) {
					t.Errorf("failure[%d] = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestNilDBSigninAndHelper(t *testing.T) {
	s := authSite(t, testOrigin)
	Test(t, s)

	var log bytes.Buffer
	h := server.Site{
		Version:   "test",
		Telemetry: telemetry.Disabled(slog.NewTextHandler(&log, nil)),
	}.Handler(s.Mux.ServeMux())
	r := httptest.NewRequest(http.MethodGet, "/auth/signin", nil)
	r.Host = "lab.localhost:8080"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /auth/signin signed out with nil db = %d, want 200", w.Code)
	}
	if !strings.Contains(log.String(), `pattern="GET /auth/signin"`) {
		t.Errorf("access log %q missing sub-mux pattern", log.String())
	}
}
