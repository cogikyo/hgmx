package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

const (
	hgmxPath   = "github.com/cogikyo/hgmx"
	hgmxTool   = hgmxPath + "/cmd/hgmx"
	shopModule = "github.com/cogikyo/alrodriguez.studio"
	shopBranch = "alrodriguez-studio"
)

func moduleEnv() []string {
	return append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GIT_TERMINAL_PROMPT=0")
}

type hgmxRefs struct {
	master string
	shop   string
	tags   map[string]string
}

func latestHgmx(ctx context.Context) (hgmxRefs, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "ls-remote", "https://"+hgmxPath, "refs/heads/master", "refs/heads/"+shopBranch, "refs/tags/*")
	cmd.Env = moduleEnv()
	cmd.WaitDelay = 100 * time.Millisecond
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return hgmxRefs{}, fmt.Errorf("git ls-remote: %w", ctx.Err())
		}
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			err = fmt.Errorf("%w: %s", err, msg)
		}
		return hgmxRefs{}, fmt.Errorf("git ls-remote: %w", err)
	}
	return parseHgmxRefs(string(out))
}

func parseHgmxRefs(out string) (hgmxRefs, error) {
	refs := hgmxRefs{tags: make(map[string]string)}
	for line := range strings.Lines(out) {
		fields := strings.Fields(line)
		if len(fields) != 2 || len(fields[0]) != 40 {
			return hgmxRefs{}, fmt.Errorf("git ls-remote: invalid ref response %q", line)
		}
		if _, err := hex.DecodeString(fields[0]); err != nil {
			return hgmxRefs{}, fmt.Errorf("git ls-remote: invalid object %q: %w", fields[0], err)
		}
		commit, ref := fields[0], fields[1]
		switch ref {
		case "refs/heads/master":
			refs.master = commit
			continue
		case "refs/heads/" + shopBranch:
			refs.shop = commit
			continue
		}
		if tag, ok := strings.CutPrefix(ref, "refs/tags/"); ok {
			if name, peeled := strings.CutSuffix(tag, "^{}"); peeled {
				refs.tags[name] = commit
			} else if refs.tags[tag] == "" {
				refs.tags[tag] = commit
			}
		}
	}
	return refs, nil
}

func hgmxVersion(ctx context.Context, commit string) (string, error) {
	dir, err := os.MkdirTemp("", "hgmx-version-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	cmd := exec.CommandContext(ctx, "go", "list", "-m", "-f", "{{.Version}}", hgmxPath+"@"+commit)
	cmd.Dir, cmd.Env = dir, moduleEnv()
	cmd.WaitDelay = 100 * time.Millisecond
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			err = fmt.Errorf("%w: %s", err, msg)
		}
		return "", fmt.Errorf("go list: %w", err)
	}
	v := strings.TrimSpace(string(out))
	if !semver.IsValid(v) {
		return "", fmt.Errorf("invalid hgmx version %q for commit %s", v, commit)
	}
	return v, nil
}

func (s site) version(path string) string {
	for _, r := range s.mod.Require {
		if r.Mod.Path == path {
			return r.Mod.Version
		}
	}
	return ""
}

func (s site) hgmxReplaces() []*modfile.Replace {
	var out []*modfile.Replace
	for _, r := range s.mod.Replace {
		if r.Old.Path == hgmxPath || r.Old.Path == hgmxTool {
			out = append(out, r)
		}
	}
	return out
}

func updateCmd() int {
	log := newLogger(logLevel, os.Stderr)
	s, err := loadSite(".")
	if err != nil {
		log.Error("Failed to read go.mod; run update from the site's module root", slog.String("error", err.Error()))
		return 1
	}
	if s.mod.Module.Mod.Path == hgmxPath {
		log.Error("Refusing to update inside the hgmx module; run update from a site's module root")
		return 1
	}
	replaces := s.hgmxReplaces()
	for _, r := range replaces {
		log.Error("Refusing to update with an hgmx replace; remove this line and use go.work to develop against a local hgmx checkout",
			slog.String("file", "go.mod"), slog.Int("line", r.Syntax.Start.Line), slog.String("replace", strings.Join(r.Syntax.Token, " ")))
	}
	if len(replaces) > 0 {
		return 1
	}
	track, bad := s.ring()
	for _, f := range bad {
		log.Error("Refusing to update with an invalid ring line; "+cmp.Or(f.fix, f.rule.fix),
			slog.String("file", f.file), slog.Int("line", f.line), slog.String("problem", f.msg))
	}
	version, dups := s.hgmxPin()
	for _, f := range dups {
		log.Error("Refusing to update with more than one hgmx requirement; "+f.fix,
			slog.String("file", f.file), slog.Int("line", f.line), slog.String("problem", f.msg))
	}
	if len(bad) > 0 || len(dups) > 0 {
		return 1
	}
	old, oldTempl := cmp.Or(version, "(none)"), s.version(templPath)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	latest, err := latestHgmx(ctx)
	if err != nil {
		log.Error("Could not resolve "+targetName(track)+"; update aborted", slog.String("error", err.Error()))
		return 1
	}
	rev, behind, err := latest.target(track, version)
	if err != nil {
		log.Error("Could not resolve "+targetName(track)+"; update aborted", slog.String("error", err.Error()))
		return 1
	}
	if track == trackPublic && !behind {
		log.Info("hgmx " + old + " is already at or above the newest tag " + rev + "; go.mod unchanged")
		before := skillTree(s)
		if err := syncSkills(ctx, log, s, append(moduleEnv(), "GOFLAGS="+readonly)); err != nil {
			log.Error("Skill sync failed; resolve the files above, then run go tool hgmx skills", slog.String("error", err.Error()))
			return 1
		}
		if !maps.Equal(before, skillTree(s)) {
			log.Info("Next: go tool hgmx check")
		}
		return 0
	}
	if track != trackPublic {
		target, err := hgmxVersion(ctx, rev)
		if err != nil {
			log.Error("Could not resolve "+targetName(track)+" commit's module version; update aborted", slog.String("commit", rev), slog.String("error", err.Error()))
			return 1
		}
		if semver.Compare(target, version) < 0 {
			if track == trackShop {
				log.Error("Refusing to downgrade hgmx", slog.String("current", old), slog.String("target", target), slog.String("branch", shopBranch), slog.String("commit", rev))
			} else {
				log.Error("Refusing to downgrade hgmx", slog.String("current", old), slog.String("target", target), slog.String("master", rev))
			}
			return 1
		}
	}
	originals := []struct {
		name   string
		data   []byte
		exists bool
	}{{name: "go.mod", data: s.raw, exists: true}, {name: "go.sum"}}
	sum := &originals[1]
	sum.data, err = os.ReadFile(s.path(sum.name))
	sum.exists = err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Error("Failed to snapshot module file", slog.String("file", sum.name), slog.String("error", err.Error()))
		return 1
	}
	restore := func() {
		restored := true
		for _, f := range originals {
			var err error
			if f.exists {
				err = writeAtomic(s.path(f.name), f.data)
			} else {
				err = os.Remove(s.path(f.name))
				if errors.Is(err, os.ErrNotExist) {
					err = nil
				}
			}
			if err != nil {
				restored = false
				log.Error("Failed to restore module file; restore it before retrying update", slog.String("file", f.name), slog.String("error", err.Error()))
			}
		}
		if restored {
			log.Info("Restored go.mod and go.sum to their pre-update state")
		}
	}
	for _, args := range [][]string{
		{"get", "-tool", hgmxTool + "@" + rev},
		{"mod", "tidy"},
	} {
		log.Info("Running go " + strings.Join(args, " "))
		cmd := exec.CommandContext(ctx, "go", args...)
		cmd.Dir, cmd.Env = s.dir, moduleEnv()
		var output bytes.Buffer
		cmd.Stdin = os.Stdin
		cmd.Stdout = io.MultiWriter(os.Stderr, &output)
		cmd.Stderr = cmd.Stdout
		if err := cmd.Run(); err != nil {
			restore()
			log.Error("Update failed", slog.String("command", "go "+strings.Join(args, " ")), slog.String("error", err.Error()), slog.String("output", strings.TrimSpace(output.String())))
			return 1
		}
	}
	updated, err := loadSite(s.dir)
	if err != nil {
		restore()
		log.Error("Failed to read updated go.mod", slog.String("error", err.Error()))
		return 1
	}
	now, _ := updated.hgmxPin()
	if track == trackShop && !latest.onShop(now) {
		restore()
		log.Error("Update resolved hgmx to a version branch "+shopBranch+" rejects; go.mod must pin its tip pseudo-version",
			slog.String("version", cmp.Or(now, "(none)")), slog.String("branch", shopBranch), slog.String("commit", rev))
		return 1
	}
	s = updated
	log.Info("hgmx " + old + " → " + now)
	if err := syncSkills(ctx, log, s, moduleEnv()); err != nil {
		log.Error("Skill sync failed after the update; resolve the files above, then run go tool hgmx skills", slog.String("error", err.Error()))
		return 1
	}
	next := "go tool hgmx check"
	if oldTempl != s.version(templPath) {
		next = "go tool hgmx gen, then " + next
	}
	log.Info("Next: " + next)
	return 0
}

func syncSkills(ctx context.Context, log *slog.Logger, s site, env []string) error {
	log.Info("Running go tool hgmx skills")
	cmd := exec.CommandContext(ctx, "go", "tool", "hgmx", "--log-level", logLevel, "skills")
	cmd.Dir, cmd.Env = s.dir, env
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func skillTree(s site) map[string]string {
	tree := map[string]string{}
	for _, dir := range []string{skillsDir, claudeSkills} {
		filepath.WalkDir(s.path(dir), func(name string, d fs.DirEntry, err error) error {
			var data []byte
			switch {
			case err != nil:
			case d.Type()&fs.ModeSymlink != 0:
				var target string
				target, err = os.Readlink(name)
				data = []byte(target)
			case d.Type().IsRegular():
				data, err = os.ReadFile(name)
			}
			if err != nil {
				data = []byte(err.Error())
			}
			tree[name] = string(data)
			return nil
		})
	}
	return tree
}
