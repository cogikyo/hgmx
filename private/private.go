// Package private tests that a site gates every route outside its public list.
package private

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/cogikyo/hgmx/internal/webhost"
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

// Test fails t if a recorded route outside s.Public is open signed out.
// GET routes also probe HEAD.
// Methodless routes probe only GET, HEAD, POST, PUT, PATCH and DELETE.
// Trailing-slash and {name...} routes probe both their root and a child.
// Only a 401, a 403 or a host-less 303 to /auth/signin counts as gated.
// A 303 must carry an empty body or the exact body [http.Redirect] writes.
// 401 and 403 response bodies are not inspected.
//
// Build s.Handler and s.Mux with the same wiring that main serves.
// Routes added through [server.Mux.ServeMux], such as /auth/*, are not probed.
// Neither are /healthz, the beacon or routes on a raw [http.ServeMux].
//
// A pass does not cover a route whose probes another gated route answers instead.
// Gate a private Sub at its mount so that gap cannot leave a sub route open.
// A front gate that refuses the probe's address, such as an IP check, hides the gates behind it.
// Keep a site test for routes behind such a gate.
//
// Probes need no database: an Operator site can build auth.New(nil, nil, cfg).
func Test(t testing.TB, s Site) {
	t.Helper()
	for _, fail := range check(s) {
		t.Errorf("%s", fail)
	}
}

func check(s Site) []string {
	origin, _, err := webhost.Parse(s.Origin)
	if err != nil {
		return []string{fmt.Sprintf("invalid origin %q", s.Origin)}
	}
	_, host, _ := strings.Cut(origin, "://")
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
		n := 0
		for _, rt := range routes {
			if rt.Pattern == p {
				n++
			}
		}
		switch {
		case n == 0:
			fails = append(fails, fmt.Sprintf("public %q: not registered", p))
		case n > 1:
			fails = append(fails, fmt.Sprintf("public %q: matches %d routes", p, n))
		}
	}
	probed, reached := false, false
	for _, rt := range routes {
		if slices.Contains(s.Public, rt.Pattern) {
			continue
		}
		methods, urls, ok := targets(rt.Pattern)
		if !ok {
			fails = append(fails, fmt.Sprintf("%s: probe does not match", rt.Pattern))
			continue
		}
		for _, target := range urls {
			targetPath := target.url.EscapedPath()
			for _, m := range methods {
				r := probeRequest(m, host, target.url)
				if !rt.Matches(r) {
					if !target.optional {
						fails = append(fails, fmt.Sprintf("%s: %s %s: probe does not match", rt.Pattern, m, targetPath))
					}
					continue
				}
				probed = true
				w := httptest.NewRecorder()
				hit, rewritten := s.Mux.Probe(s.Handler, w, r)
				if hit {
					reached = true
				}
				if rewritten {
					fails = append(fails, fmt.Sprintf("%s: %s %s: route dispatched with rewritten path", rt.Pattern, m, targetPath))
				}
				if !rejected(m, target.url, w) {
					fails = append(fails, describe(rt.Pattern, m, targetPath, w))
				}
			}
		}
	}
	if probed && !reached {
		fails = append(fails, "Handler does not serve Mux")
	}
	return fails
}

type probeURL struct {
	url      url.URL
	optional bool
}

func targets(pattern string) (methods []string, urls []probeURL, ok bool) {
	var method, rest string
	if i := strings.IndexAny(pattern, " \t"); i >= 0 {
		method = pattern[:i]
		rest = strings.TrimLeft(pattern[i+1:], " \t")
	} else {
		rest = pattern
	}
	slash := strings.IndexByte(rest, '/')
	if slash < 0 {
		return nil, nil, false
	}
	pathPat := rest[slash:]
	rawSegs := strings.Split(pathPat, "/")
	dec := make([]string, len(rawSegs))
	enc := make([]string, len(rawSegs))
	trailing := strings.HasSuffix(pathPat, "/")
	catchAll := false
	for i := 1; i < len(rawSegs); i++ {
		s := rawSegs[i]
		switch {
		case s == "{$}":
			dec[i], enc[i] = "", ""
		case strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}"):
			dec[i], enc[i] = probe, probe
			if strings.HasSuffix(s, "...}") {
				catchAll = true
			}
		default:
			u, err := url.PathUnescape(s)
			if err != nil {
				u = s
			}
			dec[i] = u
			enc[i] = url.PathEscape(u)
		}
	}

	if trailing {
		childDec := slices.Clone(dec)
		childEnc := slices.Clone(enc)
		childDec[len(childDec)-1] = probe
		childEnc[len(childEnc)-1] = probe
		urls = []probeURL{
			{url: makeURL(childDec, childEnc)},
			{url: makeURL(dec, enc), optional: true},
		}
	} else if catchAll {
		rootDec := slices.Clone(dec)
		rootEnc := slices.Clone(enc)
		rootDec[len(rootDec)-1] = ""
		rootEnc[len(rootEnc)-1] = ""
		urls = []probeURL{
			{url: makeURL(dec, enc)},
			{url: makeURL(rootDec, rootEnc), optional: true},
		}
	} else {
		urls = []probeURL{{url: makeURL(dec, enc)}}
	}

	switch method {
	case "":
		methods = []string{
			http.MethodGet, http.MethodHead, http.MethodPost,
			http.MethodPut, http.MethodPatch, http.MethodDelete,
		}
	case http.MethodGet:
		methods = []string{http.MethodGet, http.MethodHead}
	default:
		methods = []string{method}
	}
	return methods, urls, true
}

func makeURL(dec, enc []string) url.URL {
	path := strings.Join(dec, "/")
	raw := strings.Join(enc, "/")
	u := url.URL{Path: path}
	if raw != path {
		u.RawPath = raw
	}
	return u
}

func probeRequest(method, host string, u url.URL) *http.Request {
	uc := u
	return &http.Request{
		Method:     method,
		URL:        &uc,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     make(http.Header),
		Body:       http.NoBody,
		Host:       host,
		RemoteAddr: "192.0.2.1:1234",
		RequestURI: uc.RequestURI(),
	}
}

func rejected(method string, target url.URL, w *httptest.ResponseRecorder) bool {
	res := w.Result()
	switch res.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return true
	case http.StatusSeeOther:
		loc, ok := signinLocation(res.Header)
		if !ok {
			return false
		}
		body := w.Body.Bytes()
		return len(body) == 0 || bytes.Equal(body, redirectBody(method, target, loc))
	default:
		return false
	}
}

func signinLocation(h http.Header) (string, bool) {
	locs := h.Values("Location")
	if len(locs) != 1 {
		return "", false
	}
	raw := locs[0]
	if strings.HasPrefix(raw, "//") {
		return "", false
	}
	loc, err := url.Parse(raw)
	if err != nil || loc.Scheme != "" || loc.Host != "" || loc.EscapedPath() != signinPath {
		return "", false
	}
	return raw, true
}

func redirectBody(method string, target url.URL, loc string) []byte {
	rec := httptest.NewRecorder()
	u := target
	http.Redirect(rec, &http.Request{Method: method, URL: &u}, loc, http.StatusSeeOther)
	return rec.Body.Bytes()
}

func describe(pattern, method, path string, w *httptest.ResponseRecorder) string {
	res := w.Result()
	if res.StatusCode == http.StatusSeeOther {
		locs := res.Header.Values("Location")
		if len(locs) != 1 {
			return fmt.Sprintf("%s: %s %s answered 303 with %d Location headers signed out", pattern, method, path, len(locs))
		}
		if _, ok := signinLocation(res.Header); !ok {
			return fmt.Sprintf("%s: %s %s answered 303 to %q signed out", pattern, method, path, locs[0])
		}
		return fmt.Sprintf("%s: %s %s answered 303 with unexpected body signed out", pattern, method, path)
	}
	return fmt.Sprintf("%s: %s %s answered %d %s signed out", pattern, method, path, res.StatusCode, http.StatusText(res.StatusCode))
}
