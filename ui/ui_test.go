package ui

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/cogikyo/hgmx/palette"
)

var update = flag.Bool("update", false, "rewrite testdata golden files")

func TestSchemeGolden(t *testing.T) {
	css, err := Scheme{Seed: "#222536"}.css()
	if err != nil {
		t.Fatal(err)
	}
	golden(t, filepath.Join("testdata", "scheme.css"), css)
}

func golden(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(got, want) {
		return
	}
	g, w := strings.SplitAfter(string(got), "\n"), strings.SplitAfter(string(want), "\n")
	i := 0
	for i < min(len(g), len(w))-1 && g[i] == w[i] {
		i++
	}
	t.Errorf("%s: %d bytes, want %d; line %d differs:\n got %q\nwant %q\nrerun with -update to accept", path, len(got), len(want), i+1, g[i], w[i])
}

func TestScheme(t *testing.T) {
	const seed = "#222536"
	p, err := palette.Generate(seed)
	if err != nil {
		t.Fatal(err)
	}
	shade := func(c palette.Color, n int) string {
		v := p[c].Shades[n]
		return palette.OklchToString(&v.Oklch)
	}
	motifs := palette.DefaultMappings()

	cases := []struct {
		name string
		s    Scheme
		ui   string
		want string
		err  string
	}{
		{name: "motif shade", s: Scheme{Seed: seed}, ui: "primary-401", want: shade(motifs[palette.Primary].Beta, 400)},
		{name: "motif override", s: Scheme{Seed: seed, Motifs: palette.Mappings{palette.Primary: {Alpha: palette.Purple, Beta: palette.Violet}}},
			ui: "primary-401", want: shade(palette.Violet, 400)},
		{name: "alias", s: Scheme{Seed: seed}, ui: "text-strong", want: shade(palette.Surface, 50)},
		{name: "alias to motif", s: Scheme{Seed: seed}, ui: "focus", want: shade(motifs[palette.Primary].Alpha, 400)},
		{name: "Names over alias", s: Scheme{Seed: seed, Names: map[string]string{"focus": "link-401"}},
			ui: "focus", want: shade(motifs[palette.Link].Beta, 400)},
		{name: "Names to palette shade", s: Scheme{Seed: seed, Names: map[string]string{"text-strong": "rose-300"}},
			ui: "text-strong", want: shade(palette.Rose, 300)},
		{name: "Exact over alias", s: Scheme{Seed: seed, Exact: map[string]string{"focus": "#123456"}}, ui: "focus", want: "#123456"},

		{name: "unknown motif", s: Scheme{Seed: seed, Motifs: palette.Mappings{"primry": {Alpha: palette.Blue, Beta: palette.Cobalt}}},
			err: `Scheme.Motifs: "primry" is not a palette motif`},
		{name: "motif without Beta", s: Scheme{Seed: seed, Motifs: palette.Mappings{palette.Delete: {Alpha: palette.Orange}}},
			err: `Scheme.Motifs["delete"]: "" is not a palette color`},
		{name: "bad Seed", s: Scheme{Seed: "not-a-hex"}, err: "Scheme.Seed"},
		{name: "unknown Names key", s: Scheme{Seed: seed, Names: map[string]string{"fokus": "primary-400"}},
			err: `Scheme.Names: "fokus" is not a sheet name`},
		{name: "Names and Exact", s: Scheme{Seed: seed, Names: map[string]string{"focus": "primary-401"}, Exact: map[string]string{"focus": "red"}},
			err: `Scheme.Names["focus"]: also set in Scheme.Exact`},
		{name: "Names value not a shade", s: Scheme{Seed: seed, Names: map[string]string{"focus": "blue-401"}},
			err: `Scheme.Names["focus"]: "blue-401" is not a palette shade`},
		{name: "unknown Exact key", s: Scheme{Seed: seed, Exact: map[string]string{"fokus": "red"}},
			err: `Scheme.Exact: "fokus" is not a sheet name`},
		{name: "Exact not one color", s: Scheme{Seed: seed, Exact: map[string]string{"line": "red; color: blue"}},
			err: `Scheme.Exact["line"]: "red; color: blue" is not a single CSS color`},
		{name: "Exact comment", s: Scheme{Seed: seed, Exact: map[string]string{"line": "red /* x"}},
			err: `Scheme.Exact["line"]: "red /* x" is not a single CSS color`},
		{name: "no Seed", s: Scheme{Exact: map[string]string{"focus": "red"}}, err: "needs Scheme.Seed or a Scheme.Exact color"},
	}
	for _, c := range cases {
		css, err := c.s.css()
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%s: err %v; want %q", c.name, err, c.err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		var got string
		if m := regexp.MustCompile(`--ui-` + c.ui + `: (.*);`).FindSubmatch(css); m != nil {
			got = string(m[1])
		}
		if got != c.want {
			t.Errorf("%s: --ui-%s = %q; want %q", c.name, c.ui, got, c.want)
		}
	}

	var b bytes.Buffer
	motifs.ToMotifs(&b)
	line := regexp.MustCompile(`--color-([a-z]+)-(\d+): var\(--([a-z]+)-(\d+)\);`)
	rows := line.FindAllSubmatch(b.Bytes(), -1)
	if len(rows) == 0 {
		t.Fatal("ToMotifs wrote no motif shades")
	}
	for _, r := range rows {
		n, _ := strconv.Atoi(string(r[2]))
		want, _ := strconv.Atoi(string(r[4]))
		color, got, ok := motifs.Shade(palette.Motif(r[1]), n)
		if !ok || color != palette.Color(r[3]) || got != want {
			t.Errorf("Shade(%s, %d) = %s, %d, %v; ToMotifs maps it to %s-%d", r[1], n, color, got, ok, r[3], want)
		}
	}
}
