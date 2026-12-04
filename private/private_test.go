package private

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/cogikyo/hgmx/auth"
	"github.com/cogikyo/hgmx/server"
	"github.com/cogikyo/hgmx/telemetry"
)

const testOrigin = "http://lab.localhost:8080"

func operatorAuth(t *testing.T, origins ...string) *auth.Auth {
	t.Helper()
	var a *auth.Auth
	var hosts []auth.Host
	for _, o := range append([]string{testOrigin}, origins...) {
		hosts = append(hosts, auth.Host{
			Origin: o,
			Mode:   auth.Operator,
			Allow:  func(auth.User) bool { return true },
			Layout: func(r *http.Request, title string, body templ.Component) templ.Component {
				_, _ = a.User(r)
				return body
			},
		})
	}
	var err error
	a, err = auth.New(nil, nil, auth.Config{
		Name:  "probe",
		Key:   []byte(strings.Repeat("k", 32)),
		Hosts: hosts,
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func handler(mux *http.ServeMux, gate func(http.Handler) http.Handler, log slog.Handler) http.Handler {
	return server.Site{
		Version:   "test",
		Telemetry: telemetry.Disabled(log),
		Gate:      gate,
	}.Handler(mux)
}

func open(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("secret"))
}

// gatedSite is a site wired the way a private site's main wires it.
func gatedSite(t *testing.T, exempt ...string) (Site, *http.ServeMux) {
	t.Helper()
	g := operatorAuth(t).Private()
	for _, p := range exempt {
		g.Exempt(p, http.HandlerFunc(open))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", open)
	mux.HandleFunc("GET /pages/{id}/links", open)
	mux.HandleFunc("/julie/", open)
	return Site{
		Handler: handler(mux, g.Wrap, slog.DiscardHandler),
		Gate:    g,
		Origin:  testOrigin,
		Exempt:  exempt,
	}, mux
}

// after serves s.Handler first, so the tested gate runs, then answers with bad.
func after(s Site, bad http.HandlerFunc) Site {
	gated := s.Handler
	s.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gated.ServeHTTP(httptest.NewRecorder(), r)
		bad(w, r)
	})
	return s
}

func TestCheck(t *testing.T) {
	cases := []struct {
		name  string
		build func(t *testing.T) Site
		want  []string
	}{
		{
			name: "gated site passes",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "GET /assets/", "GET /favicon.ico", "POST /hook/{id}", "/api/", "GET /{$}")
				return s
			},
		},
		{
			name: "route on the app mux stays refused",
			build: func(t *testing.T) Site {
				s, mux := gatedSite(t, "GET /assets/")
				mux.HandleFunc("/"+probe, open)
				return s
			},
		},
		{
			name: "overlapping exemptions pass",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "GET /assets/", "GET /assets/logo.png", "GET /assets/v2/", "GET /api/", "POST /api/hook")
				return s
			},
		},
		{
			name: "Exempt listing a pattern the gate lacks fails",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "GET /assets/")
				s.Exempt = append(s.Exempt, "GET /gone")
				return s
			},
			want: []string{`exempt "GET /gone": not passed to Gate.Exempt`},
		},
		{
			name: "gate exemption missing from Exempt fails",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "GET /assets/", "GET /share")
				s.Exempt = s.Exempt[:1]
				return s
			},
			want: []string{`Gate.Exempt "GET /share": not listed in Site.Exempt`},
		},
		{
			name: "catch-all exemption fails",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "/")
				return s
			},
			want: []string{
				"unexempt path: GET /hgmx-private matched an exemption (answered 200 OK)",
				"unexempt path: HEAD /hgmx-private matched an exemption (answered 200 OK)",
				"unexempt path: POST /hgmx-private matched an exemption (answered 200 OK)",
				"unexempt path: PUT /hgmx-private matched an exemption (answered 200 OK)",
				"unexempt path: PATCH /hgmx-private matched an exemption (answered 200 OK)",
				"unexempt path: DELETE /hgmx-private matched an exemption (answered 200 OK)",
				`exempt "/" near miss: GET /hgmx-private/hgmx-private matched an exemption (answered 200 OK)`,
			},
		},
		{
			name: "wildcard exemption over a whole prefix fails",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "GET /files/", "GET /{name}/")
				return s
			},
			want: []string{
				"unexempt path: GET /hgmx-private matched an exemption (answered 307 Temporary Redirect)",
				"unexempt path: HEAD /hgmx-private matched an exemption (answered 307 Temporary Redirect)",
				`exempt "GET /{name}/" near miss: GET /hgmx-private/hgmx-private matched an exemption (answered 200 OK)`,
			},
		},
		{
			name: "host-qualified exemption on another host fails",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "other.localhost/")
				return s
			},
			want: []string{
				"unexempt path on other.localhost: GET /hgmx-private matched an exemption (answered 200 OK)",
				"unexempt path on other.localhost: HEAD /hgmx-private matched an exemption (answered 200 OK)",
				"unexempt path on other.localhost: POST /hgmx-private matched an exemption (answered 200 OK)",
				"unexempt path on other.localhost: PUT /hgmx-private matched an exemption (answered 200 OK)",
				"unexempt path on other.localhost: PATCH /hgmx-private matched an exemption (answered 200 OK)",
				"unexempt path on other.localhost: DELETE /hgmx-private matched an exemption (answered 200 OK)",
				`exempt "other.localhost/" near miss: GET /hgmx-private/hgmx-private matched an exemption (answered 200 OK)`,
			},
		},
		{
			name: "overlapping broad exemptions on another host fail",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "other.localhost/", "other.localhost/{name}/")
				return s
			},
			want: []string{
				"unexempt path on other.localhost: GET /hgmx-private matched an exemption (answered 307 Temporary Redirect)",
				"unexempt path on other.localhost: HEAD /hgmx-private matched an exemption (answered 307 Temporary Redirect)",
				"unexempt path on other.localhost: POST /hgmx-private matched an exemption (answered 307 Temporary Redirect)",
				"unexempt path on other.localhost: PUT /hgmx-private matched an exemption (answered 307 Temporary Redirect)",
				"unexempt path on other.localhost: PATCH /hgmx-private matched an exemption (answered 307 Temporary Redirect)",
				"unexempt path on other.localhost: DELETE /hgmx-private matched an exemption (answered 307 Temporary Redirect)",
			},
		},
		{
			name: "host-qualified exemption on the Origin host keeps its port",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "GET lab.localhost/assets/")
				return s
			},
		},
		{
			name: "narrow exemption on a second host passes",
			build: func(t *testing.T) Site {
				g := operatorAuth(t, "http://other.localhost:8080").Private()
				g.Exempt("GET other.localhost/assets/", http.HandlerFunc(open))
				return Site{
					Handler: handler(http.NewServeMux(), g.Wrap, slog.DiscardHandler),
					Gate:    g,
					Origin:  testOrigin,
					Exempt:  []string{"GET other.localhost/assets/"},
				}
			},
		},
		{
			name: "exemptions on two methods probe a third",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "GET /doc", "POST /doc")
				return s
			},
		},
		{
			name: "handler without the gate fails",
			build: func(t *testing.T) Site {
				s, mux := gatedSite(t, "GET /assets/")
				s.Handler = handler(mux, nil, slog.DiscardHandler)
				return s
			},
			want: []string{
				"unexempt path: GET /hgmx-private bypassed the tested gate (answered 404 Not Found): server.Site.Gate is unset or wraps another gate",
				"unexempt path: HEAD /hgmx-private bypassed the tested gate (answered 404 Not Found): server.Site.Gate is unset or wraps another gate",
				"unexempt path: POST /hgmx-private bypassed the tested gate (answered 404 Not Found): server.Site.Gate is unset or wraps another gate",
				"unexempt path: PUT /hgmx-private bypassed the tested gate (answered 404 Not Found): server.Site.Gate is unset or wraps another gate",
				"unexempt path: PATCH /hgmx-private bypassed the tested gate (answered 404 Not Found): server.Site.Gate is unset or wraps another gate",
				"unexempt path: DELETE /hgmx-private bypassed the tested gate (answered 404 Not Found): server.Site.Gate is unset or wraps another gate",
				`exempt "GET /assets/" method mismatch: POST /assets/hgmx-private bypassed the tested gate (answered 404 Not Found): server.Site.Gate is unset or wraps another gate`,
				`exempt "GET /assets/" near miss: GET /assets-hgmx-private/hgmx-private bypassed the tested gate (answered 404 Not Found): server.Site.Gate is unset or wraps another gate`,
			},
		},
		{
			name: "unwired gate behind a leftover Mount and catch-all Require fails",
			build: func(t *testing.T) Site {
				a := operatorAuth(t)
				g := a.Private()
				mux := http.NewServeMux()
				a.Mount(mux)
				mux.Handle("/", a.Require(auth.Anyone, http.HandlerFunc(open)))
				mux.HandleFunc("GET /secret", open)
				return Site{Handler: handler(mux, nil, slog.DiscardHandler), Gate: g, Origin: testOrigin}
			},
			want: []string{
				"unexempt path: GET /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
				"unexempt path: HEAD /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
				"unexempt path: POST /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
				"unexempt path: PUT /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
				"unexempt path: PATCH /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
				"unexempt path: DELETE /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
			},
		},
		{
			name: "handler wired to another gate fails",
			build: func(t *testing.T) Site {
				a := operatorAuth(t)
				wired := a.Private()
				wired.Exempt("GET /backdoor", http.HandlerFunc(open))
				return Site{Handler: handler(http.NewServeMux(), wired.Wrap, slog.DiscardHandler), Gate: a.Private(), Origin: testOrigin}
			},
			want: []string{
				"unexempt path: GET /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
				"unexempt path: HEAD /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
				"unexempt path: POST /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
				"unexempt path: PUT /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
				"unexempt path: PATCH /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
				"unexempt path: DELETE /hgmx-private bypassed the tested gate (answered 303 See Other): server.Site.Gate is unset or wraps another gate",
			},
		},
		{
			name: "front 403 without the gate fails",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t)
				s.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) })
				return s
			},
			want: []string{
				"unexempt path: GET /hgmx-private bypassed the tested gate (answered 403 Forbidden): server.Site.Gate is unset or wraps another gate",
				"unexempt path: HEAD /hgmx-private bypassed the tested gate (answered 403 Forbidden): server.Site.Gate is unset or wraps another gate",
				"unexempt path: POST /hgmx-private bypassed the tested gate (answered 403 Forbidden): server.Site.Gate is unset or wraps another gate",
				"unexempt path: PUT /hgmx-private bypassed the tested gate (answered 403 Forbidden): server.Site.Gate is unset or wraps another gate",
				"unexempt path: PATCH /hgmx-private bypassed the tested gate (answered 403 Forbidden): server.Site.Gate is unset or wraps another gate",
				"unexempt path: DELETE /hgmx-private bypassed the tested gate (answered 403 Forbidden): server.Site.Gate is unset or wraps another gate",
			},
		},
		{
			name: "401 and 403 after the gate pass",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t)
				return after(s, func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodPost {
						w.WriteHeader(http.StatusForbidden)
						return
					}
					w.WriteHeader(http.StatusUnauthorized)
				})
			},
		},
		{
			name: "bad redirects after the gate fail",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t)
				return after(s, func(w http.ResponseWriter, r *http.Request) {
					switch r.Method {
					case http.MethodGet, http.MethodHead:
						http.Redirect(w, r, "https://evil.example/auth/signin", http.StatusSeeOther)
					case http.MethodPost:
						w.Header().Add("Location", "/auth/signin")
						w.Header().Add("Location", "https://evil.example")
						w.WriteHeader(http.StatusSeeOther)
					case http.MethodPut:
						http.Redirect(w, r, "/auth/signin", http.StatusSeeOther)
						fmt.Fprint(w, "private content")
					case http.MethodPatch:
						w.Header().Set("Location", "/auth%2Fsignin")
						w.WriteHeader(http.StatusSeeOther)
					default:
						w.Header().Set("HX-Redirect", "/auth/signin")
						w.WriteHeader(http.StatusNoContent)
					}
				})
			},
			want: []string{
				`unexempt path: GET /hgmx-private answered 303 to "https://evil.example/auth/signin" signed out`,
				`unexempt path: HEAD /hgmx-private answered 303 to "https://evil.example/auth/signin" signed out`,
				"unexempt path: POST /hgmx-private answered 303 with 2 Location headers signed out",
				"unexempt path: PUT /hgmx-private answered 303 with unexpected body signed out",
				`unexempt path: PATCH /hgmx-private answered 303 to "/auth%2Fsignin" signed out`,
				"unexempt path: DELETE /hgmx-private answered 204 No Content signed out",
			},
		},
		{
			name: "late Location header edit fails",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t)
				return after(s, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					w.Header().Set("Location", "/wrong")
					w.WriteHeader(http.StatusSeeOther)
					w.Header().Set("Location", "/auth/signin")
				})
			},
			want: []string{`unexempt path: GET /hgmx-private answered 303 to "/wrong" signed out`},
		},
		{
			name: "protocol-relative Location fails",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t)
				return after(s, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					w.Header().Set("Location", "//evil.example/auth/signin")
					w.WriteHeader(http.StatusSeeOther)
				})
			},
			want: []string{`unexempt path: GET /hgmx-private answered 303 to "//evil.example/auth/signin" signed out`},
		},
		{
			name: "wrong Origin host fails with 421",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t)
				s.Origin = "http://other.localhost:8080"
				return s
			},
			want: []string{
				"unexempt path: GET /hgmx-private answered 421 Misdirected Request signed out",
				"unexempt path: HEAD /hgmx-private answered 421 Misdirected Request signed out",
				"unexempt path: POST /hgmx-private answered 421 Misdirected Request signed out",
				"unexempt path: PUT /hgmx-private answered 421 Misdirected Request signed out",
				"unexempt path: PATCH /hgmx-private answered 421 Misdirected Request signed out",
				"unexempt path: DELETE /hgmx-private answered 421 Misdirected Request signed out",
			},
		},
		{
			name: "unparseable Origin fails",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t)
				s.Origin = "://bad"
				return s
			},
			want: []string{`invalid origin "://bad"`},
		},
		{
			name: "nil gate fails",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t)
				s.Gate = nil
				return s
			},
			want: []string{"gate is nil"},
		},
		{
			name: "literal percent and question mark exemptions probe without panic",
			build: func(t *testing.T) Site {
				s, _ := gatedSite(t, "GET /100%done", "GET /ask?why")
				return s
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
				if got[i] != tc.want[i] {
					t.Errorf("failure[%d] = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestNilDBSigninAndHelper(t *testing.T) {
	s, mux := gatedSite(t, "GET /assets/")
	Test(t, s)

	var log bytes.Buffer
	h := handler(mux, s.Gate.Wrap, slog.NewTextHandler(&log, nil))
	r := httptest.NewRequest(http.MethodGet, "/auth/signin", nil)
	r.Host = "lab.localhost:8080"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /auth/signin signed out with nil db = %d, want 200", w.Code)
	}
	if !strings.Contains(log.String(), `pattern="GET /auth/signin"`) {
		t.Errorf("access log %q missing the gate's exempt pattern", log.String())
	}
}
