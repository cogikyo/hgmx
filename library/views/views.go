package views

import (
	"embed"
	"html/template"
	"io/fs"
	"os"

	"github.com/a-h/templ"
	"github.com/cogikyo/hgmx/scripts"
	"github.com/cogikyo/hgmx/static"
	"github.com/cogikyo/hgmx/ui"
)

//go:embed static
var files embed.FS

const Assets = "/static/"

type Config struct {
	Version string
	Static  string        // Development directory; empty uses embedded assets.
	Head    template.HTML // Trusted HTML appended to the document head.
}

type Site struct {
	Static  *static.Server
	Scripts *scripts.Handler
	UI      *ui.Handler
	Version string
	head    template.HTML
}

func New(c Config) (*Site, error) {
	sheet, err := ui.New(ui.Scheme{Seed: "#222536"}) // The seed behind static/css/colors.css; change both together.
	if err != nil {
		return nil, err
	}
	s := &Site{Scripts: scripts.New(scripts.Navigation), UI: sheet, Version: c.Version, head: c.Head}
	if c.Static != "" {
		s.Static = static.Dev(Assets, os.DirFS(c.Static))
		return s, nil
	}
	sub, err := fs.Sub(files, "static")
	if err != nil {
		return nil, err
	}
	if s.Static, err = static.New(Assets, sub); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Site) Page(path, title string, content templ.Component) templ.Component {
	return layout(s, path, title, content)
}
