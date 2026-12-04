// Package private tests that a private site's gate refuses signed-out requests outside its exemptions.
package private

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/cogikyo/hgmx/auth"
	"github.com/cogikyo/hgmx/internal/gateprobe"
	"github.com/cogikyo/hgmx/internal/webhost"
)

// Site is a wired site under test by [Test].
type Site struct {
	Handler http.Handler // From server.Site.Handler with Site.Gate set to Gate.Wrap.
	Gate    *auth.Gate
	Origin  string   // An auth Host.Origin; probes use its host.
	Exempt  []string // Every pattern passed to Gate.Exempt.
}

const (
	probe      = "hgmx-private"
	signinPath = "/auth/signin"
)

var methods = []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}

// Test fails t unless s.Exempt lists exactly s.Gate's exemptions.
// It also fails t unless every signed-out probe reaches s.Gate's sign-in check and is refused.
// It probes a path no exemption names with GET, HEAD, POST, PUT, PATCH and DELETE.
// Those probes go to Origin's host and to each host an exemption names.
// It also probes each exempt pattern on its host with another method and a near-miss sibling path.
// Those probes skip any request another exemption matches.
// Only a 401, a 403 or a host-less 303 to /auth/signin counts as refused.
// A 303 must carry an empty body or the exact body [http.Redirect] writes.
//
// Probes need no database: an Operator site can build auth.New(nil, nil, cfg).
func Test(t testing.TB, s Site) {
	t.Helper()
	for _, fail := range check(s) {
		t.Errorf("%s", fail)
	}
}

func check(s Site) []string {
	origin, name, err := webhost.Parse(s.Origin)
	if err != nil {
		return []string{fmt.Sprintf("invalid origin %q", s.Origin)}
	}
	u, _ := url.Parse(origin)
	host, port := u.Host, u.Port()
	// on maps a pattern's host to the Host header a probe sends, keeping Origin's port.
	on := func(at string) string {
		switch {
		case at == "" || strings.EqualFold(at, name):
			return host
		case port != "":
			return net.JoinHostPort(at, port)
		}
		return at
	}
	if s.Handler == nil {
		return []string{"handler is nil"}
	}
	if s.Gate == nil {
		return []string{"gate is nil"}
	}

	exempt := s.Gate.Patterns()
	var fails []string
	for _, p := range s.Exempt {
		if !slices.Contains(exempt, p) {
			fails = append(fails, fmt.Sprintf("exempt %q: not passed to Gate.Exempt", p))
		}
	}
	for _, p := range exempt {
		if !slices.Contains(s.Exempt, p) {
			fails = append(fails, fmt.Sprintf("Gate.Exempt %q: not listed in Site.Exempt", p))
		}
	}

	defer gateprobe.Start()()
	refuse := func(label, method, host string, u url.URL) {
		ctx, seen := gateprobe.With(context.Background(), s.Gate)
		r := probeRequest(method, host, u).WithContext(ctx)
		w := httptest.NewRecorder()
		s.Handler.ServeHTTP(w, r)
		res := w.Result()
		switch {
		case seen.Exempt():
			fails = append(fails, fmt.Sprintf("%s: %s %s matched an exemption (answered %s)", label, method, u.EscapedPath(), status(res)))
		case !seen.Gated():
			fails = append(fails, fmt.Sprintf("%s: %s %s bypassed the tested gate (answered %s): server.Site.Gate is unset or wraps another gate", label, method, u.EscapedPath(), status(res)))
		case !rejected(method, u, w):
			fails = append(fails, describe(label, method, u.EscapedPath(), w))
		}
	}
	for _, m := range methods {
		refuse("unexempt path", m, host, url.URL{Path: "/" + probe})
	}
	var others []string
	for _, p := range exempt {
		if _, at, _, ok := parse(p); ok && on(at) != host && !slices.Contains(others, at) {
			others = append(others, at)
		}
	}
	for _, at := range others {
		for _, m := range methods {
			refuse("unexempt path on "+at, m, on(at), url.URL{Path: "/" + probe})
		}
	}
	for i, p := range exempt {
		method, at, path, ok := parse(p)
		if !ok {
			fails = append(fails, fmt.Sprintf("exempt %q: cannot parse", p))
			continue
		}
		at = on(at)
		self, others := http.NewServeMux(), http.NewServeMux()
		self.Handle(p, http.NotFoundHandler())
		for j, q := range exempt {
			if j != i {
				others.Handle(q, http.NotFoundHandler())
			}
		}
		matches := func(mux *http.ServeMux, method string, u url.URL) bool {
			_, pattern := mux.Handler(probeRequest(method, at, u))
			return pattern != ""
		}
		if method != "" {
			u := target(path, false)
			for _, m := range []string{http.MethodPost, http.MethodGet, http.MethodPut, http.MethodPatch, http.MethodDelete} {
				if !matches(self, m, u) && !matches(others, m, u) {
					refuse(fmt.Sprintf("exempt %q method mismatch", p), m, at, u)
					break
				}
			}
		}
		m, u := cmp.Or(method, http.MethodGet), target(path, true)
		if !matches(others, m, u) {
			refuse(fmt.Sprintf("exempt %q near miss", p), m, at, u)
		}
	}
	return fails
}

// parse splits a ServeMux pattern into its method, host and path.
func parse(pattern string) (method, host, path string, ok bool) {
	rest := pattern
	if i := strings.IndexAny(pattern, " \t"); i >= 0 {
		method = pattern[:i]
		rest = strings.TrimLeft(pattern[i+1:], " \t")
	}
	slash := strings.IndexByte(rest, '/')
	if slash < 0 {
		return "", "", "", false
	}
	return method, rest[:slash], rest[slash:], true
}

func status(res *http.Response) string {
	return fmt.Sprintf("%d %s", res.StatusCode, http.StatusText(res.StatusCode))
}

// target builds a path the pattern path matches, or with sibling a path beside it that it does not.
func target(path string, sibling bool) url.URL {
	segs := strings.Split(path, "/")
	dec := make([]string, len(segs))
	enc := make([]string, len(segs))
	last := -1
	for i := 1; i < len(segs); i++ {
		s := segs[i]
		switch {
		case s == "{$}":
		case strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}"):
			dec[i], enc[i] = probe, probe
		default:
			u, err := url.PathUnescape(s)
			if err != nil {
				u = s
			}
			dec[i], enc[i] = u, url.PathEscape(u)
			if u != "" {
				last = i
			}
		}
	}
	if sibling && last > 0 {
		dec[last] += "-" + probe
		enc[last] += "-" + probe
	}
	if strings.HasSuffix(path, "/") {
		dec[len(dec)-1], enc[len(enc)-1] = probe, probe
	}
	if sibling && last < 0 {
		return url.URL{Path: "/" + probe + "/" + probe}
	}
	u := url.URL{Path: strings.Join(dec, "/")}
	if raw := strings.Join(enc, "/"); raw != u.Path {
		u.RawPath = raw
	}
	return u
}

func probeRequest(method, host string, u url.URL) *http.Request {
	return &http.Request{
		Method:     method,
		URL:        &u,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     make(http.Header),
		Body:       http.NoBody,
		Host:       host,
		RemoteAddr: "192.0.2.1:1234",
		RequestURI: u.RequestURI(),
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
	http.Redirect(rec, &http.Request{Method: method, URL: &target}, loc, http.StatusSeeOther)
	return rec.Body.Bytes()
}

func describe(label, method, path string, w *httptest.ResponseRecorder) string {
	res := w.Result()
	if res.StatusCode == http.StatusSeeOther {
		locs := res.Header.Values("Location")
		if len(locs) != 1 {
			return fmt.Sprintf("%s: %s %s answered 303 with %d Location headers signed out", label, method, path, len(locs))
		}
		if _, ok := signinLocation(res.Header); !ok {
			return fmt.Sprintf("%s: %s %s answered 303 to %q signed out", label, method, path, locs[0])
		}
		return fmt.Sprintf("%s: %s %s answered 303 with unexpected body signed out", label, method, path)
	}
	return fmt.Sprintf("%s: %s %s answered %s signed out", label, method, path, status(res))
}
