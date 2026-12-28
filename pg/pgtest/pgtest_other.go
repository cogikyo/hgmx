//go:build !unix

package pgtest

import (
	"fmt"
	"os"
	"runtime"
)

func lockFile(*os.File) error {
	return fmt.Errorf("%w: file locking is not supported on %s", unavailable, runtime.GOOS)
}

func tryLockFile(*os.File) (bool, error) {
	return false, lockFile(nil)
}

func startPostgres(string, string) ([]byte, error) { return nil, lockFile(nil) }

func startWatcher(string) error { return lockFile(nil) }
