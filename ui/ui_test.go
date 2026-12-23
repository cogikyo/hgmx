package ui

import (
	"bytes"
	"flag"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata golden files")

func TestSchemeGolden(t *testing.T) {
	block, _, ok := strings.Cut(served(t, House()), "}\n")
	if !ok {
		t.Fatal("profile.css has no colour block")
	}
	golden(t, filepath.Join("testdata", "scheme.css"), []byte(block+"}\n"),
		"the house colours changed; if you changed color in ui/house.json on purpose, rewrite the file with go test ./ui -run TestSchemeGolden -update")
}

func golden(t *testing.T, path string, got []byte, fix string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(got, want) {
		return
	}
	g, w := strings.SplitAfter(string(got), "\n"), strings.SplitAfter(string(want), "\n")
	i := 0
	for i < min(len(g), len(w))-1 && g[i] == w[i] {
		i++
	}
	t.Errorf("%s: %d bytes, want %d; line %d differs:\n got %q\nwant %q\n%s", path, len(got), len(want), i+1, g[i], w[i], fix)
}

func served(t *testing.T, p Profile) string {
	t.Helper()
	h, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	u, err := h.URL("profile.css")
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", u, nil))
	return rec.Body.String()
}

func TestRoles(t *testing.T) {
	set := map[string]bool{}
	declared := regexp.MustCompile(`(--[a-z0-9-]+):`)
	for _, css := range []string{served(t, House()), string(sheet)} {
		for _, m := range declared.FindAllStringSubmatch(css, -1) {
			set[m[1]] = true
		}
	}
	for name := range was {
		delete(set, "--ui-"+name)
	}
	_, reference, _ := strings.Cut(Roles, "@theme reference {")
	reference, _, _ = strings.Cut(reference, "}")
	read := regexp.MustCompile(`var\((--[a-z0-9-]+)`)
	comment := regexp.MustCompile(`(?s)/\*.*?\*/`)
	for _, src := range []struct{ name, css string }{
		{"ui.css", string(comment.ReplaceAll(sheet, nil))},
		{"recipe " + House().Ground.Recipe, string(recipes[House().Ground.Recipe].css)},
		{"roles.css", Roles},
	} {
		for _, m := range read.FindAllStringSubmatch(src.css, -1) {
			if !set[m[1]] {
				t.Errorf("%s reads %s, which is not a role", src.name, m[1])
			}
		}
	}
	for _, m := range declared.FindAllStringSubmatch(reference, -1) {
		if !set[m[1]] {
			t.Errorf("roles.css names %s, which the house profile.css does not set", m[1])
		}
	}
}

func TestHandler(t *testing.T) {
	bad := fixture
	bad.Corners = "wavy"
	if _, err := New(bad); err == nil {
		t.Error("New accepted unknown corners")
	}
	none := fixture
	none.Ground = Ground{Recipe: "none"}
	if h, err := New(none); err != nil {
		t.Error(err)
	} else if _, err := h.URL("grain.svg"); err == nil {
		t.Error("recipe none serves grain.svg")
	}
	h, err := New(fixture)
	if err != nil {
		t.Fatal(err)
	}
	get := func(u, typ string) string {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", u, nil))
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != typ {
			t.Errorf("GET %s: %d %q; want 200 %q", u, rec.Code, rec.Header().Get("Content-Type"), typ)
		}
		return rec.Body.String()
	}
	links := regexp.MustCompile(`href="([^"]+)"`).FindAllStringSubmatch(string(h.Head()), -1)
	if len(links) != 2 {
		t.Fatalf("Head() = %q; want two links", h.Head())
	}
	var profile string
	for _, l := range links {
		if css := get(l[1], "text/css; charset=utf-8"); strings.HasSuffix(l[1], "/profile.css") {
			profile = css
		}
	}
	m := regexp.MustCompile(`url\("([^"]+)"\)`).FindStringSubmatch(profile)
	if m == nil {
		t.Fatal("profile.css references no grain")
	}
	base, err := url.Parse(links[1][1])
	if err != nil {
		t.Fatal(err)
	}
	ref, err := url.Parse(m[1])
	if err != nil {
		t.Fatal(err)
	}
	get(base.ResolveReference(ref).String(), "image/svg+xml")
}
