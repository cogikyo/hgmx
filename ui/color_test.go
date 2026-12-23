package ui

import (
	"bytes"
	"maps"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/cogikyo/hgmx/palette"
)

func TestColor(t *testing.T) {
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
	want := maps.Clone(roles)
	maps.Copy(want, recipes["lab"].colors)

	cases := []struct {
		name string
		c    Color
		ui   string
		want string
		err  string
	}{
		{name: "motif shade", c: Color{Seed: seed}, ui: "accent-hover", want: shade(palette.Rose, 400)},
		{name: "motif override", c: Color{Seed: seed, Motifs: map[palette.Motif]Hues{palette.Link: {Alpha: palette.Purple, Beta: palette.Violet}}},
			ui: "link-hover", want: shade(palette.Violet, 400)},
		{name: "alias", c: Color{Seed: seed}, ui: "text", want: shade(palette.Surface, 50)},
		{name: "alias to motif", c: Color{Seed: seed}, ui: "focus", want: shade(palette.Pink, 400)},
		{name: "ground default", c: Color{Seed: seed}, ui: "ground-wash", want: shade(palette.Sapphire, 900)},
		{name: "Names over alias", c: Color{Seed: seed, Names: map[string]string{"focus": "link-401"}},
			ui: "focus", want: shade(motifs[palette.Link].Beta, 400)},
		{name: "Names to palette shade", c: Color{Seed: seed, Names: map[string]string{"text": "rose-300"}},
			ui: "text", want: shade(palette.Rose, 300)},
		{name: "Exact over alias", c: Color{Seed: seed, Exact: map[string]string{"focus": "#123456"}}, ui: "focus", want: "#123456"},
		{name: "Exact over Names", c: Color{Seed: seed, Names: map[string]string{"focus": "primary-401"}, Exact: map[string]string{"focus": "red"}},
			ui: "focus", want: "red"},

		{name: "unknown motif", c: Color{Seed: seed, Motifs: map[palette.Motif]Hues{"lnk": {Alpha: palette.Blue, Beta: palette.Cobalt}}},
			err: `color.motifs: "lnk" is not a palette motif`},
		{name: "motif without Beta", c: Color{Seed: seed, Motifs: map[palette.Motif]Hues{palette.Delete: {Alpha: palette.Orange}}},
			err: `color.motifs["delete"]: "" is not a palette color`},
		{name: "bad Seed", c: Color{Seed: "not-a-hex"}, err: "color.seed"},
		{name: "unknown Names key", c: Color{Seed: seed, Names: map[string]string{"fokus": "primary-400"}},
			err: `color.names: "fokus" is not a color name`},
		{name: "Names value not a shade", c: Color{Seed: seed, Names: map[string]string{"focus": "blue-401"}},
			err: `color.names["focus"]: "blue-401" is not a palette shade`},
		{name: "unknown Exact key", c: Color{Seed: seed, Exact: map[string]string{"fokus": "red"}},
			err: `color.exact: "fokus" is not a color name`},
		{name: "no Seed", c: Color{Exact: map[string]string{"focus": "red"}}, err: "needs color.seed or a color.exact value"},
	}
	for _, c := range cases {
		got, err := c.c.resolve(Hues{Alpha: palette.Pink, Beta: palette.Rose}, want)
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
		if got[c.ui] != c.want {
			t.Errorf("%s: %s = %q; want %q", c.name, c.ui, got[c.ui], c.want)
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

func TestExact(t *testing.T) {
	for _, c := range []string{"#71324b", "#c8142f", "#fffaee", "#FFFAF0", "rgb(214 91 137 / 0.55)", "color-mix(in oklch, red 40%, transparent)"} {
		if err := check(c); err != nil {
			t.Errorf("check(%q): %v", c, err)
		}
	}
	for _, c := range []string{
		"url(//x.test/a.svg)", "rgb(url(x) 0 0)", "red\f", `"red"`, "'red'", "rgb[1 2 3]",
		"rgb(1 2 3", "rgb(1 2 3))", "rgb(1 2 3) red", "red; color: blue", "red /* x", "",
		"rgb(a1rgb(0 0 0))", "o\u212alch(0.5 0.1 120)", "\u017fienna",
	} {
		if err := check(c); err == nil {
			t.Errorf("check(%q) passed", c)
		}
	}
}
