package diskstore

import (
	_b "io/ioutil"
	_gb "os"
	_a "strings"

	_c "bitbucket.org/shenghui0779/gooffice/common/tempstorage"
)

// TempFile creates a new temp file by calling ioutil TempFile
func (_cc diskStorage) TempFile(dir, pattern string) (_c.File, error) {
	return _b.TempFile(dir, pattern)
}

// TempFile creates a new temp directory by calling ioutil TempDir
func (_e diskStorage) TempDir(pattern string) (string, error) { return _b.TempDir("", pattern) }

// Add is not applicable in the diskstore implementation
func (_ed diskStorage) Add(path string) error { return nil }

type diskStorage struct{}

// Open opens file from disk according to a path
func (_d diskStorage) Open(path string) (_c.File, error) { return _gb.OpenFile(path, _gb.O_RDWR, 0644) }

// RemoveAll removes all files in the directory
func (_da diskStorage) RemoveAll(dir string) error {
	if _a.HasPrefix(dir, _gb.TempDir()) {
		return _gb.RemoveAll(dir)
	}
	return nil
}

// SetAsStorage sets temp storage as a disk storage
func SetAsStorage() { _f := diskStorage{}; _c.SetAsStorage(&_f) }
