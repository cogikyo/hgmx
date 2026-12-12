package auth

import (
	"net/http"
	"slices"

	"github.com/cogikyo/hgmx/internal/gateprobe"
)

// Gate serves a private site: every request needs a signed-in owner unless its route is exempt.
type Gate struct {
	a        *Auth
	exempt   *http.ServeMux
	patterns []string
}

// Private returns the gate for a site only its owners can use.
// The gate serves the routes [Auth.Mount] registers, so the site does not call Mount.
// It panics unless every host is Operator with Owners or a non-nil Allow and no Google sign-in is configured.
func (a *Auth) Private() *Gate {
	for _, h := range a.hosts {
		if h.mode != Operator || h.allow == nil {
			panic("auth: Private needs every host in Operator mode with Owners, or an Allow that admits only the owners; host " + h.origin + " is not")
		}
	}
	if a.google != nil || a.tokens != nil {
		panic("auth: Private needs Config.Google and every App.Google unset so Google cannot sign anyone in")
	}
	for _, p := range a.apps {
		if len(p.google) > 0 {
			panic("auth: Private needs App.Google unset on app " + p.id + " so Google cannot sign anyone in")
		}
	}
	g := &Gate{a: a, exempt: http.NewServeMux()}
	a.Mount(g.exempt)
	return g
}

// Exempt serves h for pattern to anyone, signed in or not.
// Requests that pattern matches never reach the site's mux.
func (g *Gate) Exempt(pattern string, h http.Handler) {
	g.exempt.Handle(pattern, h)
	g.patterns = append(g.patterns, pattern)
}

// Patterns returns the patterns passed to Exempt, in order, without the routes Private mounts.
func (g *Gate) Patterns() []string {
	return slices.Clone(g.patterns)
}

// Wrap serves exempt routes directly and keeps guests out of the site mux.
// Set it as server.Site.Gate.
func (g *Gate) Wrap(app http.Handler) http.Handler {
	allow := Anyone
	if g.a.guests != nil {
		allow = g.a.Owner
	}
	gated := g.a.Require(allow, app)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, p := g.exempt.Handler(r); p != "" {
			gateprobe.Mark(r, g, true)
			g.exempt.ServeHTTP(w, r)
			return
		}
		gateprobe.Mark(r, g, false)
		gated.ServeHTTP(w, r)
	})
}
