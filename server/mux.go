package server

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
)

type record struct {
	mu      sync.Mutex
	routes  []Route
	probing atomic.Int32
}

type probeKey struct{}

type probeState struct {
	rec      *record
	wantPath string
	hit      atomic.Bool
	rewrote  atomic.Bool
}

func (rec *record) observe(r *http.Request, route bool) {
	ps, ok := r.Context().Value(probeKey{}).(*probeState)
	if !ok || ps.rec != rec {
		return
	}
	if route {
		ps.hit.Store(true)
	}
	if r.URL.EscapedPath() != ps.wantPath {
		ps.rewrote.Store(true)
	}
}

type routeHandler struct {
	rec *record
	h   http.Handler
}

func (rh routeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if rh.rec.probing.Load() > 0 {
		rh.rec.observe(r, true)
	}
	rh.h.ServeHTTP(w, r)
}

// Route is a pattern recorded on a [Mux] or one of its subs.
type Route struct {
	Pattern string
	mux     *http.ServeMux
}

// Matches reports whether r dispatches directly to rt's pattern on its mux.
func (rt Route) Matches(r *http.Request) bool {
	if rt.mux == nil {
		return false
	}
	h, p := rt.mux.Handler(r)
	_, ok := h.(routeHandler)
	return ok && p == rt.Pattern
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
// Package private fails if a sub is dispatched with a rewritten path.
func (m *Mux) Sub() *Mux {
	return &Mux{mux: http.NewServeMux(), rec: m.rec}
}

// Handle registers h for pattern and records the route.
func (m *Mux) Handle(pattern string, h http.Handler) {
	if h == nil {
		m.mux.Handle(pattern, nil)
		return
	}
	m.mux.Handle(pattern, routeHandler{rec: m.rec, h: h})
	m.rec.mu.Lock()
	m.rec.routes = append(m.rec.routes, Route{Pattern: pattern, mux: m.mux})
	m.rec.mu.Unlock()
}

// HandleFunc registers h for pattern and records the route.
func (m *Mux) HandleFunc(pattern string, h func(http.ResponseWriter, *http.Request)) {
	if h == nil {
		m.mux.HandleFunc(pattern, nil)
		return
	}
	m.Handle(pattern, http.HandlerFunc(h))
}

// ServeHTTP dispatches r to the underlying mux.
func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if m.rec.probing.Load() > 0 {
		m.rec.observe(r, false)
	}
	m.mux.ServeHTTP(w, r)
}

// ServeMux returns the underlying mux for [Site.Handler] and hgmx mounts.
// Routes added through it directly are not recorded.
func (m *Mux) ServeMux() *http.ServeMux {
	return m.mux
}

// Routes returns a snapshot of every route recorded on m's root and subs.
func (m *Mux) Routes() []Route {
	m.rec.mu.Lock()
	defer m.rec.mu.Unlock()
	return slices.Clone(m.rec.routes)
}

// Probe serves r through h for package private, observing m and its subs.
// It reports whether a recorded route ran and whether any dispatch saw a rewritten path.
func (m *Mux) Probe(h http.Handler, w http.ResponseWriter, r *http.Request) (hit, rewritten bool) {
	ps := &probeState{rec: m.rec, wantPath: r.URL.EscapedPath()}
	m.rec.probing.Add(1)
	defer m.rec.probing.Add(-1)
	h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), probeKey{}, ps)))
	return ps.hit.Load(), ps.rewrote.Load()
}
