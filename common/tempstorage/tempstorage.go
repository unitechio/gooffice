package tempstorage

import _a "io"

// RemoveAll removes all files according to the dir argument prefix.
func RemoveAll(dir string) error { return _b.RemoveAll(dir) }

// File is a representation of a storage file
// with Read, Write, Close and Name methods identical to os.File.
type File interface {
	_a.Reader
	_a.ReaderAt
	_a.Writer
	_a.Closer
	Name() string
}

var _b storage

// TempFile creates new empty file in the storage and returns it.
func TempFile(dir, pattern string) (File, error) { return _b.TempFile(dir, pattern) }

// Add reads a file from a disk and adds it to the storage.
func Add(path string) error { return _b.Add(path) }

type storage interface {
	Open(_aa string) (File, error)
	TempFile(_c, _ac string) (File, error)
	TempDir(_cd string) (string, error)
	RemoveAll(_ab string) error
	Add(_ca string) error
}

// Open returns tempstorage File object by name.
func Open(path string) (File, error) { return _b.Open(path) }

// TempDir creates a name for a new temp directory using a pattern argument.
func TempDir(pattern string) (string, error) { return _b.TempDir(pattern) }

// SetAsStorage changes temporary storage to newStorage.
func SetAsStorage(newStorage storage) { _b = newStorage }
