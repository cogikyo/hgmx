package ui

import (
	"encoding/json/v2"
	"strings"
	"testing"
)

// fixture stands in for House(), so tests of profile rules do not track ui/house.json.
var fixture = Profile{
	Schema: 1,
	Color:  Color{Seed: "#6a00ff"},
	Radius: Radius{Control: 0.5, Surface: 1},
	Motion: Motion{Min: 100, Max: 400, Cascade: 200, Nav: 80, Ease: [4]float64{0, 0, 0.2, 1}},
	Ground: Ground{Recipe: "lab", Grain: 0.2, Tile: 200},
}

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
			get: radius, want: Radius{Control: 0.5, Surface: 2}},
		{name: "zero counts", layers: []string{`{"schema": 1, "radius": {"control": 0}}`},
			get: radius, want: Radius{Control: 0, Surface: 1}},
		{name: "Exact over Names across layers", layers: []string{`{"schema": 1, "color": {"names": {"focus": "link-401"}}}`, `{"schema": 1, "color": {"exact": {"focus": "#123456"}}}`},
			get: focus, want: "#123456"},
		{name: "other recipe replaces", layers: []string{`{"schema": 1, "ground": {"recipe": "none"}}`},
			get: ground, want: Ground{Recipe: "none"}},
		{name: "other recipe incomplete", layers: []string{`{"schema": 1, "ground": {"recipe": "none"}}`, `{"schema": 1, "ground": {"recipe": "lab", "grain": 0.3}}`},
			err: "missing ground.tile"},
		{name: "none with zero grain", layers: []string{`{"schema": 1, "ground": {"recipe": "none", "grain": 0}}`},
			get: ground, want: Ground{Recipe: "none"}},
		{name: "none with grain", layers: []string{`{"schema": 1, "ground": {"recipe": "none", "grain": 0.1}}`},
			err: "ground.grain: recipe none takes no grain, so it must be 0"},
		{name: "same recipe merges", layers: []string{`{"schema": 1, "ground": {"recipe": "lab", "grain": 0.3}}`},
			get: ground, want: Ground{Recipe: "lab", Grain: 0.3, Tile: 200}},
		{name: "unknown recipe replaces", layers: []string{`{"schema": 1, "ground": {"recipe": "moss"}}`}, err: `ground.recipe: "moss" is not one of`},

		{name: "empty file", layers: []string{``}, err: "unexpected EOF"},
		{name: "unknown key", layers: []string{`{"schema": 1, "radius": {"corner": 1}}`}, err: `unknown object member name "corner"`},
		{name: "null", layers: []string{`{"schema": 1, "radius": {"control": null}}`}, err: "radius.control: null"},
		{name: "no schema", layers: []string{`{"radius": {"control": 1}}`}, err: "missing schema"},
		{name: "other schema", layers: []string{`{"schema": 2}`}, err: "schema 2, want 1"},
		{name: "radius", layers: []string{`{"schema": 1, "radius": {"surface": 4.5}}`}, err: "radius.surface: 4.5 rem is outside 0 to 4"},
		{name: "beat", layers: []string{`{"schema": 1, "motion": {"nav": 2001}}`}, err: "motion.nav: 2001 ms is outside 0 to 2000"},
		{name: "min over max", layers: []string{`{"schema": 1, "motion": {"min": 500}}`}, err: "min 500 ms exceeds max 400 ms"},
		{name: "ease x", layers: []string{`{"schema": 1, "motion": {"ease": [1.5, 0, 0.15, 1]}}`}, err: "motion.ease[0]: 1.5 is outside 0 to 1"},
		{name: "ease y", layers: []string{`{"schema": 1, "motion": {"ease": [0, 2.5, 0.15, 1]}}`}, err: "motion.ease[1]: 2.5 is outside -1 to 2"},
	}
	for _, c := range cases {
		p, err := fixture, error(nil)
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
	doc := func(edit func(map[string]any)) string {
		data, err := json.Marshal(fixture)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		edit(m)
		if data, err = json.Marshal(m); err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	none := fixture
	none.Ground = Ground{Recipe: "none"}
	marshalled, err := json.Marshal(none)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, data, err string }{
		{name: "recipe none", data: doc(func(m map[string]any) { m["ground"] = map[string]any{"recipe": "none"} })},
		{name: "marshalled none", data: string(marshalled)},
		{name: "missing key", data: doc(func(m map[string]any) { delete(m["motion"].(map[string]any), "nav") }), err: "missing motion.nav"},
		{name: "no recipe", data: doc(func(m map[string]any) { m["ground"] = map[string]any{} }), err: "missing ground.recipe"},
	}
	for _, c := range cases {
		_, err := Read([]byte(c.data))
		if c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%s: err %v; want %q", c.name, err, c.err)
		}
	}
}

func TestBaseEdit(t *testing.T) {
	const layer = `{"schema": 1, "radius": {"surface": 2}}`
	edited := fixture
	edited.Radius.Control = 1
	for _, c := range []struct {
		name string
		base Profile
		want string
	}{
		{"base", fixture, "--radius-control: 0.5rem;\n  --radius-surface: 2rem;\n"},
		{"edited base", edited, "--radius-control: 1rem;\n  --radius-surface: 2rem;\n"},
	} {
		p, err := c.base.Layer([]byte(layer))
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
