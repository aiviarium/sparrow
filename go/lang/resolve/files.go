package resolve

import (
	"context"
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/std"
	"github.com/aiviarium/sparrow/go/lang/syntax"
)

// FileID identifies a file canonically: one identity per file, whatever
// spelling reached it. A file on disk is its cleaned absolute path with
// symlinks resolved; an embedded standard file is "std:" and its path in the
// embedded tree, such as "std:doc/package.heron".
type FileID string

const stdPrefix = "std:"

// stdFiles holds the standard packages of every source: the language
// core's, embedded, and those a unit adds with AddStd.
var stdFiles = stdFS{std.FS}

// AddStd adds a source of standard packages, laid out as the core's are, from
// the init of the package that brings it. A package of a source may import
// one of another, so a tree needs every source its packages import: the core's
// std/types still imports std/spec, which the core alone doesn't have.
func AddStd(fsys fs.FS) { stdFiles = append(stdFiles, fsys) }

// StdFS is every registered source of standard packages as one file system.
func StdFS() fs.FS { return stdFiles }

// stdFS reads through its sources in order, the first one that has a name
// answering it; the root and any folder listing merge them all.
type stdFS []fs.FS

func (u stdFS) Open(name string) (fs.File, error) {
	for _, f := range u {
		if file, err := f.Open(name); err == nil {
			return file, nil
		}
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

func (u stdFS) ReadDir(name string) ([]fs.DirEntry, error) {
	var out []fs.DirEntry
	seen := map[string]bool{}
	found := false
	for _, f := range u {
		es, err := fs.ReadDir(f, name)
		if err != nil {
			continue
		}
		found = true
		for _, e := range es {
			if !seen[e.Name()] {
				seen[e.Name()] = true
				out = append(out, e)
			}
		}
	}
	if !found {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out, nil
}

// IsStd reports whether the file is embedded in the binary.
func (id FileID) IsStd() bool { return strings.HasPrefix(string(id), stdPrefix) }

// StdEntry is the entry file of a standard package's major version, such
// as "std:types/package.heron", or "std:types/v1/package.heron" for an
// earlier major the binary keeps beside the current one.
func StdEntry(name string, major int) FileID {
	name = strings.TrimPrefix(name, "std/")
	if major > 0 {
		id := FileID(stdPrefix + name + "/v" + strconv.Itoa(major) + "/package.heron")
		if _, err := fs.Stat(stdFiles, strings.TrimPrefix(string(id), stdPrefix)); err == nil {
			return id
		}
	}
	return FileID(stdPrefix + name + "/package.heron")
}

// stdVersionRe finds the version a standard package's node declares.
var stdVersionRe = regexp.MustCompile(`package\([^)]*version = "(\d+)\.`)

// StdImports are the import strings of every standard package the binary
// embeds, each at its newest major, as "std/types@2", sorted by name.
func StdImports() []string {
	entries, _ := fs.ReadDir(stdFiles, ".")
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, err := fs.ReadFile(stdFiles, e.Name()+"/package.heron")
		if err != nil {
			continue
		}
		major := "1"
		if m := stdVersionRe.FindSubmatch(b); m != nil {
			major = string(m[1])
		}
		out = append(out, "std/"+e.Name()+"@"+major)
	}
	sort.Strings(out)
	return out
}

// StdPackage is the standard package an embedded package's entry file
// declares, as "types" for "std:types/package.heron" and for
// "std:types/v1/package.heron", or "" for any other file.
func (id FileID) StdPackage() string {
	s, ok := strings.CutPrefix(string(id), stdPrefix)
	if !ok {
		return ""
	}
	s, ok = strings.CutSuffix(s, "/package.heron")
	if !ok {
		return ""
	}
	if i := strings.Index(s, "/v"); i > 0 {
		if _, err := strconv.Atoi(s[i+2:]); err == nil {
			s = s[:i]
		}
	}
	if strings.Contains(s, "/") {
		return ""
	}
	return s
}

// Dir returns the identity's directory, in the same namespace.
func (id FileID) Dir() string {
	if id.IsStd() {
		return stdPrefix + path.Dir(strings.TrimPrefix(string(id), stdPrefix))
	}
	return filepath.Dir(string(id))
}

// Canonical returns the identity of a path on disk: absolute, cleaned, and
// with every symlink resolved. A path that doesn't exist yet (an unsaved
// editor buffer) is resolved through its nearest existing parent, so it gets
// the identity it will have once written.
func Canonical(p string) (FileID, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	if r, err := filepath.EvalSymlinks(abs); err == nil {
		return FileID(r), nil
	}
	dir, base := filepath.Split(abs)
	if dir == abs || dir == "" {
		return FileID(abs), nil
	}
	up := strings.TrimSuffix(dir, string(filepath.Separator))
	if up == "" {
		// The path's first folder is missing: nothing above it to resolve.
		return FileID(abs), nil
	}
	parent, err := Canonical(up)
	if err != nil {
		return "", err
	}
	return FileID(filepath.Join(string(parent), base)), nil
}

// join resolves a relative reference against a directory in the same
// namespace, giving a canonical identity.
func join(dir, rel string) (FileID, error) {
	if strings.HasPrefix(dir, stdPrefix) {
		p := path.Clean(path.Join(strings.TrimPrefix(dir, stdPrefix), rel))
		if strings.HasPrefix(p, "..") {
			return "", errors.New("path leaves the standard packages")
		}
		return FileID(stdPrefix + p), nil
	}
	if filepath.IsAbs(rel) {
		return Canonical(rel)
	}
	return Canonical(filepath.Join(dir, rel))
}

// File is a parsed source file.
type File struct {
	ID   FileID
	Src  string
	Hash [32]byte
	Tree *syntax.Tree
	// Expansion is set on source a macro produced, which no file on disk
	// holds: it names the invocation the source stands for.
	Expansion *Expansion
	// Template is a template file's text read as a template, a StringLit
	// without quotes, with the diagnostics of its inserts; Tree is its
	// structure, for the editor. Set on a file ending in .macro.heron.
	Template      *syntax.Node
	TemplateDiags []syntax.Diagnostic
}

// Loader reads and parses files. Parses are memoized per file by content
// hash, so a watch loop or the language server reparses only what changed.
type Loader struct {
	// Overlay holds unsaved contents by identity; it wins over the disk.
	Overlay map[FileID]string
	files   map[FileID]*File
	// Parses counts the files parsed, for tests of memoization.
	Parses int
	// Mounts are file systems a caller gave, each read at the absolute
	// path it's mounted at, as the library reads a tree it was handed.
	Mounts map[string]fs.FS
	// Closed reads no file from the disk: a path outside the overlay,
	// the mounts and the standard packages is no such file.
	Closed bool
	// Ctx ends a read when it ends; nil never ends it.
	Ctx context.Context
}

// errStopped is the context's error once it has ended, or nil.
func (l *Loader) errStopped() error {
	if l.Ctx == nil {
		return nil
	}
	return l.Ctx.Err()
}

// mounted finds the file system mounted above an identity and the slash
// path inside it.
func (l *Loader) mounted(id FileID) (fs.FS, string, bool) {
	for root, fsys := range l.Mounts {
		if string(id) == root {
			return fsys, ".", true
		}
		if rel, ok := strings.CutPrefix(string(id), root+"/"); ok {
			return fsys, rel, true
		}
	}
	return nil, "", false
}

// NewLoader returns a loader with an empty cache.
func NewLoader() *Loader {
	return &Loader{Overlay: map[FileID]string{}, files: map[FileID]*File{}}
}

func (l *Loader) read(id FileID) (string, error) {
	if err := l.errStopped(); err != nil {
		return "", err
	}
	if s, ok := l.Overlay[id]; ok {
		return s, nil
	}
	if id.IsStd() {
		b, err := fs.ReadFile(stdFiles, strings.TrimPrefix(string(id), stdPrefix))
		return string(b), err
	}
	if fsys, rel, ok := l.mounted(id); ok {
		b, err := fs.ReadFile(fsys, rel)
		return string(b), err
	}
	if l.Closed {
		return "", fs.ErrNotExist
	}
	b, err := os.ReadFile(string(id))
	return string(b), err
}

// Load returns the parsed file, reparsing only when its content changed.
func (l *Loader) Load(id FileID) (*File, error) {
	src, err := l.read(id)
	if err != nil {
		return nil, err
	}
	h := sha256.Sum256([]byte(src))
	if f, ok := l.files[id]; ok && f.Hash == h {
		return f, nil
	}
	l.Parses++
	f := &File{ID: id, Src: src, Hash: h, Tree: syntax.Parse(string(id), src)}
	if syntax.IsTemplate(string(id)) {
		f.Template, f.TemplateDiags = syntax.Template(src)
	}
	l.files[id] = f
	return f, nil
}

// Cached returns the file as last loaded, or nil.
func (l *Loader) Cached(id FileID) *File { return l.files[id] }

// isDir reports whether the identity names a directory.
func (l *Loader) isDir(id FileID) bool {
	if l.errStopped() != nil {
		return false
	}
	if id.IsStd() {
		st, err := fs.Stat(stdFiles, strings.TrimPrefix(string(id), stdPrefix))
		return err == nil && st.IsDir()
	}
	if fsys, rel, ok := l.mounted(id); ok {
		st, err := fs.Stat(fsys, rel)
		return err == nil && st.IsDir()
	}
	if l.Closed {
		return false
	}
	st, err := os.Stat(string(id))
	return err == nil && st.IsDir()
}

func (l *Loader) exists(id FileID) bool {
	if l.errStopped() != nil {
		return false
	}
	if _, ok := l.Overlay[id]; ok {
		return true
	}
	if id.IsStd() {
		_, err := fs.Stat(stdFiles, strings.TrimPrefix(string(id), stdPrefix))
		return err == nil
	}
	if fsys, rel, ok := l.mounted(id); ok {
		_, err := fs.Stat(fsys, rel)
		return err == nil
	}
	if l.Closed {
		return false
	}
	_, err := os.Stat(string(id))
	return err == nil
}

// glob expands a pattern relative to dir, with `*` within a segment and `**`
// across segments, and returns the matches in path order.
func (l *Loader) glob(dir, pattern string) ([]FileID, error) {
	if err := l.errStopped(); err != nil {
		return nil, err
	}
	pattern = path.Clean(filepath.ToSlash(pattern))
	segs := strings.Split(pattern, "/")
	// The literal prefix before the first segment with a meta character.
	i := 0
	for i < len(segs) && !strings.ContainsAny(segs[i], "*?[") {
		i++
	}
	base, err := join(dir, strings.Join(segs[:i], "/"))
	if err != nil {
		return nil, err
	}
	rest := segs[i:]
	var out []FileID
	walk := func(rel string) {
		if matchSegs(rest, strings.Split(rel, "/")) {
			id, err := join(string(base), rel)
			if err == nil {
				out = append(out, id)
			}
		}
	}
	if base.IsStd() {
		root := strings.TrimPrefix(string(base), stdPrefix)
		_ = fs.WalkDir(stdFiles, root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				walk(strings.TrimPrefix(strings.TrimPrefix(p, root), "/"))
			}
			return nil
		})
	} else if fsys, rel, ok := l.mounted(base); ok {
		_ = fs.WalkDir(fsys, rel, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if rel != "." {
					p = strings.TrimPrefix(strings.TrimPrefix(p, rel), "/")
				}
				walk(p)
			}
			return nil
		})
	} else if !l.Closed {
		root := string(base)
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				walk(filepath.ToSlash(rel))
			}
			return nil
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

func matchSegs(pat, name []string) bool {
	if len(pat) == 0 {
		return len(name) == 0
	}
	if pat[0] == "**" {
		for k := 0; k <= len(name); k++ {
			if matchSegs(pat[1:], name[k:]) {
				return true
			}
		}
		return false
	}
	if len(name) == 0 {
		return false
	}
	ok, err := path.Match(pat[0], name[0])
	return err == nil && ok && matchSegs(pat[1:], name[1:])
}
