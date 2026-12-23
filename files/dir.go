package files

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

type folder string

func (d folder) put(_ context.Context, f File, body io.Reader) error {
	if err := os.MkdirAll(string(d), 0o700); err != nil {
		return err
	}
	dst, err := os.OpenFile(filepath.Join(string(d), f.key()), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, body)
	return errors.Join(err, dst.Close())
}

func (d folder) open(_ context.Context, key string, offset int64) (io.ReadCloser, error) {
	src, err := os.Open(filepath.Join(string(d), key))
	if err != nil {
		return nil, err
	}
	if _, err := src.Seek(offset, io.SeekStart); err != nil {
		src.Close()
		return nil, err
	}
	return src, nil
}

func (d folder) has(key string) bool {
	_, err := os.Stat(filepath.Join(string(d), key))
	return err == nil
}

func (d folder) remove(_ context.Context, key string) error {
	if err := os.Remove(filepath.Join(string(d), key)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
