package diskstore

import (
	_g "io/ioutil"
	_gd "os"
	_ga "strings"

	_c "bitbucket.org/shenghui0779/gooffice/common/tempstorage"
)

type diskStorage struct{}

// RemoveAll removes all files in the directory
func (_d diskStorage) RemoveAll(dir string) error {
	if _ga.HasPrefix(dir, _gd.TempDir()) {
		return _gd.RemoveAll(dir)
	}
	return nil
}

// TempFile creates a new temp directory by calling ioutil TempDir
func (_cc diskStorage) TempDir(pattern string) (string, error) { return _g.TempDir("", pattern) }

// Add is not applicable in the diskstore implementation
func (_be diskStorage) Add(path string) error { return nil }

// Open opens file from disk according to a path
func (_ag diskStorage) Open(path string) (_c.File, error) {
	return _gd.OpenFile(path, _gd.O_RDWR, 0644)
}

// TempFile creates a new temp file by calling ioutil TempFile
func (_b diskStorage) TempFile(dir, pattern string) (_c.File, error) {
	return _g.TempFile(dir, pattern)
}

// SetAsStorage sets temp storage as a disk storage
func SetAsStorage() { _a := diskStorage{}; _c.SetAsStorage(&_a) }
