package ui

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/cogikyo/hgmx/palette"
)

// roles is every shared colour role and its default shade, which may carry an alpha percentage after a slash.
// profile.css sets each one as --ui-<name>.
var roles = map[string]string{
	"surface": "base-400",       // panels: cards, dialogs, menus
	"inset":   "base-900",       // wells: fields, tracks, phone bars
	"hover":   "surface-400/8",  // over any surface, under the pointer
	"active":  "surface-400/16", // the same, pressed or selected
	"veil":    "base-900/70",    // over the page, behind a modal

	"text":       "surface-50",  // titles, values, body
	"text-soft":  "surface-300", // labels, buttons, icons
	"text-muted": "surface-600", // hints, times, counts

	"line":       "surface-400/20", // panel edges and dividers
	"line-field": "surface-800",    // the edge of a control

	"accent":       "primary-400", // fills, marks and rings, not text
	"accent-hover": "primary-401",
	"on-accent":    "base-900",
	"focus":        "primary-400",
	"link":         "link-400",
	"link-hover":   "link-401",
	"current":      "accent-501", // where you are

	"info":         "info-400",
	"success":      "link-400",
	"warning":      "accent-501",
	"danger":       "error-300",
	"danger-hover": "error-301",
	"on-tone":      "base-900", // on a solid fill of any of these
}

// was maps the names apps read before the roles settled to the role that replaced each.
// profile.css keeps them until every app reads the roles; ui.css may not.
var was = map[string]string{
	"text-strong": "text", "text-heading": "text", "text-button": "text-soft", "text-label": "text-soft",
	"base-300":    "surface",
	"primary-400": "accent", "primary-401": "accent-hover", "on-primary": "on-accent",
	"link-400": "link", "link-401": "link-hover", "accent-501": "current",
	"error-300": "danger", "error-401": "danger", "delete-400": "danger",
}

var (
	colorNames = slices.Concat(slices.Collect(maps.Keys(roles)), groundColors())

	exact = regexp.MustCompile(`^(#([0-9A-Fa-f]{3,4}|[0-9A-Fa-f]{6}|[0-9A-Fa-f]{8})|[A-Za-z]+|[A-Za-z-]+\([A-Za-z0-9 #%.,/()+-]*\))$`)
	call  = regexp.MustCompile(`[A-Za-z0-9-]*\(`)
	calls = []string{"rgb", "rgba", "hsl", "hsla", "hwb", "lab", "lch", "oklab", "oklch", "color", "color-mix", "light-dark"}
)

// Color is a profile's colours.
// Each role resolves from Exact, then Names, then the role's default shade of Seed's palette.
// The names are the shared roles, which profile.css sets as --ui-*, plus the ground's colours.
// Motif shades follow palette numbering: primary-400 is the Alpha hue's 400, primary-401 the Beta hue's.
type Color struct {
	// Seed is the palette seed hex; leave it empty only when Exact covers every name rendered.
	Seed string `json:"seed,omitempty"`
	// Motifs replaces motif-to-hue pairs by motif; others keep [palette.DefaultMappings].
	// Primary is not one of them: the profile's Accent sets it.
	Motifs map[palette.Motif]Hues `json:"motifs,omitempty"`
	// Names points roles at other palette shades, such as "surface-50", or "surface-400/20" for 20% of one.
	Names map[string]string `json:"names,omitempty"`
	// Exact sets roles to CSS colours outside the palette, checked for form only; a name set here wins over Names.
	Exact map[string]string `json:"exact,omitempty"`
}

// Hues is a motif's palette hues.
type Hues struct {
	Alpha palette.Color `json:"alpha"`
	Beta  palette.Color `json:"beta"`
}

// clone returns c with its own copies of the maps, so decoding into the clone leaves c unchanged.
func (c Color) clone() Color {
	c.Motifs, c.Names, c.Exact = maps.Clone(c.Motifs), maps.Clone(c.Names), maps.Clone(c.Exact)
	return c
}

// resolve checks c and returns the value of each name in want, which maps the name to its default shade.
// The primary motif takes accent's hues.
func (c Color) resolve(accent Hues, want map[string]string) (map[string]string, error) {
	motifs := palette.DefaultMappings()
	for _, motif := range slices.Sorted(maps.Keys(c.Motifs)) {
		pair := c.Motifs[motif]
		if motif == palette.Primary {
			return nil, fmt.Errorf("ui: color.motifs: set accent instead of %q", motif)
		}
		if _, ok := motifs[motif]; !ok {
			return nil, fmt.Errorf("ui: color.motifs: %q is not a palette motif", motif)
		}
		for _, hue := range []palette.Color{pair.Alpha, pair.Beta} {
			if !slices.Contains(palette.Order, hue) {
				return nil, fmt.Errorf("ui: color.motifs[%q]: %q is not a palette color", motif, hue)
			}
		}
		motifs[motif] = palette.Pair(pair)
	}
	motifs[palette.Primary] = palette.Pair(accent)
	var shades palette.Palette
	if c.Seed != "" {
		var err error
		if shades, err = palette.Generate(c.Seed); err != nil {
			return nil, fmt.Errorf("ui: color.seed: %w", err)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(c.Names)) {
		if !slices.Contains(colorNames, name) {
			return nil, fmt.Errorf("ui: color.names: %q is not a color name", name)
		}
		if _, _, _, err := shade(motifs, c.Names[name]); err != nil {
			return nil, fmt.Errorf("ui: color.names[%q]: %w", name, err)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(c.Exact)) {
		if !slices.Contains(colorNames, name) {
			return nil, fmt.Errorf("ui: color.exact: %q is not a color name", name)
		}
		if err := check(c.Exact[name]); err != nil {
			return nil, fmt.Errorf("ui: color.exact[%q]: %w", name, err)
		}
	}

	out := make(map[string]string, len(want))
	for _, name := range slices.Sorted(maps.Keys(want)) {
		if v, ok := c.Exact[name]; ok {
			out[name] = v
			continue
		}
		color, n, alpha, err := shade(motifs, cmp.Or(c.Names[name], want[name]))
		if err != nil {
			return nil, fmt.Errorf("ui: %s: %w", name, err)
		}
		if shades == nil {
			return nil, fmt.Errorf("ui: %s: needs color.seed or a color.exact value", name)
		}
		d := shades[color].Shades[n]
		out[name] = palette.OklchToString(&d.Oklch)
		if alpha > 0 {
			out[name] = fmt.Sprintf("%s / %d%%)", strings.TrimSuffix(out[name], ")"), alpha)
		}
	}
	return out, nil
}

// shade finds the palette colour and shade ref names, and the alpha percentage after its slash, or 0 without one.
func shade(motifs palette.Mappings, ref string) (palette.Color, int, int, error) {
	name, percent, cut := strings.Cut(ref, "/")
	alpha, err := strconv.Atoi(percent)
	if cut && (err != nil || !within(alpha, 1, 99)) {
		return "", 0, 0, fmt.Errorf("%q: alpha is outside 1 to 99", ref)
	}
	i := strings.LastIndexByte(name, '-')
	n, err := strconv.Atoi(name[i+1:])
	if i > 0 && err == nil {
		if color, shade, ok := motifs.Shade(palette.Motif(name[:i]), n); ok {
			return color, shade, alpha, nil
		}
		if color := palette.Color(name[:i]); slices.Contains(palette.Order, color) && slices.Contains(palette.Shades, n) {
			return color, n, alpha, nil
		}
	}
	return "", 0, 0, fmt.Errorf("%q is not a palette shade", ref)
}

// check admits the lexical form of one CSS colour: a hex, an ASCII word, or one call to a colour function, with any nested call a colour function too.
// Its characters stay within ASCII letters, digits, space and # % . , / ( ) + -, so no value can end the declaration, load a url(…), or carry a quote, bracket or control character.
// It does not prove a real colour: notacolor and rgb() pass.
func check(c string) error {
	ok := exact.MatchString(c)
	for _, m := range call.FindAllString(c, -1) {
		ok = ok && slices.Contains(calls, strings.ToLower(strings.TrimSuffix(m, "(")))
	}
	depth := 0
	for i, r := range c {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			ok = ok && (depth > 0 || i == len(c)-1)
		}
	}
	if !ok || depth != 0 {
		return fmt.Errorf("%q is not a single CSS color", c)
	}
	return nil
}
