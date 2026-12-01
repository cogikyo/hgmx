// Package ui serves hgmx's ui sheet: one shared stylesheet and each app's color scheme.
//
// ui.css declares the cascade layer order and puts every rule in layer ui.
// It reads colors only from --ui-* custom properties, which [Scheme] renders into scheme.css.
// Link both through [Handler.Head] before the site's Tailwind stylesheet.
package ui

import (
	"bytes"
	"cmp"
	_ "embed"
	"fmt"
	"html/template"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/cogikyo/hgmx/palette"
	"github.com/cogikyo/hgmx/static"
)

//go:embed ui.css
var sheet []byte

// Path is the URL prefix to mount a [Handler] at.
const Path = "/ui/"

var (
	comment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	use     = regexp.MustCompile(`var\(\s*--ui-([a-z0-9-]+)\s*[,)]`)
	names   = scan(sheet)
	aliases = map[string]string{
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
)

func scan(src []byte) []string {
	var out []string
	for _, m := range use.FindAllSubmatch(comment.ReplaceAll(src, []byte(" ")), -1) {
		out = append(out, string(m[1]))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Scheme is one app's colors for the ui sheet.
// Each name the sheet uses resolves from Exact, then Names, then the sheet's default shade of Seed's palette.
// Motif shades follow palette numbering: primary-400 is the Alpha hue's 400, primary-401 the Beta hue's.
type Scheme struct {
	// Seed is the palette seed hex; leave it empty only when Exact covers every sheet name.
	Seed string
	// Motifs replaces motif-to-hue pairs by motif; others keep [palette.DefaultMappings].
	Motifs palette.Mappings
	// Names re-aliases sheet names onto palette shades, such as "surface-50" or "primary-401".
	Names map[string]string
	// Exact sets sheet names to CSS colors outside the palette; a name set here may not appear in Names.
	Exact map[string]string
}

func (s Scheme) css() ([]byte, error) {
	motifs := palette.DefaultMappings()
	for _, motif := range slices.Sorted(maps.Keys(s.Motifs)) {
		pair := s.Motifs[motif]
		if _, ok := motifs[motif]; !ok {
			return nil, fmt.Errorf("ui: Scheme.Motifs: %q is not a palette motif", motif)
		}
		for _, c := range []palette.Color{pair.Alpha, pair.Beta} {
			if !slices.Contains(palette.Order, c) {
				return nil, fmt.Errorf("ui: Scheme.Motifs[%q]: %q is not a palette color", motif, c)
			}
		}
		motifs[motif] = pair
	}
	var shades palette.Palette
	if s.Seed != "" {
		var err error
		if shades, err = palette.Generate(s.Seed); err != nil {
			return nil, fmt.Errorf("ui: Scheme.Seed: %w", err)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(s.Names)) {
		if !slices.Contains(names, name) {
			return nil, fmt.Errorf("ui: Scheme.Names: %q is not a sheet name", name)
		}
		if _, ok := s.Exact[name]; ok {
			return nil, fmt.Errorf("ui: Scheme.Names[%q]: also set in Scheme.Exact", name)
		}
		if _, _, err := shade(motifs, s.Names[name]); err != nil {
			return nil, fmt.Errorf("ui: Scheme.Names[%q]: %w", name, err)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(s.Exact)) {
		if !slices.Contains(names, name) {
			return nil, fmt.Errorf("ui: Scheme.Exact: %q is not a sheet name", name)
		}
		if err := check(s.Exact[name]); err != nil {
			return nil, fmt.Errorf("ui: Scheme.Exact[%q]: %w", name, err)
		}
	}

	var b bytes.Buffer
	b.WriteString(":root {\n")
	for _, name := range names {
		c, ok := s.Exact[name]
		if !ok {
			color, n, err := shade(motifs, cmp.Or(s.Names[name], aliases[name], name))
			if err != nil {
				return nil, fmt.Errorf("ui: %s: %w", name, err)
			}
			if shades == nil {
				return nil, fmt.Errorf("ui: %s: needs Scheme.Seed or a Scheme.Exact color", name)
			}
			v := shades[color].Shades[n]
			c = palette.OklchToString(&v.Oklch)
		}
		fmt.Fprintf(&b, "  --ui-%s: %s;\n", name, c)
	}
	b.WriteString("}\n")
	return b.Bytes(), nil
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

func check(c string) error {
	if strings.TrimSpace(c) == "" || strings.ContainsAny(c, ";{}\\\n\r") || strings.Contains(c, "/*") || strings.Contains(c, "*/") {
		return fmt.Errorf("%q is not a single CSS color", c)
	}
	return nil
}

// Handler serves ui.css and the scheme's scheme.css with matching link tags.
// Mount it at [Path] without http.StripPrefix.
type Handler struct {
	*static.Server
	head template.HTML
}

// New renders s and fails on a name it cannot resolve or an invalid entry.
func New(s Scheme) (*Handler, error) {
	css, err := s.css()
	if err != nil {
		return nil, err
	}
	h := &Handler{Server: static.Map(Path, map[string][]byte{"ui.css": sheet, "scheme.css": css})}
	base, _ := h.URL("ui.css")
	colors, _ := h.URL("scheme.css")
	h.head = template.HTML(fmt.Sprintf("<link rel=\"stylesheet\" href=\"%s\">\n<link rel=\"stylesheet\" href=\"%s\">", base, colors))
	return h, nil
}

// Head returns the ui and scheme link tags for the document head.
// Put them before the site's Tailwind stylesheet so the sheet's layer order comes first.
func (h *Handler) Head() template.HTML {
	return h.head
}
