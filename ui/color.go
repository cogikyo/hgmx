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

var (
	comment    = regexp.MustCompile(`(?s)/\*.*?\*/`)
	use        = regexp.MustCompile(`var\(\s*--ui-([a-z0-9-]+)\s*[,)]`)
	sheetNames = scan(sheet)
	colorNames = slices.Concat(sheetNames, groundColors())
	aliases    = map[string]string{
		"text-strong":  "surface-50",
		"text-heading": "surface-100",
		"text-button":  "surface-200",
		"text-label":   "surface-300",
		"text-muted":   "surface-700",
		"line":         "surface-400",
		"line-field":   "surface-800",
		"inset":        "base-900",
		"on-primary":   "base-900",
		"focus":        "primary-400",
	}
	exact = regexp.MustCompile(`^(#([0-9A-Fa-f]{3,4}|[0-9A-Fa-f]{6}|[0-9A-Fa-f]{8})|[A-Za-z]+|[A-Za-z-]+\([A-Za-z0-9 #%.,/()+-]*\))$`)
	call  = regexp.MustCompile(`[A-Za-z0-9-]*\(`)
	calls = []string{"rgb", "rgba", "hsl", "hsla", "hwb", "lab", "lch", "oklab", "oklch", "color", "color-mix", "light-dark"}
)

func scan(src []byte) []string {
	var out []string
	for _, m := range use.FindAllSubmatch(comment.ReplaceAll(src, []byte(" ")), -1) {
		out = append(out, string(m[1]))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Color is a profile's colours.
// Each colour name resolves from Exact, then Names, then the name's default shade of Seed's palette.
// The names are those ui.css reads as --ui-*, plus the ground's colours.
// Motif shades follow palette numbering: primary-400 is the Alpha hue's 400, primary-401 the Beta hue's.
type Color struct {
	// Seed is the palette seed hex; leave it empty only when Exact covers every name rendered.
	Seed string `json:"seed,omitempty"`
	// Motifs replaces motif-to-hue pairs by motif; others keep [palette.DefaultMappings].
	Motifs map[palette.Motif]Hues `json:"motifs,omitempty"`
	// Names re-aliases colour names onto palette shades, such as "surface-50" or "primary-401".
	Names map[string]string `json:"names,omitempty"`
	// Exact sets colour names to CSS colours outside the palette, checked for form only; a name set here wins over Names.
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

// resolve checks c and returns the value of every sheet name and of each name in more,
// which maps the name to its default shade.
func (c Color) resolve(more map[string]string) (map[string]string, error) {
	motifs := palette.DefaultMappings()
	for _, motif := range slices.Sorted(maps.Keys(c.Motifs)) {
		pair := c.Motifs[motif]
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
		if _, _, err := shade(motifs, c.Names[name]); err != nil {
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

	defaults := map[string]string{}
	for _, name := range sheetNames {
		defaults[name] = cmp.Or(aliases[name], name)
	}
	maps.Copy(defaults, more)
	out := make(map[string]string, len(defaults))
	for _, name := range slices.Sorted(maps.Keys(defaults)) {
		if v, ok := c.Exact[name]; ok {
			out[name] = v
			continue
		}
		color, n, err := shade(motifs, cmp.Or(c.Names[name], defaults[name]))
		if err != nil {
			return nil, fmt.Errorf("ui: %s: %w", name, err)
		}
		if shades == nil {
			return nil, fmt.Errorf("ui: %s: needs color.seed or a color.exact value", name)
		}
		d := shades[color].Shades[n]
		out[name] = palette.OklchToString(&d.Oklch)
	}
	return out, nil
}

func shade(motifs palette.Mappings, ref string) (palette.Color, int, error) {
	i := strings.LastIndexByte(ref, '-')
	n, err := strconv.Atoi(ref[i+1:])
	if i > 0 && err == nil {
		if color, shade, ok := motifs.Shade(palette.Motif(ref[:i]), n); ok {
			return color, shade, nil
		}
		if color := palette.Color(ref[:i]); slices.Contains(palette.Order, color) && slices.Contains(palette.Shades, n) {
			return color, n, nil
		}
	}
	return "", 0, fmt.Errorf("%q is not a palette shade", ref)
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
