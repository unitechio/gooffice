package diskstore

import (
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

// TempFile creates a new temp file by calling os CreateTemp
func (_dg diskStorage) TempFile(dir, pattern string) (_df.File, error) {
	return _e.CreateTemp(dir, pattern)
}

// RemoveAll removes all files in the directory
func (_egd diskStorage) RemoveAll(dir string) error {
	if _d.HasPrefix(dir, _e.TempDir()) {
		return _e.RemoveAll(dir)
	}
	return nil
}

type diskStorage struct{}

// TempDir creates a new temp directory by calling os MkdirTemp
func (_da diskStorage) TempDir(pattern string) (string, error) { return _e.MkdirTemp("", pattern) }
