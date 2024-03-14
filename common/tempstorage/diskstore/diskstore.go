package diskstore

import (
	_a "io/ioutil"
	_ae "os"
	_g "strings"

	_af "bitbucket.org/shenghui0779/gooffice/common/tempstorage"
)

// Open opens file from disk according to a path
func (_gb diskStorage) Open(path string) (_af.File, error) {
	return _ae.OpenFile(path, _ae.O_RDWR, 0o644)
}

// RemoveAll removes all files in the directory
func (_aea diskStorage) RemoveAll(dir string) error {
	if _g.HasPrefix(dir, _ae.TempDir()) {
		return _ae.RemoveAll(dir)
	}
	return nil
}

// TempFile creates a new temp file by calling ioutil TempFile
func (_fd diskStorage) TempFile(dir, pattern string) (_af.File, error) {
	return _a.TempFile(dir, pattern)
}

// SetAsStorage sets temp storage as a disk storage
func SetAsStorage() { _f := diskStorage{}; _af.SetAsStorage(&_f) }

// Add is not applicable in the diskstore implementation
func (_e diskStorage) Add(path string) error { return nil }

// TempFile creates a new temp directory by calling ioutil TempDir
func (_gd diskStorage) TempDir(pattern string) (string, error) { return _a.TempDir("", pattern) }

type diskStorage struct{}
