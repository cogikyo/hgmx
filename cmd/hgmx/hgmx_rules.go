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

type hgmxTrack int

const (
	trackMaster hgmxTrack = iota
	trackPublic
	trackShop
)

func (a *audit) hgmx() {
	if a.site.mod.Module.Mod.Path == hgmxPath {
		return
	}
	track, bad := a.site.ring()
	version, dups := a.site.hgmxPin()
	for _, f := range slices.Concat(bad, dups) {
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
	if len(bad) > 0 || len(dups) > 0 || len(replaces) > 0 || version == "" {
		return
	}
	latest, err := latestHgmx(context.Background())
	if err == nil {
		err = a.hgmxLatest(latest, track, version)
	}
	if err != nil {
		// Keep offline site work possible when the ring's target cannot be resolved.
		newLogger(logLevel, os.Stderr).Warn("Could not resolve "+targetName(track)+"; skipping hgmx-latest", slog.String("error", err.Error()))
	}
}

func (s site) ring() (track hgmxTrack, bad []finding) {
	module := s.mod.Module.Syntax
	above := map[int]string{}
	for _, c := range module.Before {
		above[c.Start.Line] = strings.TrimSpace(c.Token)
	}
	ring, n := 0, 0
	for line := range strings.Lines(string(s.raw)) {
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
		case module.InBlock:
			f.msg = "hgmx:ring with a module block; the ring needs a one-line module statement"
			f.fix = "write module " + s.mod.Module.Mod.Path + " on one line, then keep at most one //hgmx:ring public or //hgmx:ring internal line directly above it"
		case !ok:
			f.msg = "hgmx:ring outside the comment lines directly above module"
		case tok != "//hgmx:ring public" && tok != "//hgmx:ring internal":
			f.msg = fmt.Sprintf("%q is neither //hgmx:ring public nor //hgmx:ring internal", tok)
		case ring > 0:
			f.msg = fmt.Sprintf("second ring line; line %d declares the ring", ring)
		default:
			ring = n
			if tok == "//hgmx:ring public" {
				track = trackPublic
			} else {
				track = trackMaster
			}
			continue
		}
		bad = append(bad, f)
	}
	if ring == 0 && s.mod.Module.Mod.Path == shopModule {
		track = trackShop
	}
	return track, bad
}

func (s site) hgmxPin() (version string, dups []finding) {
	var first *modfile.Require
	for _, r := range s.mod.Require {
		switch {
		case r.Mod.Path != hgmxPath:
		case first == nil:
			first = r
		default:
			dups = append(dups, finding{
				file: "go.mod", line: r.Syntax.Start.Line, col: modCol(r.Syntax), rule: ruleHgmxLatest,
				msg: fmt.Sprintf("second %s requirement; line %d requires %s", hgmxPath, first.Syntax.Start.Line, first.Mod.Version),
				fix: "keep one " + hgmxPath + " requirement and delete the others",
			})
		}
	}
	if first == nil || len(dups) > 0 {
		return "", dups
	}
	return first.Mod.Version, nil
}

func targetName(t hgmxTrack) string {
	switch t {
	case trackPublic:
		return "hgmx's newest tag"
	case trackShop:
		return "hgmx branch " + shopBranch
	default:
		return "hgmx master"
	}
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

var errMissingShopBranch = errors.New("git ls-remote: missing refs/heads/" + shopBranch)

func (r hgmxRefs) target(t hgmxTrack, required string) (rev string, behind bool, err error) {
	switch t {
	case trackShop:
		if r.shop == "" {
			return "", false, errMissingShopBranch
		}
		return r.shop[:12], !r.onShop(required), nil
	case trackPublic:
		if r.master == "" {
			return "", false, errors.New("git ls-remote: missing refs/heads/master")
		}
		tag := r.newest()
		if tag == "" {
			return "", false, errors.New("hgmx has no semver tag")
		}
		return tag, semver.Compare(tag, required) > 0, nil
	default:
		if r.master == "" {
			return "", false, errors.New("git ls-remote: missing refs/heads/master")
		}
		return r.master[:12], !r.current(required), nil
	}
}

func (r hgmxRefs) current(version string) bool {
	if rev, err := module.PseudoVersionRev(version); err == nil {
		return rev == r.master[:12]
	}
	return r.tags[version] == r.master
}

func (r hgmxRefs) onShop(version string) bool {
	rev, err := module.PseudoVersionRev(version)
	return err == nil && rev == r.shop[:12]
}

func (a *audit) hgmxLatest(latest hgmxRefs, t hgmxTrack, v string) error {
	rev, behind, err := latest.target(t, v)
	if errors.Is(err, errMissingShopBranch) {
		a.report(finding{
			file: "go.mod",
			rule: ruleHgmxLatest,
			msg:  fmt.Sprintf("site requires hgmx %s; branch %s was not found on remote", v, shopBranch),
			fix:  "confirm with the hgmx maintainer that branch " + shopBranch + " exists on the remote",
		})
		return nil
	}
	if err != nil {
		return err
	}
	f := finding{file: "go.mod", rule: ruleHgmxLatest}
	switch {
	case behind && t == trackPublic:
		f.msg = fmt.Sprintf("site requires hgmx %s; the public ring's newest tag is %s", v, rev)
	case behind && t == trackShop:
		f.msg = fmt.Sprintf("site requires hgmx %s; branch %s resolves to %s", v, shopBranch, rev)
		f.fix = "run GOWORK=off go run " + hgmxTool + "@" + shopBranch + " update"
	case behind:
		f.msg = fmt.Sprintf("site requires hgmx %s; master resolves to %s", v, rev)
	case t == trackPublic && module.IsPseudoVersion(v):
		f.msg = fmt.Sprintf("site requires untagged hgmx %s; the public ring's newest tag is %s", v, rev)
		f.fix = fmt.Sprintf("pin %s and drop code needing newer hgmx, or wait for the next tag", rev)
	default:
		return nil
	}
	a.report(f)
	return nil
}
