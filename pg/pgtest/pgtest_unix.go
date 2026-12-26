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

func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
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
	cmd := exec.Command("sh", "-c", `"$0" 3>&1 >/dev/null 2>"$1" &`, exe, path)
	cmd.Env = append(cmd.Environ(), watcherEnv+"="+dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	var buf [len(ready)]byte
	_, err = io.ReadFull(pipe, buf[:])
	if err == nil && string(buf[:]) != ready {
		err = fmt.Errorf("unexpected response %q", buf)
	}
	if err := errors.Join(err, cmd.Wait()); err != nil {
		log, _ := os.ReadFile(path)
		return fmt.Errorf("watcher failed to start: %w\n%s", err, log)
	}
	return nil
}

func init() {
	if dir := os.Getenv(watcherEnv); dir != "" {
		watch(dir)
		os.Exit(0) // The watcher must exit before TestMain or any tests run.
	}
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
	pipe := os.NewFile(3, "ready")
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
