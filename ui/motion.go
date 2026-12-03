package ui

import (
	"bytes"
	"fmt"
)

// Motion is a profile's beats, in milliseconds, and its default easing.
// The middle beat is derived as Max - Min, so the profile does not hold it.
type Motion struct {
	Min     int        `json:"min"`     // a flick or settle
	Max     int        `json:"max"`     // a whole gesture
	Cascade int        `json:"cascade"` // one cascade item
	Nav     int        `json:"nav"`     // a page transition
	Ease    [4]float64 `json:"ease"`    // cubic-bezier x1, y1, x2, y2
}

func (m Motion) check() error {
	for _, beat := range []struct {
		key string
		ms  int
	}{{"min", m.Min}, {"max", m.Max}, {"cascade", m.Cascade}, {"nav", m.Nav}} {
		if !within(beat.ms, 0, 2000) {
			return fmt.Errorf("ui: motion.%s: %d ms is outside 0 to 2000", beat.key, beat.ms)
		}
	}
	if m.Min > m.Max {
		return fmt.Errorf("ui: motion: min %d ms exceeds max %d ms", m.Min, m.Max)
	}
	for i, v := range m.Ease {
		lo, hi := 0.0, 1.0
		if i%2 == 1 {
			lo, hi = -1, 2
		}
		if !within(v, lo, hi) {
			return fmt.Errorf("ui: motion.ease[%d]: %v is outside %v to %v", i, v, lo, hi)
		}
	}
	return nil
}

func (m Motion) css(b *bytes.Buffer) {
	fmt.Fprintf(b, "  --beat-min: %dms;\n", m.Min)
	fmt.Fprintf(b, "  --beat-mid: %dms;\n", m.Max-m.Min)
	fmt.Fprintf(b, "  --beat-max: %dms;\n", m.Max)
	fmt.Fprintf(b, "  --beat-cascade: %dms;\n", m.Cascade)
	fmt.Fprintf(b, "  --beat-nav: %dms;\n", m.Nav)
	fmt.Fprintf(b, "  --ease: cubic-bezier(%s, %s, %s, %s);\n", num(m.Ease[0]), num(m.Ease[1]), num(m.Ease[2]), num(m.Ease[3]))
}
