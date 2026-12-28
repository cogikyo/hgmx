//go:build unix

package pgtest

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func lockFile(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
}

func tryLockFile(f *os.File) (bool, error) {
	err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return false, nil
	}
	return err == nil, err
}

const launcher = "hgmx-pgtest-exec"
const readyFD = 3

func isolated(exe string, readyPipe *os.File, name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Args = append([]string{launcher, cmd.Path}, cmd.Args...)
	cmd.Path = exe
	cmd.ExtraFiles = []*os.File{readyPipe}
	return cmd
}

func execHelper(path string, args []string) error {
	dir, err := os.Open("/dev/fd")
	if err != nil {
		return err
	}
	names, err := dir.Readdirnames(-1)
	dir.Close()
	if err != nil {
		return err
	}
	for _, name := range names {
		if fd, err := strconv.Atoi(name); err == nil && fd > readyFD {
			syscall.CloseOnExec(fd)
		}
	}
	return &os.PathError{Op: "exec", Path: path, Err: syscall.Exec(path, args, os.Environ())}
}

func startPostgres(data, logfile string) ([]byte, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := isolated(exe, nil, "pg_ctl", "start", "-w", "-s", "-D", data, "-l", logfile)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd.CombinedOutput()
}

const watcherEnv = "_HGMX_PGTEST_WATCHER"
const ready = "ready"
const idle = 10 * time.Minute

func startWatcher(dir string) error {
	path := filepath.Join(dir, "watcher")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	ok, err := tryLockFile(f)
	f.Close()
	if err != nil || !ok {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	pipe, notify, err := os.Pipe()
	if err != nil {
		return err
	}
	defer pipe.Close()
	cmd := isolated(exe, notify, "sh", "-c", `"$0" 2>"$1" &`, exe, path)
	cmd.Env = append(cmd.Environ(), watcherEnv+"="+dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err = cmd.Start()
	notify.Close()
	if err != nil {
		return err
	}
	var buf [len(ready)]byte
	_, err = io.ReadFull(pipe, buf[:])
	if err == nil && string(buf[:]) != ready {
		err = fmt.Errorf("unexpected response %q", buf)
	}
	if err := errors.Join(err, cmd.Wait()); err != nil {
		log, _ := os.ReadFile(path)
		return fmt.Errorf("watcher failed to start: %w\n%s%s", err, stderr.String(), log)
	}
	return nil
}

func init() {
	code := 0
	if len(os.Args) >= 3 && os.Args[0] == launcher {
		fmt.Fprintln(os.Stderr, execHelper(os.Args[1], os.Args[2:]))
		code = 1
	} else if dir := os.Getenv(watcherEnv); dir != "" {
		watch(dir)
	} else {
		return
	}
	os.Exit(code) // The watcher must exit before TestMain or any tests run.
}

func watch(dir string) {
	if os.Chdir(dir) != nil {
		return
	}
	lock, err := os.OpenFile("lock", os.O_RDWR, 0)
	if err != nil {
		return
	}
	defer lock.Close()
	watcher, err := os.OpenFile("watcher", os.O_RDWR, 0)
	if err != nil {
		return
	}
	// Release the watcher first so a waiting start knows to launch its own.
	defer watcher.Close()
	ok, err := tryLockFile(watcher)
	if err != nil {
		return
	}
	pipe := os.NewFile(readyFD, "ready")
	pipe.WriteString(ready)
	pipe.Close()
	if !ok {
		return
	}

	var previous []string
	for lockFile(lock) == nil {
		names, err := leases(".")
		if err != nil {
			return
		}
		if previous != nil && slices.Equal(previous, names) {
			// A shutdown checkpoint could overwrite pg_control at the old path.
			if exec.Command("pg_ctl", "stop", "-D", "data", "-m", "immediate", "-w").Run() != nil {
				return
			}
			if os.Rename("data", "data.tmp") != nil {
				return
			}
			os.RemoveAll("data.tmp")
			os.Remove("log")
			for _, name := range names {
				os.Remove(name)
			}
			return
		}
		previous = names
		if syscall.Flock(int(lock.Fd()), syscall.LOCK_UN) != nil {
			return
		}
		for _, name := range names {
			lease, err := os.OpenFile(name, os.O_RDWR, 0)
			if err == nil {
				err = lockFile(lease)
				lease.Close()
			}
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return
			}
		}
		time.Sleep(idle)
	}
}
