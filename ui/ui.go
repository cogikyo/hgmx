// Package ui serves hgmx's shared stylesheet, ui.css, and profile.css, which [New] renders from an app's [Profile].
// The profile is [House] with the app's layer applied by [Profile.Layer], or a complete profile from [Read].
//
// ui.css declares the cascade layer order and puts every rule in layer ui.
// It is ui/ui.css, which holds what every part shares, then each family's own file from ui/css in name order.
// It reads colours from the --ui-* properties and corners and motion from the role properties, all set by profile.css.
// Link both through [Handler.Head] before the site's Tailwind stylesheet.
package ui

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"maps"
	"slices"

	"github.com/cogikyo/hgmx/static"
)

//go:embed ui.css
var base []byte

//go:embed css/*.css
var families embed.FS

var sheet = func() []byte {
	out := slices.Clone(base)
	files, err := fs.Glob(families, "css/*.css")
	if err != nil {
		panic(err)
	}
	for _, name := range files {
		css, err := families.ReadFile(name)
		if err != nil {
			panic(err)
		}
		out = append(append(out, '\n'), css...)
	}
	return out
}()

//go:embed scripts/wave.js
var Wave embed.FS

// Roles is roles.css, the Tailwind theme that names the role properties profile.css sets as utilities,
// such as rounded-control and duration-beat-min. It holds no values; hgmx gen writes it into each site.
//
//go:embed roles.css
var Roles string

// Path is the URL prefix to mount a [Handler] at.
const Path = "/ui/"

// Handler serves ui.css, the profile's profile.css and its ground recipe's files, with matching link tags.
// Mount it at [Path] without http.StripPrefix.
type Handler struct {
	*static.Server
	head template.HTML
}

// New renders p into profile.css and fails on an invalid profile, including one built as a Go literal.
func New(p Profile) (*Handler, error) {
	css, err := p.css()
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{"ui.css": sheet, "profile.css": css}
	maps.Copy(files, p.Ground.files())
	h := &Handler{Server: static.Map(Path, files)}
	base, _ := h.URL("ui.css")
	profile, _ := h.URL("profile.css")
	h.head = template.HTML(fmt.Sprintf("<link rel=\"stylesheet\" href=\"%s\">\n<link rel=\"stylesheet\" href=\"%s\">", base, profile))
	return h, nil
}

// Head returns the ui and profile link tags for the document head.
// Put them before the site's Tailwind stylesheet so the sheet's layer order comes first.
func (h *Handler) Head() template.HTML {
	return h.head
}
