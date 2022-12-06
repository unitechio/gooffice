package tempstorage

import _d "io"

// File is a representation of a storage file
// with Read, Write, Close and Name methods identical to os.File.
type File interface {
	_d.Reader
	_d.ReaderAt
	_d.Writer
	_d.Closer
	Name() string
}

// SetAsStorage changes temporary storage to newStorage.
func SetAsStorage(newStorage storage) { _da = newStorage }

// TempDir creates a name for a new temp directory using a pattern argument.
func TempDir(pattern string) (string, error) { return _da.TempDir(pattern) }

type storage interface {
	Open(_b string) (File, error)
	TempFile(_dg, _gd string) (File, error)
	TempDir(_a string) (string, error)
	RemoveAll(_f string) error
	Add(_aa string) error
}

// TempFile creates new empty file in the storage and returns it.
func TempFile(dir, pattern string) (File, error) { return _da.TempFile(dir, pattern) }

// RemoveAll removes all files according to the dir argument prefix.
func RemoveAll(dir string) error { return _da.RemoveAll(dir) }

// Add reads a file from a disk and adds it to the storage.
func Add(path string) error { return _da.Add(path) }

var _da storage

// Open returns tempstorage File object by name.
func Open(path string) (File, error) { return _da.Open(path) }
