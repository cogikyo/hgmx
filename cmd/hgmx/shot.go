package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/cogikyo/hgmx/internal/pgcluster"
)

const shotOwner = "owner@example.com"

type screen struct {
	name          string
	width, height int
	scale         int
	phone         bool
}

var screens = []screen{
	{"phone", 390, 844, 2, true},
	{"desktop", 1440, 900, 1, false},
}

func shotCmd(path, out string, timeout time.Duration, flags []string) (code int) {
	log := newLogger(logLevel, os.Stderr)
	if out != "" {
		if err := clearShots(out); err != nil {
			log.Error("Failed to clear old screenshots", slog.String("error", err.Error()))
			return 1
		}
	}
	s, err := loadSite(".")
	if err != nil {
		log.Error("Failed to read go.mod", slog.String("error", err.Error()))
		return 1
	}
	signals, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	pngs, ended, err := shoot(signals, s, path, timeout, flags)
	if err == nil && signals.Err() != nil {
		err = errInterrupted
	}
	if err != nil {
		log.Error("No screenshots taken", slog.String("error", err.Error()))
		return 1
	}
	files, err := saveShots(out, pngs)
	if err != nil {
		log.Error("Failed to save screenshots", slog.String("error", err.Error()))
		return 1
	}
	if ended != "" {
		log.Warn("The page went elsewhere; the screenshots show where it ended", slog.String("url", ended))
	}
	for _, f := range files {
		fmt.Println(f)
	}
	return 0
}

func clearShots(dir string) error {
	for _, s := range screens {
		if err := os.Remove(filepath.Join(dir, s.name+".png")); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

func saveShots(dir string, pngs [][]byte) (files []string, err error) {
	if dir == "" {
		if dir, err = os.MkdirTemp("", "shot-*"); err != nil {
			return nil, err
		}
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	for i, s := range screens {
		name := filepath.Join(dir, s.name+".png")
		if err := os.WriteFile(name, pngs[i], 0o644); err != nil {
			return nil, errors.Join(err, clearShots(dir))
		}
		files = append(files, name)
	}
	return files, nil
}

var errInterrupted = errors.New("interrupted")

type shot struct {
	site
	tmp     string
	env     []string
	addr    string
	origin  string
	bin     string
	fail    context.CancelCauseFunc
	waiting string
	stops   []func()
	orphans *os.File
}

func shoot(signals context.Context, s site, path string, timeout time.Duration, flags []string) (pngs [][]byte, ended string, err error) {
	if runtime.GOOS == "windows" {
		return nil, "", errors.New("hgmx shot runs only on Linux and macOS")
	}
	chromium, err := findChromium()
	if err != nil {
		return nil, "", err
	}
	for _, bin := range []string{"initdb", "postgres", "pg_isready", "createuser"} {
		if _, err := exec.LookPath(bin); err != nil {
			return nil, "", err
		}
	}
	ctx, cancel := context.WithTimeout(signals, timeout)
	defer cancel()
	ctx, fail := context.WithCancelCause(ctx)
	r := &shot{site: s, fail: fail}
	defer func() {
		for _, stop := range slices.Backward(r.stops) {
			stop()
		}
		err = errors.Join(err, os.RemoveAll(r.tmp))
	}()

	pngs, ended, err = r.run(ctx, chromium, path, flags)
	if err == nil {
		return pngs, ended, nil
	}
	// A crashed site shows up as a page error first; wait briefly for its own exit reason.
	select {
	case <-ctx.Done():
	case <-time.After(100 * time.Millisecond):
	}
	switch cause := context.Cause(ctx); {
	case signals.Err() != nil:
		err = errInterrupted
	case errors.Is(cause, context.DeadlineExceeded):
		err = fmt.Errorf("timed out after %s waiting for %s", timeout, r.waiting)
	case cause != nil:
		err = cause
	}
	return nil, "", err
}

func (r *shot) run(ctx context.Context, chromium, path string, flags []string) (pngs [][]byte, ended string, err error) {
	r.waiting = "the check for stale generated files"
	stale, _, err := staleOutputs(ctx, r.site, nil)
	if err != nil {
		return nil, "", err
	}
	if len(stale) > 0 {
		return nil, "", fmt.Errorf("generated files are stale; run go tool hgmx gen\n%s", strings.Join(stale, "\n"))
	}
	if r.tmp, err = os.MkdirTemp("", "hgmx-shot-*"); err != nil {
		return nil, "", err
	}
	r.bin = filepath.Join(r.tmp, "server")
	r.env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + r.tmp,
		"TMPDIR=" + r.tmp,
		"PGHOST=" + r.tmp,
		"PGUSER=postgres",
		"PGDATABASE=postgres",
		"CREDENTIALS_DIRECTORY=" + filepath.Join(r.tmp, "credentials"),
	}
	if err := r.watch(); err != nil {
		return nil, "", err
	}
	r.waiting = "the site to build"
	if err := r.build(ctx); err != nil {
		return nil, "", err
	}
	r.waiting = "the site's credentials manifest"
	if err := r.credentials(ctx); err != nil {
		return nil, "", err
	}
	r.waiting = "Postgres to start"
	if err := r.postgres(ctx); err != nil {
		return nil, "", err
	}
	if err := r.migrate(ctx); err != nil {
		return nil, "", err
	}
	if err := r.serve(ctx, flags); err != nil {
		return nil, "", err
	}
	r.waiting = "Chromium to start"
	b, err := r.browser(chromium)
	if err != nil {
		return nil, "", err
	}
	r.waiting = "sign-in"
	if err := r.signIn(ctx, b); err != nil {
		return nil, "", fmt.Errorf("sign-in failed: %w", err)
	}
	for _, s := range screens {
		png, end, err := r.capture(ctx, b, s, path)
		if err != nil {
			return nil, "", err
		}
		pngs, ended = append(pngs, png), cmp.Or(ended, end)
	}
	return pngs, ended, nil
}

func (r *shot) command(ctx context.Context, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir, cmd.Env = r.dir, r.env
	ownGroup(cmd)
	cmd.Cancel = func() error {
		killGroup(cmd.Process, syscall.SIGKILL)
		return nil
	}
	cmd.WaitDelay = time.Second
	return cmd
}

func (r *shot) output(ctx context.Context, args ...string) (string, error) {
	out, err := r.command(ctx, r.bin, args...).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", fmt.Errorf("the site's %s command failed: %w\n%s", args[0], err, tail(string(exit.Stderr), 10))
	}
	return string(out), err
}

// watch starts a shell that finishes the cleanup if hgmx is killed outright.
// Only then does its input close while it still runs.
func (r *shot) watch() error {
	in, out, err := os.Pipe()
	if err != nil {
		return err
	}
	defer in.Close()
	cmd := r.command(context.Background(), "sh", "-c", `
		while read -r sig pid; do kills="$kills kill -$sig -$pid;"; done
		eval "$kills"
		sleep 1
		rm -rf -- "$0"`, r.tmp)
	cmd.Stdin = in
	if err := r.start("cleanup shell", syscall.SIGKILL, cmd); err != nil {
		return err
	}
	r.orphans = out
	return nil
}

func (r *shot) start(name string, sig syscall.Signal, cmd *exec.Cmd) error {
	log, err := os.Create(r.log(name))
	if err != nil {
		return err
	}
	defer log.Close()
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		return err
	}
	if r.orphans != nil {
		fmt.Fprintln(r.orphans, int(sig), cmd.Process.Pid)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		err := cmd.Wait()
		// Stops helpers a crashed child left behind; a freed ID isn't reused until the system runs through them all.
		killGroup(cmd.Process, syscall.SIGKILL)
		r.fail(fmt.Errorf("%s stopped early: %v\n%s", name, err, r.tail(name)))
	}()
	r.stops = append(r.stops, func() {
		select {
		case <-done:
			return
		default:
		}
		killGroup(cmd.Process, sig)
		select {
		case <-done:
		case <-time.After(1500 * time.Millisecond):
			killGroup(cmd.Process, syscall.SIGKILL)
			<-done
		}
	})
	return nil
}

func (r *shot) log(name string) string { return filepath.Join(r.tmp, name+".log") }

func (r *shot) tail(name string) string {
	log, _ := os.ReadFile(r.log(name))
	return tail(string(log), 10)
}

func poll(ctx context.Context, ready func() bool) error {
	for !ready() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
	return nil
}

func (r *shot) build(ctx context.Context) error {
	cmd := r.command(ctx, "go", "build", readonly, "-o", r.bin, serverPkg)
	cmd.Env = append(os.Environ(), "GOTMPDIR="+r.tmp)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build site: %w\n%s", err, tail(string(out), 10))
	}
	return nil
}

func (r *shot) credentials(ctx context.Context) error {
	data, err := r.manifest(ctx, r.bin)
	if err != nil {
		return err
	}
	var m struct {
		Flags       map[string]string
		Credentials []struct {
			Name   string
			Source struct {
				Kind  string
				Bytes int
			}
		}
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	for _, name := range []string{"-addr", "-origin", "-owners"} {
		if m.Flags[name] == "" {
			return fmt.Errorf("the site has no %s flag; hgmx shot signs in only to sites that take -addr, -origin and -owners", name)
		}
	}
	dir := filepath.Join(r.tmp, "credentials")
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	for _, c := range m.Credentials {
		if c.Source.Kind != "generate" {
			continue
		}
		key := make([]byte, c.Source.Bytes)
		rand.Read(key)
		if err := os.WriteFile(filepath.Join(dir, c.Name), []byte(base64.RawURLEncoding.EncodeToString(key)), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func (r *shot) postgres(ctx context.Context) error {
	if err := pgcluster.Fits(r.tmp); err != nil {
		return err
	}
	data := filepath.Join(r.tmp, "data")
	// Killing initdb leaks shared memory, so an interrupt waits out its half second.
	initdb := pgcluster.Initdb(data)
	initdb.Env = r.env
	ownGroup(initdb)
	if out, err := initdb.CombinedOutput(); err != nil {
		return fmt.Errorf("initdb: %w\n%s", err, tail(string(out), 10))
	}
	if err := cmp.Or(ctx.Err(), pgcluster.Configure(data, r.tmp)); err != nil {
		return err
	}
	// SIGQUIT stops Postgres at once and frees its shared memory, which SIGKILL would leak.
	if err := r.start("postgres", syscall.SIGQUIT, r.command(context.Background(), "postgres", "-D", data)); err != nil {
		return err
	}
	return poll(ctx, func() bool { return r.command(ctx, "pg_isready", "-q").Run() == nil })
}

// The site's log can echo migration SQL that names other roles; only the real error follows "ERROR: ".
var missingRole = regexp.MustCompile(`ERROR: role \\?"?([a-z_][a-z0-9_]*)\\?"? does not exist`)

func (r *shot) migrate(ctx context.Context) error {
	for created := map[string]bool{}; ; {
		r.waiting = "the site's migrate up"
		_, err := r.output(ctx, "migrate", "up")
		if err == nil {
			return nil
		}
		m := missingRole.FindStringSubmatch(err.Error())
		if m == nil || created[m[1]] {
			return err
		}
		role := m[1]
		r.waiting = "Postgres to create the role " + role
		if out, failed := r.command(ctx, "createuser", role).CombinedOutput(); failed != nil {
			return fmt.Errorf("%w\ncreateuser %s: %w\n%s", err, role, failed, tail(string(out), 10))
		}
		created[role] = true
	}
}

func (r *shot) serve(ctx context.Context, flags []string) error {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	r.addr = l.Addr().String()
	l.Close()
	_, port, err := net.SplitHostPort(r.addr)
	if err != nil {
		return err
	}
	r.origin = "http://localhost:" + port
	r.waiting = "the site to listen on " + r.addr
	args := slices.Concat(flags, []string{"-addr", r.addr, "-origin", r.origin, "-owners", shotOwner})
	if err := r.start("site", syscall.SIGKILL, r.command(context.Background(), r.bin, args...)); err != nil {
		return err
	}
	return poll(ctx, func() bool {
		c, err := net.Dial("tcp", r.addr)
		if err == nil {
			c.Close()
		}
		return err == nil
	})
}

func (r *shot) browser(bin string) (*browser, error) {
	cmdRead, in, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer cmdRead.Close()
	out, cmdWrite, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer cmdWrite.Close()
	cmd := r.command(context.Background(), bin, chromiumArgs(filepath.Join(r.tmp, "profile"))...)
	cmd.ExtraFiles = []*os.File{cmdRead, cmdWrite}
	if err := r.start("chromium", syscall.SIGKILL, cmd); err != nil {
		return nil, err
	}
	return newBrowser(in, out), nil
}

func (r *shot) signIn(ctx context.Context, b *browser) error {
	out, err := r.output(ctx, "auth", "-origin", r.origin, "-owners", shotOwner, "link", shotOwner)
	if err != nil {
		return err
	}
	link, _, _ := strings.Cut(out, "\n")
	if !strings.HasPrefix(link, r.origin+"/auth/link#") {
		return errors.New("the site's auth link command printed no link")
	}
	p, err := b.open(ctx, screens[0])
	if err != nil {
		return err
	}
	if err := p.load(ctx, link); err != nil {
		return err
	}
	p.reached = nil
	if _, err := p.eval(ctx, `{
		const token = document.querySelector("[data-auth-link-token]");
		token.value = location.hash.slice(1);
		token.form.submit();
	}`); err != nil {
		return err
	}
	if err := p.until(ctx, p.loaded); err != nil {
		return err
	}
	if err := p.load(ctx, r.origin+"/auth/account"); err != nil {
		return err
	}
	end, err := p.url(ctx)
	if err != nil {
		return err
	}
	if p.status != http.StatusOK || end.Path != "/auth/account" {
		return fmt.Errorf("the account page answered %d at %s", p.status, end.Path)
	}
	return p.close(ctx)
}

func (r *shot) capture(ctx context.Context, b *browser, s screen, path string) (png []byte, ended string, err error) {
	p, err := b.open(ctx, s)
	if err != nil {
		return nil, "", err
	}
	want, err := url.Parse(r.origin + path)
	if err != nil {
		return nil, "", err
	}
	fault := func() error {
		switch {
		case p.status >= http.StatusInternalServerError:
			return fmt.Errorf("%s answered %d\n%s", path, p.status, r.tail("site"))
		case p.status >= http.StatusBadRequest:
			return fmt.Errorf("%s answered %d", path, p.status)
		case p.thrown != "":
			return fmt.Errorf("%s threw an uncaught error at %s size: %s", path, s.name, strings.ReplaceAll(p.thrown, r.origin, ""))
		}
		return nil
	}

	r.waiting = fmt.Sprintf("%s to answer at %s size", path, s.name)
	if err := p.navigate(ctx, r.origin+path); err != nil {
		return nil, "", fmt.Errorf("%s did not load: %w", path, err)
	}
	r.waiting = fmt.Sprintf("%s to load and stop making requests at %s size", path, s.name)
	if err := errors.Join(p.settle(ctx, func() bool { return fault() != nil }), fault()); err != nil {
		for _, u := range p.requests {
			r.waiting += "; " + strings.TrimPrefix(u, r.origin) + " is still running"
			break
		}
		return nil, "", err
	}
	r.waiting = fmt.Sprintf("the fonts of %s at %s size", path, s.name)
	if _, err := p.eval(ctx, "document.fonts.ready.then(() => {})"); err != nil {
		return nil, "", err
	}
	r.waiting = fmt.Sprintf("the screenshot of %s at %s size", path, s.name)
	if png, err = p.screenshot(ctx); err != nil {
		return nil, "", err
	}
	end, err := p.url(ctx)
	if err != nil {
		return nil, "", err
	}
	if err := fault(); err != nil {
		return nil, "", err
	}
	if end.Host == want.Host && end.Path == "/auth/signin" {
		return nil, "", fmt.Errorf("%s ended on the sign-in page", path)
	}
	want.Fragment, end.Fragment = "", ""
	if end.String() != want.String() {
		ended = strings.TrimPrefix(end.String(), r.origin)
	}
	return png, ended, p.close(ctx)
}
