package tempstorage

import _cf "io"

// RemoveAll removes all files according to the dir argument prefix.
func RemoveAll(dir string) error { return _d.RemoveAll(dir) }

// Add reads a file from a disk and adds it to the storage.
func Add(path string) error { return _d.Add(path) }

type storage interface {
	Open(_cb string) (File, error)
	TempFile(_a, _f string) (File, error)
	TempDir(_e string) (string, error)
	RemoveAll(_b string) error
	Add(_bf string) error
}

// Open returns tempstorage File object by name.
func Open(path string) (File, error) { return _d.Open(path) }

var _d storage

// TempDir creates a name for a new temp directory using a pattern argument.
func TempDir(pattern string) (string, error) { return _d.TempDir(pattern) }

// TempFile creates new empty file in the storage and returns it.
func TempFile(dir, pattern string) (File, error) { return _d.TempFile(dir, pattern) }

// File is a representation of a storage file
// with Read, Write, Close and Name methods identical to os.File.
type File interface {
	_cf.Reader
	_cf.ReaderAt
	_cf.Writer
	_cf.Closer
	Name() string
}

// SetAsStorage changes temporary storage to newStorage.
func SetAsStorage(newStorage storage) { _d = newStorage }
