package server

import (
	"net/http"
	"slices"
)

type record struct {
	routes []Route
}

// Route is a pattern recorded on a [Mux] or one of its subs.
type Route struct {
	Pattern string
	mux     *http.ServeMux
}

// Matches reports whether r dispatches to rt's recorded pattern on its mux.
func (rt Route) Matches(r *http.Request) bool {
	if rt.mux == nil {
		return false
	}
	_, p := rt.mux.Handler(r)
	return p == rt.Pattern
}

// Mux wraps an [http.ServeMux] and records each route for package private.
type Mux struct {
	mux *http.ServeMux
	rec *record
}

// NewMux returns a [Mux] with an empty route record.
func NewMux() *Mux {
	return &Mux{mux: http.NewServeMux(), rec: &record{}}
}

// Sub returns a child [Mux] that appends to the same route record.
// Mount it at the paths its patterns name, without [http.StripPrefix].
// Package private probes a stripped sub at the wrong path and can miss it.
func (m *Mux) Sub() *Mux {
	return &Mux{mux: http.NewServeMux(), rec: m.rec}
}

// Handle registers h for pattern and records the route.
func (m *Mux) Handle(pattern string, h http.Handler) {
	m.mux.Handle(pattern, h)
	m.rec.routes = append(m.rec.routes, Route{Pattern: pattern, mux: m.mux})
}

// HandleFunc registers h for pattern and records the route.
func (m *Mux) HandleFunc(pattern string, h func(http.ResponseWriter, *http.Request)) {
	m.mux.HandleFunc(pattern, h)
	m.rec.routes = append(m.rec.routes, Route{Pattern: pattern, mux: m.mux})
}

// ServeHTTP dispatches r to the underlying mux without wrapping it.
func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mux.ServeHTTP(w, r)
}

// ServeMux returns the underlying mux for [Site.Handler] and hgmx mounts.
// Routes added through it directly are not recorded.
func (m *Mux) ServeMux() *http.ServeMux {
	return m.mux
}

// Routes returns every route recorded on m's root and all its subs.
func (m *Mux) Routes() []Route {
	return slices.Clone(m.rec.routes)
}
