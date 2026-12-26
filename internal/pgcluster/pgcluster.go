package pgcluster

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Fits(dir string) error {
	if socket := filepath.Join(dir, ".s.PGSQL.5432"); len(socket) > 107 {
		return fmt.Errorf("socket path %s is %d bytes, over the 107-byte limit; set TMPDIR to a shorter directory", socket, len(socket))
	}
	return nil
}

func Initdb(data string) *exec.Cmd {
	return exec.Command("initdb", "-D", data, "-U", "postgres", "-A", "trust", "-E", "UTF8", "--no-locale", "-N")
}

func Configure(data, dir string) error {
	conf, err := os.OpenFile(filepath.Join(data, "postgresql.conf"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(conf, "listen_addresses = ''\nunix_socket_directories = '%s'\nfsync = off\ncheckpoint_timeout = 1d\n", strings.ReplaceAll(dir, "'", "''"))
	return errors.Join(err, conf.Close())
}
