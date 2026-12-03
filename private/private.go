// Package private tests that a site gates every route outside its public list.
package private

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/cogikyo/hgmx/server"
)

// Site is a wired site under test by [Test].
type Site struct {
	Handler http.Handler
	Mux     *server.Mux // The Mux that Handler serves.
	Origin  string      // An auth Host.Origin; probes use its host.
	Public  []string    // Exact registered patterns allowed signed out.
}

const (
	probe      = "hgmx-private"
	signinPath = "/auth/signin"
)

// Test fails t if a recorded route outside s.Public is open to a signed-out probe.
// It probes with the pattern's method, or with GET and POST when it has none.
// Only a 401, a 403 or a host-less 303 to /auth/signin counts as gated.
//
// Build s.Handler and s.Mux with the same wiring that main serves.
// Routes added through [server.Mux.ServeMux], such as /auth/*, are not probed.
// Neither are /healthz, the telemetry beacon or routes on a raw [http.ServeMux].
//
// Probes need no database: an Operator site can build auth.New(nil, nil, cfg).
func Test(t testing.TB, s Site) {
	t.Helper()
	for _, fail := range check(s) {
		t.Errorf("%s", fail)
	}
}

func check(s Site) []string {
	host, ok := originHost(s.Origin)
	if !ok {
		return []string{fmt.Sprintf("invalid origin %q", s.Origin)}
	}
	if s.Handler == nil {
		return []string{"handler is nil"}
	}
	if s.Mux == nil {
		return []string{"mux is nil"}
	}
	routes := s.Mux.Routes()
	if len(routes) == 0 {
		return []string{"no routes recorded"}
	}

	var fails []string
	for _, p := range s.Public {
		if !slices.ContainsFunc(routes, func(rt server.Route) bool { return rt.Pattern == p }) {
			fails = append(fails, fmt.Sprintf("public %q: not registered", p))
		}
	}
	for _, rt := range routes {
		if slices.Contains(s.Public, rt.Pattern) {
			continue
		}
		methods, path, ok := target(rt.Pattern)
		if !ok {
			fails = append(fails, fmt.Sprintf("%s: probe does not match", rt.Pattern))
			continue
		}
		for _, m := range methods {
			r := httptest.NewRequest(m, path, nil)
			r.Host = host
			if !rt.Matches(r) {
				fails = append(fails, fmt.Sprintf("%s: %s %s: probe does not match", rt.Pattern, m, path))
				continue
			}
			w := httptest.NewRecorder()
			s.Handler.ServeHTTP(w, r)
			if !rejected(w) {
				fails = append(fails, describe(rt.Pattern, m, path, w))
			}
		}
	}
	return fails
}

func originHost(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", false
	}
	if u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", false
	}
	return u.Host, true
}

func target(pattern string) (methods []string, path string, ok bool) {
	var method, rest string
	if i := strings.IndexAny(pattern, " \t"); i >= 0 {
		method = pattern[:i]
		rest = strings.TrimLeft(pattern[i+1:], " \t")
	} else {
		rest = pattern
	}
	slash := strings.IndexByte(rest, '/')
	if slash < 0 {
		return nil, "", false
	}
	segs := strings.Split(rest[slash:], "/")
	for i, s := range segs {
		switch {
		case s == "{$}":
			segs[i] = ""
		case strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}"):
			segs[i] = probe
		}
	}
	path = strings.Join(segs, "/")
	if strings.HasSuffix(rest, "/") {
		path += probe
	}
	if method == "" {
		return []string{http.MethodGet, http.MethodPost}, path, true
	}
	return []string{method}, path, true
}

func rejected(w *httptest.ResponseRecorder) bool {
	switch w.Code {
	case http.StatusUnauthorized, http.StatusForbidden:
		return true
	case http.StatusSeeOther:
		raw := w.Header().Get("Location")
		if strings.HasPrefix(raw, "//") {
			return false
		}
		loc, err := url.Parse(raw)
		return err == nil && loc.Scheme == "" && loc.Host == "" && loc.Path == signinPath
	default:
		return false
	}
}

func describe(pattern, method, path string, w *httptest.ResponseRecorder) string {
	if w.Code == http.StatusSeeOther {
		return fmt.Sprintf("%s: %s %s answered 303 to %q signed out", pattern, method, path, w.Header().Get("Location"))
	}
	return fmt.Sprintf("%s: %s %s answered %d %s signed out", pattern, method, path, w.Code, http.StatusText(w.Code))
}
