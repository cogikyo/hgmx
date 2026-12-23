package ui

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed house.json
var house []byte

// schema is the profile format version every profile file carries.
const schema = 1

const (
	schemaKey jsontext.Pointer = "/schema"
	groundKey jsontext.Pointer = "/ground"
	recipeKey jsontext.Pointer = "/ground/recipe"
)

var strict = json.RejectUnknownMembers(true)

// Profile is an app's look: a stop on each theme setting, its colours and its page ground.
// Feel, Accent and Corners each name a stop from [Settings].
// Its JSON form is the format of ui/house.json, an app's views/profile.json, and a complete profile.
type Profile struct {
	Schema  int    `json:"schema"`
	Feel    string `json:"feel"`
	Accent  string `json:"accent"`
	Corners string `json:"corners"`
	Color   Color  `json:"color"`
	Ground  Ground `json:"ground"`
}

// House returns the house profile embedded from ui/house.json.
// An app layers its views/profile.json on it with [Profile.Layer].
func House() Profile {
	p, err := Read(house)
	if err != nil {
		panic(err)
	}
	return p
}

// Read decodes a complete profile, which replaces the house profile rather than layering on it.
// It must set every key except the colour maps, seed, and the ground keys its recipe does not take, which may be only 0.
func Read(data []byte) (Profile, error) {
	var p Profile
	if err := json.Unmarshal(data, &p, strict); err != nil {
		return Profile{}, fmt.Errorf("ui: profile: %w", err)
	}
	have, err := members(data)
	if err != nil {
		return Profile{}, err
	}
	if err := complete(have, "", p.Ground.Recipe); err != nil {
		return Profile{}, err
	}
	if _, err := p.css(); err != nil {
		return Profile{}, err
	}
	return p, nil
}

// Layer returns p with one profile layer applied; p is unchanged.
// The layer must carry schema; any other key it leaves out keeps p's value, and a key set to zero counts.
// Objects merge key by key, including the colour maps; arrays and other values replace.
// A layer naming a different ground recipe replaces the whole ground, so it must set every key that recipe takes; a ground key the recipe does not take may be only 0.
func (p Profile) Layer(data []byte) (Profile, error) {
	q := p
	q.Color = p.Color.clone()
	if err := json.Unmarshal(data, &q, strict); err != nil {
		return Profile{}, fmt.Errorf("ui: profile: %w", err)
	}
	have, err := members(data)
	if err != nil {
		return Profile{}, err
	}
	if !have[schemaKey] {
		return Profile{}, fmt.Errorf("ui: profile: missing %s", dotted(schemaKey))
	}
	if have[recipeKey] && q.Ground.Recipe != p.Ground.Recipe {
		if err := complete(have, groundKey, q.Ground.Recipe); err != nil {
			return Profile{}, err
		}
		// Decode the layer's ground alone, so a key the new recipe does not take keeps no value from the layer below.
		var layer struct {
			Ground Ground `json:"ground"`
		}
		if err := json.Unmarshal(data, &layer); err != nil {
			return Profile{}, fmt.Errorf("ui: profile: %w", err)
		}
		q.Ground = layer.Ground
	}
	if _, err := q.css(); err != nil {
		return Profile{}, err
	}
	return q, nil
}

// members reads data as JSON and reports the pointer of every value it sets.
// A null is an error, so no layer can unset a key below it.
func members(data []byte) (map[jsontext.Pointer]bool, error) {
	d := jsontext.NewDecoder(bytes.NewReader(data))
	have := map[jsontext.Pointer]bool{}
	for {
		tok, err := d.ReadToken()
		if err == io.EOF {
			return have, nil
		}
		if err != nil {
			return nil, fmt.Errorf("ui: profile: %w", err)
		}
		if tok.Kind() == 'n' {
			return nil, fmt.Errorf("ui: profile: %s: null", dotted(d.StackPointer()))
		}
		have[d.StackPointer()] = true
	}
}

// complete reports the first key at or below under that a complete profile sets and have lacks.
// A complete profile sets every key a zero [Profile] marshals, which skips omitempty keys, except the ground keys recipe name does not take.
func complete(have map[jsontext.Pointer]bool, under jsontext.Pointer, name string) error {
	if !have[recipeKey] {
		return fmt.Errorf("ui: profile: missing %s", dotted(recipeKey))
	}
	r, err := recipeNamed(name)
	if err != nil {
		return err
	}
	data, err := json.Marshal(Profile{})
	if err != nil {
		return err
	}
	keys, err := members(data)
	if err != nil {
		return err
	}
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		switch {
		case !under.Contains(key):
		case key != groundKey && groundKey.Contains(key) && !r.takes(key.LastToken()):
		case !have[key]:
			return fmt.Errorf("ui: profile: missing %s", dotted(key))
		}
	}
	return nil
}

// css renders profile.css: the profile's own values on :root, a block per stop of each setting, then the ground recipe.
// It holds every value check; [Read], [Profile.Layer] and [New] each call it.
func (p Profile) css() ([]byte, error) {
	if p.Schema != schema {
		return nil, fmt.Errorf("ui: profile: schema %d, want %d", p.Schema, schema)
	}
	feel, err := find("feel", theme.Feels, p.Feel)
	if err != nil {
		return nil, err
	}
	accent, err := find("accent", theme.Accents, p.Accent)
	if err != nil {
		return nil, err
	}
	corners, err := find("corners", theme.Corners, p.Corners)
	if err != nil {
		return nil, err
	}
	ground, err := p.Ground.css()
	if err != nil {
		return nil, err
	}
	want := maps.Clone(roles)
	maps.Copy(want, p.Ground.colors())
	colors, err := p.Color.resolve(accent.Hues, want)
	if err != nil {
		return nil, err
	}

	var b bytes.Buffer
	b.WriteString(":root {\n")
	for _, name := range slices.Sorted(maps.Keys(roles)) {
		fmt.Fprintf(&b, "  --ui-%s: %s;\n", name, colors[name])
	}
	b.WriteString("}\n:root, [data-ui-accent] {\n")
	for _, name := range slices.Sorted(maps.Keys(was)) {
		fmt.Fprintf(&b, "  --ui-%s: var(--ui-%s);\n", name, was[name])
	}
	b.WriteString("}\n:root {\n")
	corners.css(&b)
	feel.css(&b)
	for _, name := range slices.Sorted(maps.Keys(p.Ground.colors())) {
		fmt.Fprintf(&b, "  --%s: %s;\n", name, colors[name])
	}
	b.WriteString("}\n")
	if err := p.stops(&b); err != nil {
		return nil, err
	}
	b.Write(ground)
	return b.Bytes(), nil
}

// dotted names the key at p as the docs do, such as ground.tile.
func dotted(p jsontext.Pointer) string {
	if p == "" {
		return "top level"
	}
	return strings.Join(slices.Collect(p.Tokens()), ".")
}

// num formats f as a CSS number, never in exponent form.
func num(f float64) string {
	if f == 0 {
		return "0"
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// within reports whether lo <= v <= hi; NaN is never within.
func within[T cmp.Ordered](v, lo, hi T) bool {
	return v >= lo && v <= hi
}
