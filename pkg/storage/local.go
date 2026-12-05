package storage

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ErrPathTraversal is returned when a path attempts to escape the storage root.
var ErrPathTraversal = errors.New("path traversal detected")

// LocalStorage is a storage implementation that stores objects on the local
// filesystem.
type LocalStorage struct {
	root string
}

var _ Storage = (*LocalStorage)(nil)

// NewLocalStorage creates a new LocalStorage.
func NewLocalStorage(root string) *LocalStorage {
	return &LocalStorage{root: root}
}

// Delete implements Storage.
func (l *LocalStorage) Delete(name string) error {
	name, err := l.normalizeName(name)
	if err != nil {
		return err
	}
	if !filepath.IsLocal(name) {
		return ErrPathTraversal
	}

	root, err := l.openRoot()
	if err != nil {
		return err
	}
	defer root.Close() //nolint: errcheck

	return root.Remove(name)
}

// Open implements Storage.
func (l *LocalStorage) Open(name string) (Object, error) {
	name, err := l.normalizeName(name)
	if err != nil {
		return nil, err
	}
	if !filepath.IsLocal(name) {
		return nil, ErrPathTraversal
	}

	root, err := l.openRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close() //nolint: errcheck

	return root.Open(name)
}

// Stat implements Storage.
func (l *LocalStorage) Stat(name string) (fs.FileInfo, error) {
	name, err := l.normalizeName(name)
	if err != nil {
		return nil, err
	}
	if !filepath.IsLocal(name) {
		return nil, ErrPathTraversal
	}

	root, err := l.openRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close() //nolint: errcheck

	return root.Stat(name)
}

// Put implements Storage.
func (l *LocalStorage) Put(name string, r io.Reader) (int64, error) {
	name, err := l.normalizeName(name)
	if err != nil {
		return 0, err
	}
	if !filepath.IsLocal(name) {
		return 0, ErrPathTraversal
	}

	root, err := l.openRoot()
	if err != nil {
		return 0, err
	}
	defer root.Close() //nolint: errcheck

	if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return 0, err
	}

	f, err := root.Create(name)
	if err != nil {
		return 0, err
	}
	defer f.Close() //nolint: errcheck
	return io.Copy(f, r)
}

// Exists implements Storage.
func (l *LocalStorage) Exists(name string) (bool, error) {
	name, err := l.normalizeName(name)
	if err != nil {
		return false, err
	}
	if !filepath.IsLocal(name) {
		return false, ErrPathTraversal
	}

	root, err := l.openRoot()
	if err != nil {
		return false, err
	}
	defer root.Close() //nolint: errcheck

	_, err = root.Stat(name)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}

// Rename implements Storage.
func (l *LocalStorage) Rename(oldName, newName string) error {
	oldName, err := l.normalizeName(oldName)
	if err != nil {
		return err
	}
	if !filepath.IsLocal(oldName) {
		return ErrPathTraversal
	}

	newName, err = l.normalizeName(newName)
	if err != nil {
		return err
	}
	if !filepath.IsLocal(newName) {
		return ErrPathTraversal
	}

	root, err := l.openRoot()
	if err != nil {
		return err
	}
	defer root.Close() //nolint: errcheck

	if err := root.MkdirAll(filepath.Dir(newName), 0o755); err != nil {
		return err
	}

	return root.Rename(oldName, newName)
}

// openRoot opens the storage root.  os.Root confines every operation to this
// directory, including symlink targets, which a string prefix check cannot do.
func (l *LocalStorage) openRoot() (*os.Root, error) {
	if err := os.MkdirAll(l.root, 0o755); err != nil {
		return nil, err
	}
	return os.OpenRoot(l.root)
}

// normalizeName converts a caller-supplied name to a clean path relative to
// the storage root.  Callers must still guard the result with
// filepath.IsLocal in the same function as the filesystem operation.
func (l *LocalStorage) normalizeName(name string) (string, error) {
	name = strings.ReplaceAll(name, "/", string(os.PathSeparator))
	if filepath.IsAbs(name) {
		return "", ErrPathTraversal
	}

	// On Windows a rooted but volume-less name such as "/etc/passwd" is not
	// absolute; historically it was confined under the root.  Strip the
	// leading separators so os.Root sees the same relative name.
	if os.PathSeparator == '\\' {
		name = strings.TrimLeft(name, `\/`)
	}

	return filepath.Clean(name), nil
}
