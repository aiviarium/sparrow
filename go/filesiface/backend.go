package filesiface

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// Backend is what a files facet keeps: the files and folders under the paths
// of sparrow.files.path. Facet checks each path against the grammar, and the
// options of a call, before it reaches a backend, so a backend deals with
// paths that name something, or nothing, in what it keeps.
//
// A backend fails with the errors of this package, or any that
// errors.Is one of them or an io/fs error: Facet answers them with the codes
// of the spec's rules (sparrow.files.serving). The conformance suite in
// package filestest checks a backend against every rule.
type Backend interface {
	// Stat is what a path names, following a symbolic link.
	Stat(ctx context.Context, path string) (Stat, error)
	// List is the entries of a folder, in any order.
	List(ctx context.Context, path string) ([]Entry, error)
	// Read opens the bytes of a file from offset, at most length of them, all
	// the rest where length is negative.
	Read(ctx context.Context, path string, offset, length int64) (io.ReadCloser, error)
	// Write replaces a file with the bytes of data, or makes it, as the
	// options say; it reads data to its end first, and changes nothing where
	// that fails.
	Write(ctx context.Context, path string, data io.Reader, create, overwrite bool) (Stat, error)
	// MakeDirectory makes a folder in a folder that is there.
	MakeDirectory(ctx context.Context, path string) error
	// Delete removes a file, or a folder, with what it holds where
	// recursive.
	Delete(ctx context.Context, path string, recursive bool) error
	// Rename moves a file or a folder, over what is there where overwrite.
	Rename(ctx context.Context, from, to string, overwrite bool) error
	// Watch starts telling the changes at a path, or under it where
	// recursive, and answers once it has: a change that comes after is not
	// missed. It stops when ctx ends or the feed is closed.
	Watch(ctx context.Context, path string, recursive bool) (*Feed, error)
}

// RevisionWriter is implemented by backends that return Stat.Revision.
// Replace checks the file identity and revision atomically with the write.
type RevisionWriter interface {
	Replace(ctx context.Context, path, revision string, data io.Reader) (Stat, error)
}

// Stat is what a path names.
type Stat struct {
	Dir bool
	// Size is the length of a file in bytes, 0 for a folder.
	Size     uint64
	Modified time.Time
	// Created is zero where the backend does not know it.
	Created time.Time
	// ReadOnly says the caller can't write it.
	ReadOnly bool
	// Link says the path is a symbolic link to what it names.
	Link      bool
	MediaType string
	Revision  string
}

// Entry is one entry of a folder.
type Entry struct {
	// Name has no "/".
	Name string
	Dir  bool
	// Size is the length of a file, 0 for a folder.
	Size uint64
	// Modified is zero where the backend does not know it.
	Modified time.Time
	Link     bool
}

// ChangeKind is what happened at a path.
type ChangeKind uint8

// The kinds of change.
const (
	Created ChangeKind = iota
	Changed
	Deleted
)

func (k ChangeKind) String() string { return [...]string{"created", "changed", "deleted"}[k] }

// Change is one change of a watched folder or file.
type Change struct {
	Kind ChangeKind
	Path string
}

// The errors of a backend, each answered with the core code of its name.
var (
	ErrNotFound     = errors.New("not found")
	ErrExists       = errors.New("already exists")
	ErrPrecondition = errors.New("failed precondition")
	ErrDenied       = errors.New("permission denied")
	ErrConflict     = errors.New("file changed since it was read")
	ErrInvalid      = errors.New("invalid argument")
	// ErrExhausted is what a watch ends with where it dropped changes.
	ErrExhausted = errors.New("resource exhausted")
)

// Errorf is an error of a kind above, with a message for the caller that
// says what the call did wrong: Facet answers the message alone.
func Errorf(kind error, format string, args ...any) error {
	return &kindError{kind: kind, msg: fmt.Sprintf(format, args...)}
}

type kindError struct {
	kind error
	msg  string
}

func (e *kindError) Error() string { return e.kind.Error() + ": " + e.msg }
func (e *kindError) Unwrap() error { return e.kind }

// CheckPath fails with ErrInvalid a path that breaks the grammar of
// sparrow.files.path: "/", or "/" and the names of the folders it's in and
// its own, joined by "/", each one or more characters, none of them "/" or
// U+0000, and neither "." nor "..".
func CheckPath(p string) error {
	if p == "/" {
		return nil
	}
	if !strings.HasPrefix(p, "/") {
		return Errorf(ErrInvalid, "%q is not a path: it starts with /", p)
	}
	for _, name := range strings.Split(p[1:], "/") {
		switch {
		case name == "":
			return Errorf(ErrInvalid, "%q is not a path: it has an empty name", p)
		case name == "." || name == "..":
			return Errorf(ErrInvalid, "%q is not a path: it has the name %s", p, name)
		case strings.ContainsRune(name, 0):
			return Errorf(ErrInvalid, "%q is not a path: a name has a NUL", p)
		}
	}
	return nil
}

// Join is the path of a name in a folder.
func Join(dir, name string) string {
	if dir == "/" {
		return "/" + name
	}
	return dir + "/" + name
}

// Split is the folder of a path and its name; "/" has none.
func Split(p string) (dir, name string) {
	i := strings.LastIndexByte(p, '/')
	if i <= 0 {
		return "/", p[i+1:]
	}
	return p[:i], p[i+1:]
}

// Within says whether p is dir or a path in it.
func Within(p, dir string) bool {
	return p == dir || dir == "/" || strings.HasPrefix(p, dir+"/")
}
