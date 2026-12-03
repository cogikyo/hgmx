package main

import (
	"io/fs"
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
