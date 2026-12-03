package ui

import (
	_ "embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

var (
	//go:embed ground/lab.css
	lab []byte
	//go:embed ground/grain.svg
	grain []byte
)

// recipes maps each ground recipe to everything it adds to a profile.
var recipes = map[string]recipe{
	"lab": {
		keys: []string{"grain", "tile"},
		vars: func(g Ground) (string, error) {
			switch {
			case !within(g.Grain, 0, 1):
				return "", fmt.Errorf("ui: ground.grain: %v is outside 0 to 1", g.Grain)
			case !within(g.Tile, 16, 1024):
				return "", fmt.Errorf("ui: ground.tile: %d px is outside 16 to 1024", g.Tile)
			}
			return fmt.Sprintf("  --grain-opacity: %s;\n  --grain-tile: %dpx;\n", num(g.Grain), g.Tile), nil
		},
		colors: map[string]string{"ground-wash": "sapphire-900", "ground-ember": "orange-950", "ground-grain": "blue-200"},
		css:    lab,
		files:  map[string][]byte{"grain.svg": grain},
	},
	"none": {},
}

type recipe struct {
	keys   []string
	vars   func(Ground) (string, error)
	colors map[string]string
	css    []byte
	files  map[string][]byte
}

// Ground is a profile's page ground, painted only where a page places data-ui="ground".
type Ground struct {
	Recipe string  `json:"recipe"` // "lab" or "none"
	Grain  float64 `json:"grain"`  // lab: grain opacity, 0 to 1
	Tile   int     `json:"tile"`   // lab: grain tile, 16 to 1024 px
}

func recipeNamed(name string) (recipe, error) {
	r, ok := recipes[name]
	if !ok {
		return recipe{}, fmt.Errorf("ui: ground.recipe: %q is not one of %s", name, strings.Join(slices.Sorted(maps.Keys(recipes)), ", "))
	}
	return r, nil
}

func (r recipe) takes(key string) bool {
	return key == "recipe" || slices.Contains(r.keys, key)
}

func groundColors() []string {
	var out []string
	for _, r := range recipes {
		out = slices.AppendSeq(out, maps.Keys(r.colors))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func (g Ground) colors() map[string]string {
	return recipes[g.Recipe].colors
}

func (g Ground) files() map[string][]byte {
	return recipes[g.Recipe].files
}

func (g Ground) css() ([]byte, error) {
	r, err := recipeNamed(g.Recipe)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(g, json.OmitZeroStructFields(true))
	if se := (*json.SemanticError)(nil); errors.As(err, &se) {
		return nil, fmt.Errorf("ui: %s: %w", dotted(groundKey+se.JSONPointer), se.Err)
	}
	if err != nil {
		return nil, err
	}
	var set map[string]any
	if err := json.Unmarshal(data, &set); err != nil {
		return nil, err
	}
	for _, key := range slices.Sorted(maps.Keys(set)) {
		if !r.takes(key) {
			return nil, fmt.Errorf("ui: ground.%s: recipe %s takes no %s, so it must be 0", key, g.Recipe, key)
		}
	}
	if r.vars == nil {
		return r.css, nil
	}
	vars, err := r.vars(g)
	if err != nil {
		return nil, err
	}
	return fmt.Appendf(nil, "[data-ui=\"ground\"] {\n%s}\n%s", vars, r.css), nil
}
