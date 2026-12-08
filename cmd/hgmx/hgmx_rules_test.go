package main

import (
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const hgmxRefLines = "294690d89e1aea47982c8be93bfb4a011b69b363\trefs/heads/master\n" +
	"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee\trefs/tags/v0.1.0\n" +
	"294690d89e1aea47982c8be93bfb4a011b69b363\trefs/tags/v0.1.0^{}\n" +
	"294690d89e1aea47982c8be93bfb4a011b69b363\trefs/tags/v0.1.1\n" +
	"edcd391fa47d0000000000000000000000000000\trefs/tags/v0.0.33\n" +
	"294690d89e1aea47982c8be93bfb4a011b69b363\trefs/tags/v0.2.0\n" +
	"edcd391fa47d0000000000000000000000000000\trefs/tags/v0.2.0^{}\n" +
	"cccccccccccccccccccccccccccccccccccccccc\trefs/tags/v0.3.0-beta.9\n" +
	"dddddddddddddddddddddddddddddddddddddddd\trefs/tags/v0.3.0-beta.10\n" +
	"ffffffffffffffffffffffffffffffffffffffff\trefs/tags/v0.4.0+meta\n" +
	"ffffffffffffffffffffffffffffffffffffffff\trefs/tags/v1.0\n" +
	"ffffffffffffffffffffffffffffffffffffffff\trefs/tags/latest\n"

func TestParseHgmxRefs(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(hgmxRefLines), "\n")
	slices.Reverse(lines)
	for _, input := range []string{hgmxRefLines, strings.Join(lines, "\n")} {
		refs, err := parseHgmxRefs(input)
		if err != nil {
			t.Fatal(err)
		}
		if refs.master != "294690d89e1aea47982c8be93bfb4a011b69b363" {
			t.Fatalf("master: %s", refs.master)
		}
		want := map[string]string{
			"v0.1.0":         refs.master,
			"v0.1.1":         refs.master,
			"v0.0.33":        "edcd391fa47d0000000000000000000000000000",
			"v0.2.0":         "edcd391fa47d0000000000000000000000000000",
			"v0.3.0-beta.9":  "cccccccccccccccccccccccccccccccccccccccc",
			"v0.3.0-beta.10": "dddddddddddddddddddddddddddddddddddddddd",
			"v0.4.0+meta":    "ffffffffffffffffffffffffffffffffffffffff",
			"v1.0":           "ffffffffffffffffffffffffffffffffffffffff",
			"latest":         "ffffffffffffffffffffffffffffffffffffffff",
		}
		if !maps.Equal(refs.tags, want) {
			t.Fatalf("tags: %v; want %v", refs.tags, want)
		}
	}
	for _, input := range []string{"", "not-a-ref", strings.ReplaceAll(hgmxRefLines, "294690", "zzzzzz"), strings.ReplaceAll(hgmxRefLines, "refs/heads/master", "refs/heads/other")} {
		if _, err := parseHgmxRefs(input); err == nil {
			t.Fatalf("invalid refs accepted: %q", input)
		}
	}
}

func TestHgmxTarget(t *testing.T) {
	const master = "294690d89e1a"
	refs, err := parseHgmxRefs(hgmxRefLines)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		public   bool
		required string
		rev      string
		behind   bool
	}{
		{false, "v0.0.36-0.20261101201201-" + master, master, false},
		{false, "v0.3.0-beta.10", master, true},
		{true, "v0.2.0", "v0.3.0-beta.10", true},
		{true, "v0.3.0-beta.9", "v0.3.0-beta.10", true},
		{true, "v0.3.0-beta.10", "v0.3.0-beta.10", false},
		{true, "v0.3.0-beta.10.0.20261204020459-" + master, "v0.3.0-beta.10", false},
		{true, "v0.3.0", "v0.3.0-beta.10", false},
		{true, "", "v0.3.0-beta.10", true},
	} {
		rev, behind, err := refs.target(tt.public, tt.required)
		if err != nil || rev != tt.rev || behind != tt.behind {
			t.Errorf("target(%t, %q) = %q, %t, %v; want %q, %t", tt.public, tt.required, rev, behind, err, tt.rev, tt.behind)
		}
	}
	untagged, err := parseHgmxRefs(strings.SplitAfter(hgmxRefLines, "\n")[0])
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := untagged.target(true, "v0.2.0"); err == nil {
		t.Error("public target without tags: got no error")
	}
}

func TestHgmxLatest(t *testing.T) {
	const latest = "294690d89e1a"
	const current = "v0.0.36-0.20261101201201-" + latest
	refs, err := parseHgmxRefs(hgmxRefLines)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name    string
		public  bool
		version string
		want    string
	}{
		{"current", false, current, ""},
		{"same-commit", false, "v0.0.0-20261101201201-" + latest, ""},
		{"annotated-tag", false, "v0.1.0", ""},
		{"lightweight-tag", false, "v0.1.1", ""},
		{"old-annotated-tag", false, "v0.2.0", "go.mod [hgmx-latest] site requires hgmx v0.2.0; master resolves to " + latest + "\n"},
		{"unknown-tag", false, "v0.3.0", "go.mod [hgmx-latest] site requires hgmx v0.3.0; master resolves to " + latest + "\n"},
		{"newest-tag", false, "v0.3.0-beta.10", "go.mod [hgmx-latest] site requires hgmx v0.3.0-beta.10; master resolves to " + latest + "\n"},
		{"old-module", false, "v0.0.33", "go.mod [hgmx-latest] site requires hgmx v0.0.33; master resolves to " + latest + "\n"},
		{"old-commit", false, "v0.0.36-0.20261101193023-edcd391fa47d", "go.mod [hgmx-latest] site requires hgmx v0.0.36-0.20261101193023-edcd391fa47d; master resolves to " + latest + "\n"},
		{"public-behind", true, "v0.2.0", "go.mod [hgmx-latest] site requires hgmx v0.2.0; the public ring's newest tag is v0.3.0-beta.10\n"},
		{"public-prerelease-behind", true, "v0.3.0-beta.9", "go.mod [hgmx-latest] site requires hgmx v0.3.0-beta.9; the public ring's newest tag is v0.3.0-beta.10\n"},
		{"public-on-tag", true, "v0.3.0-beta.10", ""},
		{"public-above", true, "v0.3.1-0.20261204020459-" + latest, "go.mod [hgmx-latest] site requires untagged hgmx v0.3.1-0.20261204020459-" + latest + "; the public ring's newest tag is v0.3.0-beta.10\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a := &audit{}
			if err := a.hgmxLatest(refs, tt.public, tt.version); err != nil {
				t.Fatal(err)
			}
			var got strings.Builder
			for _, f := range a.findings {
				got.WriteString(f.String() + "\n")
			}
			if got.String() != tt.want {
				t.Fatalf("findings:\n%swant:\n%s", got.String(), tt.want)
			}
		})
	}
}

func TestHgmxTool(t *testing.T) {
	for _, tool := range []string{"", "tool " + hgmxTool + "\n", "tool (\n\t" + hgmxTool + "\n)\n"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/site\n\ngo 1.27.0\n\n"+tool), 0o644); err != nil {
			t.Fatal(err)
		}
		s, err := loadSite(dir)
		if err != nil {
			t.Fatal(err)
		}
		a := &audit{site: s}
		a.hgmx()
		want := 0
		if tool == "" {
			want = 1
		}
		if len(a.findings) != want || want == 1 && a.findings[0].rule != ruleHgmxTool {
			t.Fatalf("tool %q: findings %v", tool, a.findings)
		}
	}
}

func TestHgmxOffline(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := latestHgmx(context.Background()); !errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("missing git: got %v; want executable not found", err)
	}
	dir := t.TempDir()
	mod := "module example.com/site\n\ngo 1.27.0\n\nrequire " + hgmxPath + " v0.0.33\n\ntool " + hgmxTool + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := loadSite(dir)
	if err != nil {
		t.Fatal(err)
	}
	a := &audit{site: s}
	a.hgmx()
	if len(a.findings) != 0 {
		t.Fatalf("offline findings: %v", a.findings)
	}
}

func TestHgmxRing(t *testing.T) {
	bin := t.TempDir()
	git := "#!/bin/sh\nprintf '%s' '" + hgmxRefLines + "'\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(git), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	const mod = "module example.com/site\n\ngo 1.27.0\n\nrequire " + hgmxPath + " v0.2.0\n\ntool " + hgmxTool + "\n"
	const master = "go.mod [hgmx-latest] site requires hgmx v0.2.0; master resolves to 294690d89e1a\n"
	const tag = "go.mod [hgmx-latest] site requires hgmx v0.2.0; the public ring's newest tag is v0.3.0-beta.10\n"
	const outside = " [hgmx-ring] hgmx:ring outside the comment lines directly above module\n"
	const block = " [hgmx-ring] hgmx:ring with a module block; the ring needs a one-line module statement\n"
	moduleBlock := strings.Replace(mod, "module example.com/site", "module (\n\texample.com/site\n)", 1)
	for _, tt := range []struct {
		name string
		mod  string
		want string
	}{
		{"absent", mod, master},
		{"public", "//hgmx:ring public\n" + mod, tag},
		{"internal", "//hgmx:ring internal\n" + mod, master},
		{"public-untagged", "//hgmx:ring public\n" + strings.Replace(mod, "v0.2.0", "v0.3.0-beta.10.0.20261204020459-294690d89e1a", 1),
			"go.mod [hgmx-latest] site requires untagged hgmx v0.3.0-beta.10.0.20261204020459-294690d89e1a; the public ring's newest tag is v0.3.0-beta.10\n"},
		{"among-comments", "// site\n//hgmx:ring public\n// notes\n" + mod, tag},
		{"crlf", strings.ReplaceAll("//hgmx:ring public\n"+mod, "\n", "\r\n"), tag},
		{"module-suffix", strings.Replace(mod, "site\n", "site //hgmx:ring public\n", 1), "go.mod:1:25" + outside},
		{"require-block", strings.Replace(mod, "require "+hgmxPath+" v0.2.0", "require (\n\t//hgmx:ring public\n\t"+hgmxPath+" v0.2.0\n)", 1), "go.mod:6:2" + outside},
		{"trailing", strings.Replace(mod, "v0.2.0", "v0.2.0 //hgmx:ring public", 1), "go.mod:5:40" + outside},
		{"detached", "//hgmx:ring public\n\n" + mod, "go.mod:1:1" + outside},
		{"duplicate", "//hgmx:ring public\n//hgmx:ring internal\n" + mod, "go.mod:2:1 [hgmx-ring] second ring line; line 1 declares the ring\n"},
		{"above-module-block", "//hgmx:ring public\n" + moduleBlock, "go.mod:1:1" + block},
		{"inside-module-block", strings.Replace(moduleBlock, "(\n", "(\n\t//hgmx:ring public\n", 1), "go.mod:2:2" + block},
		{"duplicate-require", mod + "\nrequire " + hgmxPath + " v0.3.0\n", "go.mod:9:9 [hgmx-latest] second " + hgmxPath + " requirement; line 5 requires v0.2.0\n"},
		{"bad-value", "//hgmx:ring parked\n" + mod, `go.mod:1:1 [hgmx-ring] "//hgmx:ring parked" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
		{"extra-text", "//hgmx:ring public // betas\n" + mod, `go.mod:1:1 [hgmx-ring] "//hgmx:ring public // betas" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
		{"equals", "//hgmx:ring=public\n" + mod, `go.mod:1:1 [hgmx-ring] "//hgmx:ring=public" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
		{"ignore-latest", "//hgmx:ignore hgmx-latest beta ring\n//hgmx:ring parked\n" + mod,
			"go.mod:1:1 [hgmx/ignore] unused ignore: no hgmx-latest finding on this or the next line\n" +
				`go.mod:2:1 [hgmx-ring] "//hgmx:ring parked" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
		{"ignore-ring", "//hgmx:ignore hgmx-ring beta ring\n//hgmx:ring parked\n" + mod,
			"go.mod:1:1 [hgmx/ignore] hgmx-ring findings cannot be ignored\n" +
				`go.mod:2:1 [hgmx-ring] "//hgmx:ring parked" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(tt.mod), 0o644); err != nil {
				t.Fatal(err)
			}
			s, err := loadSite(dir)
			if err != nil {
				t.Fatal(err)
			}
			a := &audit{site: s}
			if err := a.directives("go.mod"); err != nil {
				t.Fatal(err)
			}
			a.hgmx()
			var got strings.Builder
			for _, f := range a.resolve(true) {
				got.WriteString(f.String() + "\n")
			}
			if got.String() != tt.want {
				t.Fatalf("findings:\n%swant:\n%s", got.String(), tt.want)
			}
		})
	}
}

func TestHgmxReplace(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, tt := range []struct {
		name    string
		replace string
		paths   []string
	}{
		{"module", "replace " + hgmxPath + " => ../hgmx\n", []string{hgmxPath}},
		{"versioned-block", "replace (\n\t" + hgmxPath + " v0.0.33 => " + hgmxPath + " v0.0.32\n)\n", []string{hgmxPath}},
		{"tool", "replace " + hgmxTool + " => ../hgmx/cmd/hgmx\n", []string{hgmxTool}},
		{"multiple", "replace (\n\t" + hgmxPath + " => ../hgmx\n\t" + hgmxTool + " => ../hgmx/cmd/hgmx\n)\n", []string{hgmxPath, hgmxTool}},
		{"unrelated", "replace example.com/dependency => ../dependency\n", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			mod := "module example.com/site\n\ngo 1.27.0\n\ntool " + hgmxTool + "\n\nrequire " + hgmxPath + " v0.0.36-0.20261101193023-edcd391fa47d\n\n" + tt.replace
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
				t.Fatal(err)
			}
			s, err := loadSite(dir)
			if err != nil {
				t.Fatal(err)
			}
			a := &audit{site: s}
			a.hgmx()
			if len(a.findings) != len(tt.paths) {
				t.Fatalf("findings: %v; want %d", a.findings, len(tt.paths))
			}
			for i, path := range tt.paths {
				f := a.findings[i]
				if f.rule != ruleHgmxLatest || f.file != "go.mod" || f.line == 0 {
					t.Fatalf("unexpected finding: %+v", f)
				}
				if !strings.Contains(strings.Split(mod, "\n")[f.line-1], path) {
					t.Fatalf("finding points to the wrong line: %+v", f)
				}
				if f.msg != "replace "+path+" overrides the pinned hgmx version" || f.fix != "remove this replace; use go.work to develop against a local hgmx checkout" {
					t.Fatalf("unexpected finding: %+v", f)
				}
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	bin := t.TempDir()
	calls := filepath.Join(t.TempDir(), "calls")
	for name, script := range map[string]string{
		"git": "#!/bin/sh\necho git >> \"$CALLS\"\nprintf '%s' '" + hgmxRefLines + "'\n",
		"go": "#!/bin/sh\necho \"$GOFLAGS $*\" >> \"$CALLS\"\ncase $1 in\n" +
			"get) echo edited > go.mod; echo edited > go.sum ;;\n" +
			"mod) exit 1 ;;\n" +
			"tool) echo synced > .agents/skills/hgmx.sum ;;\n" +
			"esac\n",
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	t.Setenv("CALLS", calls)
	level := logLevel
	logLevel = "info"
	t.Cleanup(func() { logLevel = level })
	module := func(version string) string {
		return "module example.com/site\n\ngo 1.27.0\n\nrequire " + hgmxPath + " " + version + "\n\ntool " + hgmxTool + "\n"
	}
	const ring = "//hgmx:ring public\n"
	const sum = "example.com/dependency v1.0.0 h1:AAAA=\n"
	const skills = "-mod=readonly tool hgmx --log-level info skills\n"
	for _, tt := range []struct {
		name    string
		mod     string
		synced  bool
		lockSum bool
		code    int
		calls   string
		say     string
		next    bool
	}{
		{
			name: "duplicate-require", mod: module("v0.2.0") + "\nrequire " + hgmxPath + " v0.3.0\n",
			code: 1, say: "Refusing to update with more than one hgmx requirement",
		},
		{
			name: "module-block", mod: strings.Replace(module("v0.2.0"), "module example.com/site", "module (\n\t//hgmx:ring public\n\texample.com/site\n)", 1),
			code: 1, say: "Refusing to update with an invalid ring line",
		},
		{
			name: "public-current", mod: ring + module("v0.3.0-beta.10"), lockSum: true,
			calls: "git\n" + skills, say: "already at or above the newest tag v0.3.0-beta.10", next: true,
		},
		{
			name: "public-synced", mod: ring + module("v0.3.0-beta.10"), synced: true,
			calls: "git\n" + skills, say: "already at or above the newest tag v0.3.0-beta.10",
		},
		{
			name: "restore", mod: ring + module("v0.2.0"),
			code: 1, calls: "git\n-mod=mod get -tool " + hgmxTool + "@v0.3.0-beta.10\n-mod=mod mod tidy\n", say: "Restored go.mod and go.sum",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, skillsDir), 0o755); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{"go.mod": tt.mod, "go.sum": sum}
			if tt.synced {
				files[filepath.Join(skillsDir, "hgmx.sum")] = "synced\n"
			}
			for name, data := range files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if tt.lockSum {
				if err := os.Chmod(filepath.Join(dir, "go.sum"), 0); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Remove(calls); err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
			out, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
			if err != nil {
				t.Fatal(err)
			}
			t.Chdir(dir)
			stderr := os.Stderr
			os.Stderr = out
			code := updateCmd()
			os.Stderr = stderr
			if err := out.Close(); err != nil {
				t.Fatal(err)
			}
			log, err := os.ReadFile(out.Name())
			if err != nil {
				t.Fatal(err)
			}
			if code != tt.code || !strings.Contains(string(log), tt.say) || strings.Contains(string(log), "Next: go tool hgmx check") != tt.next {
				t.Fatalf("exit %d, want %d; log:\n%s", code, tt.code, log)
			}
			got, err := os.ReadFile(calls)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
			if string(got) != tt.calls {
				t.Fatalf("calls:\n%swant:\n%s", got, tt.calls)
			}
			if err := os.Chmod(filepath.Join(dir, "go.sum"), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"go.mod", "go.sum"} {
				data, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				if string(data) != files[name] {
					t.Fatalf("%s changed:\n%s", name, data)
				}
			}
		})
	}
}
