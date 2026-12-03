package ui

import (
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestGround(t *testing.T) {
	for _, c := range []struct {
		name string
		g    Ground
		err  string
	}{
		{name: "grain", g: Ground{Recipe: "lab", Grain: 1.5, Tile: 240}, err: "ground.grain: 1.5 is outside 0 to 1"},
		{name: "tile", g: Ground{Recipe: "lab", Grain: 0.1, Tile: 8}, err: "ground.tile: 8 px is outside 16 to 1024"},
		{name: "none with tile", g: Ground{Recipe: "none", Tile: 240}, err: "ground.tile: recipe none takes no tile, so it must be 0"},
		{name: "NaN grain", g: Ground{Recipe: "lab", Grain: math.NaN(), Tile: 240}, err: "ui: ground.grain: unsupported value: NaN"},
		{name: "unknown recipe", g: Ground{Recipe: "moss"}, err: `ground.recipe: "moss" is not one of`},
	} {
		if _, err := c.g.css(); err == nil || !strings.Contains(err.Error(), c.err) {
			t.Errorf("%s: err %v; want %q", c.name, err, c.err)
		}
	}
}

func TestRecipes(t *testing.T) {
	if names := slices.Sorted(maps.Keys(recipes)); !slices.Equal(names, []string{"lab", "none"}) {
		t.Errorf("recipes are %v; update the Ground.Recipe comment to match", names)
	}
	for name, r := range recipes {
		for color := range r.colors {
			if !strings.HasPrefix(color, "ground-") {
				t.Errorf("recipe %s: color %q does not start with ground-, so it could shadow a sheet name", name, color)
			}
		}
	}
}
