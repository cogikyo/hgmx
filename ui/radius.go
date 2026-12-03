package ui

import (
	"bytes"
	"fmt"
)

// Radius is a profile's corner roles, in rem.
type Radius struct {
	Control float64 `json:"control"` // fields, buttons, passkey rows, the problem box
	Surface float64 `json:"surface"` // the auth card
}

func (r Radius) check() error {
	if !within(r.Control, 0, 4) {
		return fmt.Errorf("ui: radius.control: %v rem is outside 0 to 4", r.Control)
	}
	if !within(r.Surface, 0, 4) {
		return fmt.Errorf("ui: radius.surface: %v rem is outside 0 to 4", r.Surface)
	}
	return nil
}

func (r Radius) css(b *bytes.Buffer) {
	fmt.Fprintf(b, "  --radius-control: %srem;\n", num(r.Control))
	fmt.Fprintf(b, "  --radius-surface: %srem;\n", num(r.Surface))
}
