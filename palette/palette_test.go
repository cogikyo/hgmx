package palette

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata golden files")

func TestGenerateGolden(t *testing.T) {
	house, err := Generate("#222536")
	if err != nil {
		t.Fatal(err)
	}
	var css bytes.Buffer
	house.ToCSS(&css)
	golden(t, filepath.Join("testdata", "222536.css"), css.Bytes())

	lines := func(d *ColorDetails) string {
		var s strings.Builder
		for _, n := range Shades {
			v := d.Shades[n]
			fmt.Fprintf(&s, "%s-%d %s\n", d.Color, n, OklchToString(&v.Oklch))
		}
		return s.String()
	}
	for _, seed := range []string{"#f4efe6", "#6a00ff"} {
		p, err := Generate(seed)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		for _, c := range Order {
			if l := lines(p[c]); l != lines(house[c]) {
				b.WriteString(l)
			}
		}
		golden(t, filepath.Join("testdata", seed[1:]+".txt"), b.Bytes())
	}
}

func golden(t *testing.T, path string, got []byte) {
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
	t.Errorf("%s: %d bytes, want %d; line %d differs:\n got %q\nwant %q\nrerun with -update to accept", path, len(got), len(want), i+1, g[i], w[i])
}

func TestToCSSDeterministic(t *testing.T) {
	p, err := Generate("#1e1e2e")
	if err != nil {
		t.Fatal(err)
	}
	var a, b bytes.Buffer
	p.ToCSS(&a)
	p.ToCSS(&b)
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Fatal("ToCSS output differs between renders")
	}
}
