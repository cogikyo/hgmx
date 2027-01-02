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

const (
	shopCommit             = "1c2c43634e7327e5dc1c06b339fadad1c98ada8c"
	hgmxShopOnlyRefLines   = shopCommit + "\trefs/heads/" + shopBranch + "\n"
	hgmxShopRefLines       = hgmxRefLines + hgmxShopOnlyRefLines
	hgmxShopTaggedRefLines = hgmxShopRefLines + shopCommit + "\trefs/tags/v0.2.5\n"
)

func TestParseHgmxRefs(t *testing.T) {
	want := map[string]string{
		"v0.1.0":         "294690d89e1aea47982c8be93bfb4a011b69b363",
		"v0.1.1":         "294690d89e1aea47982c8be93bfb4a011b69b363",
		"v0.0.33":        "edcd391fa47d0000000000000000000000000000",
		"v0.2.0":         "edcd391fa47d0000000000000000000000000000",
		"v0.3.0-beta.9":  "cccccccccccccccccccccccccccccccccccccccc",
		"v0.3.0-beta.10": "dddddddddddddddddddddddddddddddddddddddd",
		"v0.4.0+meta":    "ffffffffffffffffffffffffffffffffffffffff",
		"v1.0":           "ffffffffffffffffffffffffffffffffffffffff",
		"latest":         "ffffffffffffffffffffffffffffffffffffffff",
	}
	tagsOnly := strings.SplitAfterN(hgmxRefLines, "\n", 2)[1]
	for _, tc := range []struct {
		raw        string
		wantMaster string
		wantShop   string
		wantTags   map[string]string
	}{
		{hgmxRefLines, "294690d89e1aea47982c8be93bfb4a011b69b363", "", want},
		{hgmxShopRefLines, "294690d89e1aea47982c8be93bfb4a011b69b363", shopCommit, want},
		{hgmxShopOnlyRefLines, "", shopCommit, map[string]string{}},
		{tagsOnly, "", "", want},
	} {
		lines := strings.Split(strings.TrimSpace(tc.raw), "\n")
		slices.Reverse(lines)
		for _, input := range []string{tc.raw, strings.Join(lines, "\n")} {
			refs, err := parseHgmxRefs(input)
			if err != nil {
				t.Fatal(err)
			}
			if refs.master != tc.wantMaster {
				t.Fatalf("master: %q; want %q", refs.master, tc.wantMaster)
			}
			if refs.shop != tc.wantShop {
				t.Fatalf("shop: %q; want %q", refs.shop, tc.wantShop)
			}
			if !maps.Equal(refs.tags, tc.wantTags) {
				t.Fatalf("tags: %v; want %v", refs.tags, tc.wantTags)
			}
		}
	}
	for _, input := range []string{
		"not-a-ref",
		strings.ReplaceAll(hgmxRefLines, "294690", "zzzzzz"),
		hgmxRefLines + "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz\trefs/heads/" + shopBranch + "\n",
		hgmxRefLines + shopCommit[:12] + "\trefs/heads/" + shopBranch + "\n",
	} {
		if _, err := parseHgmxRefs(input); err == nil {
			t.Fatalf("invalid refs accepted: %q", input)
		}
	}
}

func TestHgmxTarget(t *testing.T) {
	const master = "294690d89e1a"
	const shop = "1c2c43634e73"
	refs, err := parseHgmxRefs(hgmxRefLines)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		track    hgmxTrack
		required string
		rev      string
		behind   bool
	}{
		{trackMaster, "v0.0.36-0.20261101201201-" + master, master, false},
		{trackMaster, "v0.3.0-beta.10", master, true},
		{trackPublic, "v0.2.0", "v0.3.0-beta.10", true},
		{trackPublic, "v0.3.0-beta.9", "v0.3.0-beta.10", true},
		{trackPublic, "v0.3.0-beta.10", "v0.3.0-beta.10", false},
		{trackPublic, "v0.3.0-beta.10.0.20261204020459-" + master, "v0.3.0-beta.10", false},
		{trackPublic, "v0.3.0", "v0.3.0-beta.10", false},
		{trackPublic, "", "v0.3.0-beta.10", true},
	} {
		rev, behind, err := refs.target(tt.track, tt.required)
		if err != nil || rev != tt.rev || behind != tt.behind {
			t.Errorf("target(%d, %q) = %q, %t, %v; want %q, %t", tt.track, tt.required, rev, behind, err, tt.rev, tt.behind)
		}
	}
	untagged, err := parseHgmxRefs(strings.SplitAfter(hgmxRefLines, "\n")[0])
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := untagged.target(trackPublic, "v0.2.0"); err == nil {
		t.Error("public target without tags: got no error")
	}
	shopOnly, err := parseHgmxRefs(hgmxShopOnlyRefLines)
	if err != nil {
		t.Fatal(err)
	}
	if rev, behind, err := shopOnly.target(trackShop, "v0.0.36-0.20261102010203-"+shop); err != nil || rev != shop || behind {
		t.Errorf("shop-only target = %q, %t, %v; want %q, false, nil", rev, behind, err, shop)
	}
	tagsOnly, err := parseHgmxRefs(strings.SplitAfterN(hgmxRefLines, "\n", 2)[1])
	if err != nil {
		t.Fatal(err)
	}
	for _, missingMaster := range []hgmxRefs{{}, tagsOnly, shopOnly} {
		for _, track := range []hgmxTrack{trackMaster, trackPublic} {
			if _, _, err := missingMaster.target(track, "v0.2.0"); err == nil || !strings.Contains(err.Error(), "missing refs/heads/master") {
				t.Errorf("target(%d) without master = %v; want missing refs/heads/master", track, err)
			}
		}
	}
	for _, missingShop := range []hgmxRefs{{}, refs, tagsOnly} {
		if _, _, err := missingShop.target(trackShop, "v0.0.36-0.20261102010203-"+shop); !errors.Is(err, errMissingShopBranch) {
			t.Errorf("shop target without branch ref: got %v; want %v", err, errMissingShopBranch)
		}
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
		track   hgmxTrack
		version string
		want    string
	}{
		{"current", trackMaster, current, ""},
		{"same-commit", trackMaster, "v0.0.0-20261101201201-" + latest, ""},
		{"annotated-tag", trackMaster, "v0.1.0", ""},
		{"lightweight-tag", trackMaster, "v0.1.1", ""},
		{"old-annotated-tag", trackMaster, "v0.2.0", "go.mod [hgmx-latest] site requires hgmx v0.2.0; master resolves to " + latest + "\n"},
		{"unknown-tag", trackMaster, "v0.3.0", "go.mod [hgmx-latest] site requires hgmx v0.3.0; master resolves to " + latest + "\n"},
		{"newest-tag", trackMaster, "v0.3.0-beta.10", "go.mod [hgmx-latest] site requires hgmx v0.3.0-beta.10; master resolves to " + latest + "\n"},
		{"old-module", trackMaster, "v0.0.33", "go.mod [hgmx-latest] site requires hgmx v0.0.33; master resolves to " + latest + "\n"},
		{"old-commit", trackMaster, "v0.0.36-0.20261101193023-edcd391fa47d", "go.mod [hgmx-latest] site requires hgmx v0.0.36-0.20261101193023-edcd391fa47d; master resolves to " + latest + "\n"},
		{"public-behind", trackPublic, "v0.2.0", "go.mod [hgmx-latest] site requires hgmx v0.2.0; the public ring's newest tag is v0.3.0-beta.10\n"},
		{"public-prerelease-behind", trackPublic, "v0.3.0-beta.9", "go.mod [hgmx-latest] site requires hgmx v0.3.0-beta.9; the public ring's newest tag is v0.3.0-beta.10\n"},
		{"public-on-tag", trackPublic, "v0.3.0-beta.10", ""},
		{"public-above", trackPublic, "v0.3.1-0.20261204020459-" + latest, "go.mod [hgmx-latest] site requires untagged hgmx v0.3.1-0.20261204020459-" + latest + "; the public ring's newest tag is v0.3.0-beta.10\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a := &audit{}
			if err := a.hgmxLatest(refs, tt.track, tt.version); err != nil {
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
	git := "#!/bin/sh\nprintf '%s' \"$GIT_REFS\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(git), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	const mod = "module example.com/site\n\ngo 1.27.0\n\nrequire " + hgmxPath + " v0.2.0\n\ntool " + hgmxTool + "\n"
	const shopTip = "v0.0.36-0.20261102010203-1c2c43634e73"
	const masterTip = "v0.0.36-0.20261101201201-294690d89e1a"
	const oldCommit = "v0.0.36-0.20261101193023-edcd391fa47d"
	shopMod := func(prefix, version string) string {
		return prefix + "module " + shopModule + "\n\ngo 1.27.0\n\nrequire " + hgmxPath + " " + version + "\n\ntool " + hgmxTool + "\n"
	}
	const master = "go.mod [hgmx-latest] site requires hgmx v0.2.0; master resolves to 294690d89e1a\n"
	const tag = "go.mod [hgmx-latest] site requires hgmx v0.2.0; the public ring's newest tag is v0.3.0-beta.10\n"
	const outside = " [hgmx-ring] hgmx:ring outside the comment lines directly above module\n"
	const block = " [hgmx-ring] hgmx:ring with a module block; the ring needs a one-line module statement\n"
	moduleBlock := strings.Replace(mod, "module example.com/site", "module (\n\texample.com/site\n)", 1)
	for _, tt := range []struct {
		name string
		refs string
		mod  string
		want string
	}{
		{"absent", "", mod, master},
		{"public", "", "//hgmx:ring public\n" + mod, tag},
		{"internal", "", "//hgmx:ring internal\n" + mod, master},
		{"public-untagged", "", "//hgmx:ring public\n" + strings.Replace(mod, "v0.2.0", "v0.3.0-beta.10.0.20261204020459-294690d89e1a", 1),
			"go.mod [hgmx-latest] site requires untagged hgmx v0.3.0-beta.10.0.20261204020459-294690d89e1a; the public ring's newest tag is v0.3.0-beta.10\n"},
		{"among-comments", "", "// site\n//hgmx:ring public\n// notes\n" + mod, tag},
		{"crlf", "", strings.ReplaceAll("//hgmx:ring public\n"+mod, "\n", "\r\n"), tag},
		{"module-suffix", "", strings.Replace(mod, "site\n", "site //hgmx:ring public\n", 1), "go.mod:1:25" + outside},
		{"require-block", "", strings.Replace(mod, "require "+hgmxPath+" v0.2.0", "require (\n\t//hgmx:ring public\n\t"+hgmxPath+" v0.2.0\n)", 1), "go.mod:6:2" + outside},
		{"trailing", "", strings.Replace(mod, "v0.2.0", "v0.2.0 //hgmx:ring public", 1), "go.mod:5:40" + outside},
		{"detached", "", "//hgmx:ring public\n\n" + mod, "go.mod:1:1" + outside},
		{"duplicate", "", "//hgmx:ring public\n//hgmx:ring internal\n" + mod, "go.mod:2:1 [hgmx-ring] second ring line; line 1 declares the ring\n"},
		{"above-module-block", "", "//hgmx:ring public\n" + moduleBlock, "go.mod:1:1" + block},
		{"inside-module-block", "", strings.Replace(moduleBlock, "(\n", "(\n\t//hgmx:ring public\n", 1), "go.mod:2:2" + block},
		{"duplicate-require", "", mod + "\nrequire " + hgmxPath + " v0.3.0\n", "go.mod:9:9 [hgmx-latest] second " + hgmxPath + " requirement; line 5 requires v0.2.0\n"},
		{"bad-value", "", "//hgmx:ring parked\n" + mod, `go.mod:1:1 [hgmx-ring] "//hgmx:ring parked" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
		{"extra-text", "", "//hgmx:ring public // betas\n" + mod, `go.mod:1:1 [hgmx-ring] "//hgmx:ring public // betas" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
		{"equals", "", "//hgmx:ring=public\n" + mod, `go.mod:1:1 [hgmx-ring] "//hgmx:ring=public" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
		{"ignore-latest", "", "//hgmx:ignore hgmx-latest beta ring\n//hgmx:ring parked\n" + mod,
			"go.mod:1:1 [hgmx/ignore] unused ignore: no hgmx-latest finding on this or the next line\n" +
				`go.mod:2:1 [hgmx-ring] "//hgmx:ring parked" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
		{"ignore-ring", "", "//hgmx:ignore hgmx-ring beta ring\n//hgmx:ring parked\n" + mod,
			"go.mod:1:1 [hgmx/ignore] hgmx-ring findings cannot be ignored\n" +
				`go.mod:2:1 [hgmx-ring] "//hgmx:ring parked" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
		{"shop-tip", "", shopMod("", shopTip), ""},
		{"shop-old-commit", "", shopMod("", oldCommit),
			"go.mod [hgmx-latest] site requires hgmx " + oldCommit + "; branch " + shopBranch + " resolves to 1c2c43634e73\n"},
		{"shop-master-commit", "", shopMod("", masterTip),
			"go.mod [hgmx-latest] site requires hgmx " + masterTip + "; branch " + shopBranch + " resolves to 1c2c43634e73\n"},
		{"shop-old-tag", "", shopMod("", "v0.2.0"),
			"go.mod [hgmx-latest] site requires hgmx v0.2.0; branch " + shopBranch + " resolves to 1c2c43634e73\n"},
		{"shop-master-tag", "", shopMod("", "v0.1.0"),
			"go.mod [hgmx-latest] site requires hgmx v0.1.0; branch " + shopBranch + " resolves to 1c2c43634e73\n"},
		{"shop-exact-tag", hgmxShopTaggedRefLines, shopMod("", "v0.2.5"),
			"go.mod [hgmx-latest] site requires hgmx v0.2.5; branch " + shopBranch + " resolves to 1c2c43634e73\n"},
		{"shop-explicit-public", "", shopMod("//hgmx:ring public\n", "v0.2.0"), tag},
		{"shop-explicit-internal", "", shopMod("//hgmx:ring internal\n", shopTip),
			"go.mod [hgmx-latest] site requires hgmx " + shopTip + "; master resolves to 294690d89e1a\n"},
		{"shop-invalid-ring", "", shopMod("//hgmx:ring shop\n", shopTip),
			`go.mod:1:1 [hgmx-ring] "//hgmx:ring shop" is neither //hgmx:ring public nor //hgmx:ring internal` + "\n"},
		{"non-shop-on-shop-tip", "", strings.Replace(mod, "v0.2.0", shopTip, 1),
			"go.mod [hgmx-latest] site requires hgmx " + shopTip + "; master resolves to 294690d89e1a\n"},
		{"shop-missing-ref", hgmxRefLines, shopMod("", shopTip),
			"go.mod [hgmx-latest] site requires hgmx " + shopTip + "; branch " + shopBranch + " was not found on remote\n"},
		{"shop-tags-only", strings.SplitAfterN(hgmxRefLines, "\n", 2)[1], shopMod("", shopTip),
			"go.mod [hgmx-latest] site requires hgmx " + shopTip + "; branch " + shopBranch + " was not found on remote\n"},
		{"shop-only-ref", hgmxShopOnlyRefLines, shopMod("", oldCommit),
			"go.mod [hgmx-latest] site requires hgmx " + oldCommit + "; branch " + shopBranch + " resolves to 1c2c43634e73\n"},
		{"non-shop-missing-master", hgmxShopOnlyRefLines, mod, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			refs := tt.refs
			if refs == "" {
				refs = hgmxShopRefLines
			}
			t.Setenv("GIT_REFS", refs)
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
			resolved := a.resolve(true)
			var got strings.Builder
			for _, f := range resolved {
				got.WriteString(f.String() + "\n")
			}
			if got.String() != tt.want {
				t.Fatalf("findings:\n%swant:\n%s", got.String(), tt.want)
			}
			switch tt.name {
			case "shop-master-commit", "shop-old-commit":
				wantFix := "run GOWORK=off go run " + hgmxTool + "@" + shopBranch + " update"
				if len(resolved) != 1 || resolved[0].fix != wantFix {
					t.Fatalf("fix = %q; want %q", resolved[0].fix, wantFix)
				}
			case "shop-missing-ref", "shop-tags-only":
				wantFix := "confirm with the hgmx maintainer that branch " + shopBranch + " exists on the remote"
				if len(resolved) != 1 || resolved[0].fix != wantFix {
					t.Fatalf("fix = %q; want %q", resolved[0].fix, wantFix)
				}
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
		"git": "#!/bin/sh\necho \"git $*\" >> \"$CALLS\"\nprintf '%s' \"$GIT_REFS\"\n",
		"go": "#!/bin/sh\necho \"$GOFLAGS $*\" >> \"$CALLS\"\ncase $1 in\n" +
			"list) echo \"$GO_LIST_OUT\" ;;\n" +
			"get) if [ -n \"$GO_GET_MOD\" ]; then printf '%s' \"$GO_GET_MOD\" > go.mod; else echo edited > go.mod; fi; echo edited > go.sum ;;\n" +
			"mod) if [ -n \"$GO_MOD_FAIL\" ]; then exit 1; fi ;;\n" +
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
	shopMod := func(version string) string {
		return "module " + shopModule + "\n\ngo 1.27.0\n\nrequire " + hgmxPath + " " + version + "\n\ntool " + hgmxTool + "\n"
	}
	const ring = "//hgmx:ring public\n"
	const sum = "example.com/dependency v1.0.0 h1:AAAA=\n"
	const gitCall = "git ls-remote https://" + hgmxPath + " refs/heads/master refs/heads/" + shopBranch + " refs/tags/*\n"
	const skills = "-mod=readonly tool hgmx --log-level info skills\n"
	const skillsMod = "-mod=mod tool hgmx --log-level info skills\n"
	const oldCommit = "v0.0.36-0.20261101193023-edcd391fa47d"
	const masterTip = "v0.0.36-0.20261101201201-294690d89e1a"
	const shopTip = "v0.0.36-0.20261102010203-1c2c43634e73"
	for _, tt := range []struct {
		name    string
		refs    string
		mod     string
		listOut string
		getMod  string
		modFail bool
		synced  bool
		lockSum bool
		code    int
		calls   string
		say     []string
		next    bool
	}{
		{
			name: "duplicate-require", refs: hgmxRefLines, mod: module("v0.2.0") + "\nrequire " + hgmxPath + " v0.3.0\n",
			code: 1, say: []string{"Refusing to update with more than one hgmx requirement"},
		},
		{
			name: "module-block", refs: hgmxRefLines, mod: strings.Replace(module("v0.2.0"), "module example.com/site", "module (\n\t//hgmx:ring public\n\texample.com/site\n)", 1),
			code: 1, say: []string{"Refusing to update with an invalid ring line"},
		},
		{
			name: "public-current", refs: hgmxRefLines, mod: ring + module("v0.3.0-beta.10"), lockSum: true,
			calls: gitCall + skills, say: []string{"already at or above the newest tag v0.3.0-beta.10"}, next: true,
		},
		{
			name: "public-synced", refs: hgmxRefLines, mod: ring + module("v0.3.0-beta.10"), synced: true,
			calls: gitCall + skills, say: []string{"already at or above the newest tag v0.3.0-beta.10"},
		},
		{
			name: "restore", refs: hgmxRefLines, mod: ring + module("v0.2.0"), modFail: true,
			code: 1, calls: gitCall + "-mod=mod get -tool " + hgmxTool + "@v0.3.0-beta.10\n-mod=mod mod tidy\n", say: []string{"Restored go.mod and go.sum"},
		},
		{
			name: "shop-update", refs: hgmxShopRefLines, mod: shopMod(oldCommit),
			listOut: shopTip, getMod: shopMod(shopTip),
			calls: gitCall +
				"-mod=mod list -m -f {{.Version}} " + hgmxPath + "@1c2c43634e73\n" +
				"-mod=mod get -tool " + hgmxTool + "@1c2c43634e73\n" +
				"-mod=mod mod tidy\n" +
				skillsMod,
			say: []string{oldCommit + " → " + shopTip}, next: true,
		},
		{
			name: "shop-missing-ref", refs: hgmxRefLines, mod: shopMod(oldCommit),
			code: 1, calls: gitCall, say: []string{"Could not resolve hgmx branch " + shopBranch + "; update aborted", "missing refs/heads/" + shopBranch},
		},
		{
			name: "shop-downgrade", refs: hgmxShopRefLines, mod: shopMod("v0.3.0-beta.10"),
			listOut: shopTip,
			code:    1, calls: gitCall + "-mod=mod list -m -f {{.Version}} " + hgmxPath + "@1c2c43634e73\n",
			say: []string{"Refusing to downgrade hgmx", shopBranch, "1c2c43634e73"},
		},
		{
			name: "shop-tagged-result", refs: hgmxShopTaggedRefLines, mod: shopMod(oldCommit),
			listOut: "v0.2.5", getMod: shopMod("v0.2.5"),
			code: 1, calls: gitCall +
				"-mod=mod list -m -f {{.Version}} " + hgmxPath + "@1c2c43634e73\n" +
				"-mod=mod get -tool " + hgmxTool + "@1c2c43634e73\n" +
				"-mod=mod mod tidy\n",
			say: []string{"Restored go.mod and go.sum", shopBranch, "v0.2.5"},
		},
		{
			name: "non-shop-master", refs: hgmxShopRefLines, mod: module(oldCommit),
			listOut: masterTip, getMod: module(masterTip),
			calls: gitCall +
				"-mod=mod list -m -f {{.Version}} " + hgmxPath + "@294690d89e1a\n" +
				"-mod=mod get -tool " + hgmxTool + "@294690d89e1a\n" +
				"-mod=mod mod tidy\n" +
				skillsMod,
			say: []string{oldCommit + " → " + masterTip}, next: true,
		},
		{
			name: "non-shop-public", refs: hgmxShopRefLines, mod: ring + module("v0.2.0"),
			getMod: ring + module("v0.3.0-beta.10"),
			calls: gitCall +
				"-mod=mod get -tool " + hgmxTool + "@v0.3.0-beta.10\n" +
				"-mod=mod mod tidy\n" +
				skillsMod,
			say: []string{"v0.2.0 → v0.3.0-beta.10"}, next: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GIT_REFS", tt.refs)
			t.Setenv("GO_LIST_OUT", tt.listOut)
			t.Setenv("GO_GET_MOD", tt.getMod)
			if tt.modFail {
				t.Setenv("GO_MOD_FAIL", "1")
			} else {
				t.Setenv("GO_MOD_FAIL", "")
			}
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
			if code != tt.code || strings.Contains(string(log), "Next: go tool hgmx check") != tt.next {
				t.Fatalf("exit %d, want %d; log:\n%s", code, tt.code, log)
			}
			for _, s := range tt.say {
				if !strings.Contains(string(log), s) {
					t.Fatalf("log missing %q:\n%s", s, log)
				}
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
			wantMod := tt.mod
			wantSum := sum
			if tt.code == 0 && tt.getMod != "" {
				wantMod = tt.getMod
				wantSum = "edited\n"
			}
			for name, want := range map[string]string{"go.mod": wantMod, "go.sum": wantSum} {
				data, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				if string(data) != want {
					t.Fatalf("%s:\n%swant:\n%s", name, data, want)
				}
			}
		})
	}
}
