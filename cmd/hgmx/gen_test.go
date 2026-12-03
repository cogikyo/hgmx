package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/cogikyo/hgmx"
	"github.com/cogikyo/hgmx/ui"
)

func TestLibraryRolesCurrent(t *testing.T) {
	have, err := fs.ReadFile(hgmx.LibraryFS, "library/"+cssRoles)
	if err != nil {
		t.Fatal(err)
	}
	if string(have) != ui.Roles {
		t.Errorf("library/%s differs from ui/roles.css; copy ui/roles.css over it", cssRoles)
	}
}

func TestRoles(t *testing.T) {
	for _, c := range []struct {
		name, main, roles string
		current, imported bool
	}{
		{name: "wired", main: rolesLine, roles: ui.Roles, current: true, imported: true},
		{name: "BOM, CRLF, tab, single quotes, a layer", main: "\ufeff\t@import\t'./roles.css' layer(theme);\r\n", roles: "stale", imported: true},
		{name: "glob in a source, then a comment", main: "@source \"../../pages/*.html\";\n" + rolesLine + "\n/* later */\n", imported: true},
		{name: "glob in a source, then another", main: "@source \"../../pages/*.html\";\n" + rolesLine + "\n@source \"../../**/*.go\";\n", imported: true},
		{name: "inside a string", main: `.a { content: '` + rolesLine + `'; }`},
		{name: "comment for a space", main: `@import/*c*/"./roles.css";`},
		{name: "form feed for a space", main: "@import\f\"./roles.css\";"},
		{name: "line inside a multi-line comment still counts", main: "/*\n" + rolesLine + "\n*/\n", imported: true},
	} {
		s := site{dir: t.TempDir()}
		if err := os.MkdirAll(filepath.Dir(s.path(cssInput)), 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, s.dir, cssInput, c.main)
		if c.roles != "" {
			write(t, s.dir, cssRoles, c.roles)
		}
		current, imported, err := roles(s)
		if err != nil || current != c.current || imported != c.imported {
			t.Errorf("%s: current %v, imported %v, err %v; want %v, %v", c.name, current, imported, err, c.current, c.imported)
		}
	}

	s := site{dir: t.TempDir()}
	if err := os.MkdirAll(s.path(cssRoles), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, s.dir, cssInput, rolesLine)
	if _, _, err := roles(s); err == nil {
		t.Error("roles.css as a directory: no error")
	}
}
