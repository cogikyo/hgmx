package private

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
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
			want: []string{
				"GET /leak: GET /leak answered 200 OK signed out",
				"GET /leak: HEAD /leak answered 200 OK signed out",
			},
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
			want: []string{
				"GET /share: GET /share answered 200 OK signed out",
				"GET /share: HEAD /share answered 200 OK signed out",
			},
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
			want: []string{
				"GET /missing/{id}: GET /missing/hgmx-private answered 404 Not Found signed out",
				"GET /missing/{id}: HEAD /missing/hgmx-private answered 404 Not Found signed out",
			},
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
			want: []string{
				"GET /htmx: GET /htmx answered 204 No Content signed out",
				"GET /htmx: HEAD /htmx answered 204 No Content signed out",
			},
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
			want: []string{
				`GET /evil: GET /evil answered 303 to "https://evil.example/auth/signin" signed out`,
				`GET /evil: HEAD /evil answered 303 to "https://evil.example/auth/signin" signed out`,
			},
		},
		{
			name: "methodless route gated on GET but open on POST fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("/hook/{id}", func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						redirectGate(nil).ServeHTTP(w, r)
						return
					}
					open(w, r)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{"/hook/{id}: POST /hook/hgmx-private answered 200 OK signed out"},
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
			want: []string{
				"GET /only: GET /only answered 421 Misdirected Request signed out",
				"GET /only: HEAD /only answered 421 Misdirected Request signed out",
			},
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
			want: []string{
				"GET /a/{id}: GET /a/hgmx-private: probe does not match",
				"GET /a/{id}: HEAD /a/hgmx-private: probe does not match",
			},
		},
		{
			name: "unrelated all-403 handler fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /secret", open)
				deny := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})
				return Site{Handler: deny, Mux: mux, Origin: testOrigin}
			},
			want: []string{"Handler does not serve Mux"},
		},
		{
			name: "prefixed sub under http.StripPrefix fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				deny := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusForbidden)
				})
				sub := mux.Sub()
				sub.HandleFunc("GET /document", open)
				sub.Handle("/", deny)
				mux.Handle("/nested/", http.StripPrefix("/nested", sub))
				mux.Handle("/", deny)
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{
				"/nested/: GET /nested/hgmx-private: route dispatched with rewritten path",
				"/nested/: HEAD /nested/hgmx-private: route dispatched with rewritten path",
				"/nested/: POST /nested/hgmx-private: route dispatched with rewritten path",
				"/nested/: PUT /nested/hgmx-private: route dispatched with rewritten path",
				"/nested/: PATCH /nested/hgmx-private: route dispatched with rewritten path",
				"/nested/: DELETE /nested/hgmx-private: route dispatched with rewritten path",
				"/nested/: GET /nested/: route dispatched with rewritten path",
				"/nested/: HEAD /nested/: route dispatched with rewritten path",
				"/nested/: POST /nested/: route dispatched with rewritten path",
				"/nested/: PUT /nested/: route dispatched with rewritten path",
				"/nested/: PATCH /nested/: route dispatched with rewritten path",
				"/nested/: DELETE /nested/: route dispatched with rewritten path",
			},
		},
		{
			name: "HEAD open on GET pattern fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /doc", func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodHead {
						open(w, r)
						return
					}
					redirectGate(nil).ServeHTTP(w, r)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{"GET /doc: HEAD /doc answered 200 OK signed out"},
		},
		{
			name: "PUT and DELETE open on methodless pattern fail",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("/item/{id}", func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodPut || r.Method == http.MethodDelete {
						open(w, r)
						return
					}
					redirectGate(nil).ServeHTTP(w, r)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{
				"/item/{id}: PUT /item/hgmx-private answered 200 OK signed out",
				"/item/{id}: DELETE /item/hgmx-private answered 200 OK signed out",
			},
		},
		{
			name: "open bare trailing-slash subtree root fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /tree/", func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/tree/" {
						open(w, r)
						return
					}
					redirectGate(nil).ServeHTTP(w, r)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{
				"GET /tree/: GET /tree/ answered 200 OK signed out",
				"GET /tree/: HEAD /tree/ answered 200 OK signed out",
			},
		},
		{
			name: "open bare multi-segment subtree root fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /files/{rest...}", func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/files/" {
						open(w, r)
						return
					}
					redirectGate(nil).ServeHTTP(w, r)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{
				"GET /files/{rest...}: GET /files/ answered 200 OK signed out",
				"GET /files/{rest...}: HEAD /files/ answered 200 OK signed out",
			},
		},
		{
			name: "303 with private body fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /leak303", func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, "/auth/signin", http.StatusSeeOther)
					fmt.Fprint(w, "private content")
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{
				"GET /leak303: GET /leak303 answered 303 with unexpected body signed out",
				"GET /leak303: HEAD /leak303 answered 303 with unexpected body signed out",
			},
		},
		{
			name: "late Location header edit fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /late", func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Location", "/wrong")
					w.WriteHeader(http.StatusSeeOther)
					w.Header().Set("Location", "/auth/signin")
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{
				`GET /late: GET /late answered 303 to "/wrong" signed out`,
				`GET /late: HEAD /late answered 303 to "/wrong" signed out`,
			},
		},
		{
			name: "encoded slash in Location fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /enc", func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Location", "/auth%2Fsignin")
					w.WriteHeader(http.StatusSeeOther)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{
				`GET /enc: GET /enc answered 303 to "/auth%2Fsignin" signed out`,
				`GET /enc: HEAD /enc answered 303 to "/auth%2Fsignin" signed out`,
			},
		},
		{
			name: "multiple Location headers fail",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /multi-loc", func(w http.ResponseWriter, r *http.Request) {
					w.Header().Add("Location", "/auth/signin")
					w.Header().Add("Location", "https://evil.example")
					w.WriteHeader(http.StatusSeeOther)
				})
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{
				"GET /multi-loc: GET /multi-loc answered 303 with 2 Location headers signed out",
				"GET /multi-loc: HEAD /multi-loc answered 303 with 2 Location headers signed out",
			},
		},
		{
			name: "ambiguous Public entry fails",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				sub := mux.Sub()
				sub.HandleFunc("GET /share", open)
				sub.Handle("/", redirectGate(nil))
				mux.HandleFunc("GET /share", open)
				mux.Handle("/", sub)
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin, Public: []string{"GET /share"}}
			},
			want: []string{`public "GET /share": matches 2 routes`},
		},
		{
			name: "literal percent and question mark patterns probe without panic",
			build: func(t *testing.T) Site {
				mux := server.NewMux()
				mux.HandleFunc("GET /100%done", open)
				mux.HandleFunc("GET /ask?why", open)
				mux.Handle("GET /ok%2F100%safe", redirectGate(nil))
				return Site{Handler: wrap(mux), Mux: mux, Origin: testOrigin}
			},
			want: []string{
				"GET /100%done: GET /100%25done answered 200 OK signed out",
				"GET /100%done: HEAD /100%25done answered 200 OK signed out",
				"GET /ask?why: GET /ask%3Fwhy answered 200 OK signed out",
				"GET /ask?why: HEAD /ask%3Fwhy answered 200 OK signed out",
			},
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

func TestMuxConcurrentRoutes(t *testing.T) {
	mux := server.NewMux()
	var wg sync.WaitGroup
	for i := range 8 {
		sub := mux.Sub()
		wg.Add(1)
		go func() {
			defer wg.Done()
			sub.Handle(fmt.Sprintf("GET /r/%d", i), redirectGate(nil))
			_ = mux.Routes()
		}()
	}
	wg.Wait()
	snap := mux.Routes()
	if len(snap) != 8 {
		t.Fatalf("Routes() = %d, want 8", len(snap))
	}
	snap[0].Pattern = "mutated"
	if mux.Routes()[0].Pattern == "mutated" {
		t.Fatal("Routes() aliased internal slice")
	}
}
