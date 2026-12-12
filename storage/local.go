package storage

import (
	"context"
	"errors"
	"io"
	"math"
	"os"
	"regexp"
)

var objectKey = regexp.MustCompile("^[a-f0-9]{32}$")

// Local keeps objects under a private directory outside the web root.
// The application must control Root and its parents.
type Local struct {
	Root string
}

func (l Local) open(ctx context.Context, key string, create bool) (*os.Root, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if l.Root == "" || !objectKey.MatchString(key) {
		return nil, errors.New("storage: invalid local root or object key")
	}
	if create {
		if err := os.MkdirAll(l.Root, 0700); err != nil {
			return nil, err
		}
	}
	return os.OpenRoot(l.Root)
}

func (l Local) Put(ctx context.Context, key string, body []byte) error {
	root, err := l.open(ctx, key, true)
	if err != nil {
		return err
	}
	defer root.Close()
	f, err := root.OpenFile(key, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(body)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, root.Remove(key))
	}
	return nil
}

func (l Local) Get(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	root, err := l.open(ctx, key, false)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	stat, err := root.Lstat(key)
	if err != nil {
		return nil, err
	}
	if !stat.Mode().IsRegular() {
		return nil, errors.New("storage: expected a regular file")
	}
	f, err := root.Open(key)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readBounded(f, maxBytes)
}

func (l Local) Delete(ctx context.Context, key string) error {
	root, err := l.open(ctx, key, false)
	if err != nil {
		return err
	}
	defer root.Close()
	return root.Remove(key)
}

var errSize = errors.New("storage: invalid object size")

func readBounded(r io.Reader, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 || maxBytes == math.MaxInt64 {
		return nil, errSize
	}
	b, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > maxBytes {
		return nil, errSize
	}
	return b, nil
}
