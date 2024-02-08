package diskstore

import (
	_f "io/ioutil"
	_e "os"
	_d "strings"

	_df "bitbucket.org/shenghui0779/gooffice/common/tempstorage"
)

// Open opens file from disk according to a path
func (_eg diskStorage) Open(path string) (_df.File, error) { return _e.OpenFile(path, _e.O_RDWR, 0644) }

// Add is not applicable in the diskstore implementation
func (_a diskStorage) Add(path string) error { return nil }

// SetAsStorage sets temp storage as a disk storage
func SetAsStorage() { _dd := diskStorage{}; _df.SetAsStorage(&_dd) }

// TempFile creates a new temp file by calling ioutil TempFile
func (_dg diskStorage) TempFile(dir, pattern string) (_df.File, error) {
	return _f.TempFile(dir, pattern)
}

// RemoveAll removes all files in the directory
func (_egd diskStorage) RemoveAll(dir string) error {
	if _d.HasPrefix(dir, _e.TempDir()) {
		return _e.RemoveAll(dir)
	}
	return nil
}

type diskStorage struct{}

// TempFile creates a new temp directory by calling ioutil TempDir
func (_da diskStorage) TempDir(pattern string) (string, error) { return _f.TempDir("", pattern) }
