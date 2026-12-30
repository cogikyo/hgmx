//go:build unix

package server

import (
	"fmt"
	"math"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// Listen returns the TCP listener systemd passed under name.
// If no socket matches, Listen binds addr over TCP.
// Each inherited socket can be claimed only once.
//
// Set FileDescriptorName= to name in each .socket unit ("http" for [Run]).
// With Accept=no, systemd defaults to the unit name, such as "site.socket".
// That won't match "http", so [Run] tries to bind the port itself.
// A single socket passed without a name matches "http" or "".
//
// Call Listen before starting child processes.
// The first call ignores systemd's variables unless LISTEN_PID matches.
// On a match it clears LISTEN_* and marks inherited sockets close-on-exec.
// Invalid socket counts or name lists make every call fail.
func Listen(name, addr string) (net.Listener, error) {
	fd, err := claim(name)
	if err != nil {
		return nil, err
	}
	if fd == 0 {
		return net.Listen("tcp", addr)
	}

	f := os.NewFile(uintptr(fd), name)
	ln, err := net.FileListener(f)
	f.Close()
	if err != nil {
		return nil, fmt.Errorf("server: listen on inherited fd %d for %q: %w", fd, name, err)
	}
	if _, ok := ln.(*net.TCPListener); !ok {
		ln.Close()
		return nil, fmt.Errorf("server: inherited fd %d for %q is not a TCP listener", fd, name)
	}
	return ln, nil
}

var inherited = sync.OnceValues(readSockets)
var claimMu sync.Mutex

func claim(name string) (int, error) {
	fds, err := inherited()
	if err != nil {
		return 0, err
	}
	claimMu.Lock()
	defer claimMu.Unlock()
	if _, unnamed := fds[""]; unnamed && name == "http" {
		name = ""
	}
	fd, ok := fds[name]
	if !ok {
		return 0, nil
	}
	if fd == 0 {
		return 0, fmt.Errorf("server: inherited socket %q already claimed", name)
	}
	fds[name] = 0
	return fd, nil
}

func readSockets() (map[string]int, error) {
	if os.Getenv("LISTEN_PID") != strconv.Itoa(os.Getpid()) {
		return nil, nil
	}
	count, set := os.LookupEnv("LISTEN_FDS")
	names := os.Getenv("LISTEN_FDNAMES")
	os.Unsetenv("LISTEN_PID")
	os.Unsetenv("LISTEN_PIDFDID")
	os.Unsetenv("LISTEN_FDS")
	os.Unsetenv("LISTEN_FDNAMES")
	if !set {
		return nil, nil
	}

	const first = 3
	n, err := strconv.Atoi(count)
	if err != nil || n < 0 || n > math.MaxInt32-first {
		return nil, fmt.Errorf("server: invalid LISTEN_FDS %q", count)
	}
	if n == 0 {
		return nil, nil
	}
	for i := range n {
		fd := first + i
		syscall.CloseOnExec(fd)
		var stat syscall.Stat_t
		if err := syscall.Fstat(fd, &stat); err != nil {
			return nil, fmt.Errorf("server: LISTEN_FDS=%d: fd %d: %w", n, fd, err)
		}
	}
	if names == "" {
		if n != 1 {
			return nil, fmt.Errorf("server: LISTEN_FDNAMES required for %d sockets", n)
		}
		return map[string]int{"": first}, nil
	}
	list := strings.Split(names, ":")
	if len(list) != n {
		return nil, fmt.Errorf("server: got %d names in LISTEN_FDNAMES for %d sockets", len(list), n)
	}
	fds := make(map[string]int, n)
	for i, name := range list {
		if name == "" || fds[name] != 0 {
			return nil, fmt.Errorf("server: empty or duplicate name %q in LISTEN_FDNAMES", name)
		}
		fds[name] = first + i
	}
	return fds, nil
}
