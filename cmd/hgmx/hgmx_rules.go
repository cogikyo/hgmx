package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

func (a *audit) hgmx() error {
	if a.site.mod.Module.Mod.Path == hgmxPath {
		return nil
	}
	data, err := os.ReadFile(a.site.path("go.mod"))
	if err != nil {
		return err
	}
	public, bad := readRing(a.site.mod, data)
	for _, f := range bad {
		a.report(f)
	}
	if !slices.ContainsFunc(a.site.mod.Tool, func(t *modfile.Tool) bool { return t.Path == hgmxTool }) {
		a.report(finding{file: "go.mod", rule: ruleHgmxTool, msg: "missing tool " + hgmxTool})
	}
	replaces := a.site.hgmxReplaces()
	for _, r := range replaces {
		a.report(finding{
			file: "go.mod", line: r.Syntax.Start.Line, col: r.Syntax.Start.LineRune, rule: ruleHgmxLatest,
			msg: "replace " + r.Old.Path + " overrides the pinned hgmx version",
			fix: "remove this replace; use go.work to develop against a local hgmx checkout",
		})
	}
	if len(bad) > 0 || len(replaces) > 0 || a.site.version(hgmxPath) == "" {
		return nil
	}
	latest, err := latestHgmx(context.Background())
	if err == nil {
		err = a.hgmxLatest(latest, public)
	}
	if err != nil {
		// Keep offline site work possible when the ring's target cannot be resolved.
		newLogger(logLevel, os.Stderr).Warn("Could not resolve "+targetName(public)+"; skipping hgmx-latest", slog.String("error", err.Error()))
	}
	return nil
}

func readRing(mod *modfile.File, data []byte) (public bool, bad []finding) {
	above := map[int]string{}
	for _, c := range mod.Module.Syntax.Before {
		above[c.Start.Line] = strings.TrimSpace(c.Token)
	}
	ring, n := 0, 0
	for line := range strings.Lines(string(data)) {
		n++
		i := strings.Index(line, "hgmx:ring")
		if i < 0 {
			continue
		}
		if j := strings.LastIndex(line[:i], "//"); j >= 0 {
			i = j
		}
		f := finding{file: "go.mod", line: n, col: i + 1, rule: ruleHgmxRing}
		tok, ok := above[n]
		switch {
		case !ok:
			f.msg = "hgmx:ring outside the comment lines directly above module"
		case tok != "//hgmx:ring public" && tok != "//hgmx:ring internal":
			f.msg = fmt.Sprintf("%q is neither //hgmx:ring public nor //hgmx:ring internal", tok)
		case ring > 0:
			f.msg = fmt.Sprintf("second ring line; line %d declares the ring", ring)
		default:
			ring, public = n, tok == "//hgmx:ring public"
			continue
		}
		bad = append(bad, f)
	}
	return public, bad
}

func targetName(public bool) string {
	if public {
		return "hgmx's newest tag"
	}
	return "hgmx master"
}

func (r hgmxRefs) newest() string {
	var newest string
	for tag := range r.tags {
		if semver.Canonical(tag) == tag && semver.Compare(tag, newest) > 0 {
			newest = tag
		}
	}
	return newest
}

func (r hgmxRefs) target(public bool, required string) (rev string, behind bool, err error) {
	if !public {
		return r.master[:12], !r.current(required), nil
	}
	tag := r.newest()
	if tag == "" {
		return "", false, errors.New("hgmx has no semver tag")
	}
	return tag, semver.Compare(tag, required) > 0, nil
}

func (r hgmxRefs) current(version string) bool {
	if rev, err := module.PseudoVersionRev(version); err == nil {
		return rev == r.master[:12]
	}
	return r.tags[version] == r.master
}

func (a *audit) hgmxLatest(latest hgmxRefs, public bool) error {
	v := a.site.version(hgmxPath)
	rev, behind, err := latest.target(public, v)
	if err != nil || !behind {
		return err
	}
	msg := fmt.Sprintf("site requires hgmx %s; master resolves to %s", v, rev)
	if public {
		msg = fmt.Sprintf("site requires hgmx %s; the public ring's newest tag is %s", v, rev)
	}
	a.report(finding{file: "go.mod", rule: ruleHgmxLatest, msg: msg})
	return nil
}
