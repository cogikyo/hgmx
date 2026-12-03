package ui

import (
	"encoding/json/v2"
	"strings"
	"testing"
)

func TestLayer(t *testing.T) {
	radius := func(p Profile) any { return p.Radius }
	ground := func(p Profile) any { return p.Ground }
	focus := func(p Profile) any {
		c, err := p.Color.resolve(nil)
		if err != nil {
			return err
		}
		return c["focus"]
	}
	cases := []struct {
		name   string
		layers []string
		get    func(Profile) any
		want   any
		err    string
	}{
		{name: "missing key inherits", layers: []string{`{"schema": 1, "radius": {"surface": 2}}`},
			get: radius, want: Radius{Control: 0.75, Surface: 2}},
		{name: "zero counts", layers: []string{`{"schema": 1, "radius": {"control": 0}}`},
			get: radius, want: Radius{Control: 0, Surface: 1.5}},
		{name: "Exact over Names across layers", layers: []string{`{"schema": 1, "color": {"names": {"focus": "link-401"}}}`, `{"schema": 1, "color": {"exact": {"focus": "#123456"}}}`},
			get: focus, want: "#123456"},
		{name: "other recipe replaces", layers: []string{`{"schema": 1, "ground": {"recipe": "none"}}`},
			get: ground, want: Ground{Recipe: "none"}},
		{name: "other recipe incomplete", layers: []string{`{"schema": 1, "ground": {"recipe": "none"}}`, `{"schema": 1, "ground": {"recipe": "lab", "grain": 0.2}}`},
			err: "missing ground.tile"},
		{name: "none with zero grain", layers: []string{`{"schema": 1, "ground": {"recipe": "none", "grain": 0}}`},
			get: ground, want: Ground{Recipe: "none"}},
		{name: "none with grain", layers: []string{`{"schema": 1, "ground": {"recipe": "none", "grain": 0.1}}`},
			err: "ground.grain: recipe none takes no grain, so it must be 0"},
		{name: "same recipe merges", layers: []string{`{"schema": 1, "ground": {"recipe": "lab", "grain": 0.3}}`},
			get: ground, want: Ground{Recipe: "lab", Grain: 0.3, Tile: 240}},
		{name: "unknown recipe replaces", layers: []string{`{"schema": 1, "ground": {"recipe": "moss"}}`}, err: `ground.recipe: "moss" is not one of`},

		{name: "empty file", layers: []string{``}, err: "unexpected EOF"},
		{name: "unknown key", layers: []string{`{"schema": 1, "radius": {"corner": 1}}`}, err: `unknown object member name "corner"`},
		{name: "null", layers: []string{`{"schema": 1, "radius": {"control": null}}`}, err: "radius.control: null"},
		{name: "no schema", layers: []string{`{"radius": {"control": 1}}`}, err: "missing schema"},
		{name: "other schema", layers: []string{`{"schema": 2}`}, err: "schema 2, want 1"},
		{name: "radius", layers: []string{`{"schema": 1, "radius": {"surface": 4.5}}`}, err: "radius.surface: 4.5 rem is outside 0 to 4"},
		{name: "beat", layers: []string{`{"schema": 1, "motion": {"nav": 2001}}`}, err: "motion.nav: 2001 ms is outside 0 to 2000"},
		{name: "min over max", layers: []string{`{"schema": 1, "motion": {"min": 500}}`}, err: "min 500 ms exceeds max 420 ms"},
		{name: "ease x", layers: []string{`{"schema": 1, "motion": {"ease": [1.5, 0, 0.15, 1]}}`}, err: "motion.ease[0]: 1.5 is outside 0 to 1"},
		{name: "ease y", layers: []string{`{"schema": 1, "motion": {"ease": [0, 2.5, 0.15, 1]}}`}, err: "motion.ease[1]: 2.5 is outside -1 to 2"},
	}
	for _, c := range cases {
		p, err := House(), error(nil)
		for _, l := range c.layers {
			if p, err = p.Layer([]byte(l)); err != nil {
				break
			}
		}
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
		if got := c.get(p); got != c.want {
			t.Errorf("%s: got %+v; want %+v", c.name, got, c.want)
		}
	}
}

func TestRead(t *testing.T) {
	const lab = `{ "recipe": "lab", "grain": 0.16, "tile": 240 }`
	none := House()
	none.Ground = Ground{Recipe: "none"}
	marshalled, err := json.Marshal(none)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, data, err string }{
		{name: "recipe none", data: strings.Replace(string(house), lab, `{ "recipe": "none" }`, 1)},
		{name: "marshalled none", data: string(marshalled)},
		{name: "missing key", data: strings.Replace(string(house), `"nav": 120,`, "", 1), err: "missing motion.nav"},
		{name: "no recipe", data: strings.Replace(string(house), lab, `{}`, 1), err: "missing ground.recipe"},
	}
	for _, c := range cases {
		_, err := Read([]byte(c.data))
		if c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%s: err %v; want %q", c.name, err, c.err)
		}
	}
}

func TestHouseEdit(t *testing.T) {
	const layer = `{"schema": 1, "radius": {"surface": 2}}`
	for _, c := range []struct{ name, house, want string }{
		{"house", string(house), "--radius-control: 0.75rem;\n  --radius-surface: 2rem;\n"},
		{"edited house", strings.Replace(string(house), `"control": 0.75`, `"control": 1`, 1), "--radius-control: 1rem;\n  --radius-surface: 2rem;\n"},
	} {
		base, err := Read([]byte(c.house))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		p, err := base.Layer([]byte(layer))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		css, err := p.css()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if !strings.Contains(string(css), c.want) {
			t.Errorf("%s with the layer: profile.css lacks %q", c.name, c.want)
		}
	}
}
