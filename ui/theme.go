package ui

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/cogikyo/hgmx/palette"
)

//go:embed theme.json
var stops []byte

// theme holds every stop of every setting, from ui/theme.json. Only the house sets them; an app picks among them.
var theme = func() (t struct {
	Feels   []feel    `json:"feels"`
	Accents []accent  `json:"accents"`
	Corners []corners `json:"corners"`
}) {
	if err := json.Unmarshal(stops, &t, strict); err != nil {
		panic(fmt.Errorf("ui: theme: %w", err))
	}
	return t
}()

// Setting is one theme setting and its stops, in dial order.
// An app's profile picks a stop by the setting's name, and data-ui-<name>="<stop>" on any element picks another for that element and what it holds.
type Setting struct {
	Name  string
	Stops []string
}

// Settings lists the theme settings: feel, accent and corners.
func Settings() []Setting {
	return []Setting{{"feel", names(theme.Feels)}, {"accent", names(theme.Accents)}, {"corners", names(theme.Corners)}}
}

type stop interface{ name() string }

func (f feel) name() string    { return f.Name }
func (a accent) name() string  { return a.Name }
func (c corners) name() string { return c.Name }

func names[S stop](all []S) []string {
	var out []string
	for _, s := range all {
		out = append(out, s.name())
	}
	return out
}

func find[S stop](key string, all []S, name string) (S, error) {
	i := slices.IndexFunc(all, func(s S) bool { return s.name() == name })
	if i < 0 {
		var none S
		return none, fmt.Errorf("ui: %s: %q is not one of %s", key, name, strings.Join(names(all), ", "))
	}
	return all[i], nil
}

// still ends every movement at once under reduced motion; --beat-min stays for colour and opacity.
// A loop of no length never runs, so a busy mark must also read as busy while still.
const still = `@media (prefers-reduced-motion: reduce) {
  :root, [data-ui-feel] {
    --beat-mid: 0ms;
    --beat-max: 0ms;
    --beat-cascade: 0ms;
    --beat-stagger: 0ms;
    --beat-loop: 0ms;
    --press: 1;
    --ease-move: var(--ease);
    --ease-wall: var(--ease);
  }
}
`

// stops writes a block for each stop, which its data-ui attribute applies.
func (p Profile) stops(b *bytes.Buffer) error {
	for _, c := range theme.Corners {
		fmt.Fprintf(b, "[data-ui-corners=\"%s\"] {\n", c.Name)
		c.css(b)
		b.WriteString("}\n")
	}
	for _, f := range theme.Feels {
		fmt.Fprintf(b, "[data-ui-feel=\"%s\"] {\n", f.Name)
		f.css(b)
		b.WriteString("}\n")
	}
	b.WriteString(still)

	// Exact outranks an accent, and a role a name points at the primary motif follows it.
	want := map[string]string{}
	for role, shade := range roles {
		shade = cmp.Or(p.Color.Names[role], shade)
		if p.Color.Exact[role] == "" && strings.HasPrefix(shade, string(palette.Primary)+"-") {
			want[role] = shade
		}
	}
	if len(want) == 0 {
		return nil
	}
	for _, a := range theme.Accents {
		colors, err := Color{Seed: p.Color.Seed}.resolve(a.Hues, want)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "[data-ui-accent=\"%s\"] {\n", a.Name)
		for _, name := range slices.Sorted(maps.Keys(colors)) {
			fmt.Fprintf(b, "  --ui-%s: %s;\n", name, colors[name])
		}
		b.WriteString("}\n")
	}
	return nil
}

type accent struct {
	Name string `json:"name"`
	Hues `json:",inline"`
}

// corners are a stop's corner radii, in rem.
type corners struct {
	Name    string  `json:"name"`
	Control float64 `json:"control"` // buttons, fields, rows
	Surface float64 `json:"surface"` // cards, dialogs
}

func (c corners) css(b *bytes.Buffer) {
	fmt.Fprintf(b, "  --radius-control: %srem;\n", num(c.Control))
	fmt.Fprintf(b, "  --radius-surface: %srem;\n", num(c.Surface))
}

// feel is how things move: beats in milliseconds, how far a press goes, and the easings.
// The middle beat is derived as Max - Min.
type feel struct {
	Name    string     `json:"name"`
	Min     int        `json:"min"`     // a flick or settle
	Max     int        `json:"max"`     // a whole gesture
	Cascade int        `json:"cascade"` // one cascade item
	Stagger int        `json:"stagger"` // from one neighbour to the next
	Nav     int        `json:"nav"`     // a page transition
	Press   [2]float64 `json:"press"`   // scale while held, across and down
	Ease    [4]float64 `json:"ease"`    // cubic-bezier x1, y1, x2, y2; never overshoots
	Spring  *spring    `json:"spring,omitempty"`
}

// spring is the curve 1 - e^(-decay t^power) cos(wave t), which one cubic-bezier cannot draw.
type spring struct {
	Decay float64 `json:"decay"`
	Power float64 `json:"power"`
	Wave  float64 `json:"wave"`
}

func (s spring) at(t float64) float64 {
	return 1 - math.Exp(-s.Decay*math.Pow(t, s.Power))*math.Cos(s.Wave*t)
}

// wall is s rebounding off its end instead of passing it.
func (s spring) wall(t float64) float64 {
	v := s.at(t)
	if v > 1 {
		return 1 - (v-1)*0.35
	}
	return v
}

func linear(f func(float64) float64) string {
	const n = 48
	at := make([]string, n+1)
	for i := range n {
		at[i] = num(math.Round(f(float64(i)/n)*1e4) / 1e4)
	}
	at[n] = "1"
	return "linear(" + strings.Join(at, ", ") + ")"
}

func (f feel) css(b *bytes.Buffer) {
	for _, beat := range []struct {
		name string
		ms   int
	}{{"min", f.Min}, {"mid", f.Max - f.Min}, {"max", f.Max}, {"cascade", f.Cascade}, {"nav", f.Nav}, {"stagger", f.Stagger}} {
		fmt.Fprintf(b, "  --beat-%s: %dms;\n", beat.name, beat.ms)
	}
	fmt.Fprintf(b, "  --press: %s %s;\n", num(f.Press[0]), num(f.Press[1]))
	ease := fmt.Sprintf("cubic-bezier(%s, %s, %s, %s)", num(f.Ease[0]), num(f.Ease[1]), num(f.Ease[2]), num(f.Ease[3]))
	move, wall := ease, ease
	if f.Spring != nil {
		move, wall = linear(f.Spring.at), linear(f.Spring.wall)
	}
	fmt.Fprintf(b, "  --ease: %s;\n  --ease-move: %s;\n  --ease-wall: %s;\n", ease, move, wall)
}
