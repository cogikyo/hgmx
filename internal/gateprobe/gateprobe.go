// Package gateprobe lets private.Test see which auth.Gate branch handled a probe.
// Outside a probe run, Mark costs one atomic load.
package gateprobe

import (
	"context"
	"net/http"
	"sync/atomic"
)

var active atomic.Int32

type key struct{}

// Probe records how the expected gate handled one request.
type Probe struct {
	gate   any
	exempt atomic.Bool
	gated  atomic.Bool
}

// Start turns marking on until the returned stop runs.
func Start() (stop func()) {
	active.Add(1)
	return func() { active.Add(-1) }
}

// With returns ctx carrying a probe that expects gate.
func With(ctx context.Context, gate any) (context.Context, *Probe) {
	p := &Probe{gate: gate}
	return context.WithValue(ctx, key{}, p), p
}

// Mark records that gate served r, through an exemption or through its sign-in check.
func Mark(r *http.Request, gate any, exempt bool) {
	if active.Load() == 0 {
		return
	}
	p, _ := r.Context().Value(key{}).(*Probe)
	if p == nil || p.gate != gate {
		return
	}
	if exempt {
		p.exempt.Store(true)
		return
	}
	p.gated.Store(true)
}

// Exempt reports whether the expected gate served the probe through an exemption.
func (p *Probe) Exempt() bool { return p.exempt.Load() }

// Gated reports whether the probe reached the expected gate's sign-in check.
func (p *Probe) Gated() bool { return p.gated.Load() }
