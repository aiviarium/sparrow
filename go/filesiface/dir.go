package filesiface

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"mime"
	"os"
	pathpkg "path"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"
)

// TempSuffix ends the name of the file a write is made in before it takes the
// place of the file it replaces. A watch does not tell of such a file.
const TempSuffix = ".sparrow-tmp"

// TempName is the name of a file to write name in: made with it hidden and
// short enough for any name.
func TempName(name string) string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	if len(name) > 100 {
		name = name[:100]
	}
	return "." + name + "." + hex.EncodeToString(b[:]) + TempSuffix
}

// Dir is a backend over a local folder, which it never leaves: a path, a
// `..` or a symbolic link that leads out of it is refused, with os.Root. It
// follows symbolic links within the folder, replaces a file whole through a
// temporary file in its folder, keeps its permissions, and tells changes with
// the system's notifications where there are any (see Notify).
type Dir struct{ root *os.Root }

// OpenDir opens the local folder dir as a backend.
func OpenDir(dir string) (*Dir, error) {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Dir{root: r}, nil
}

// Close releases the folder.
func (d *Dir) Close() error { return d.root.Close() }

// rel is the path in the folder of a path of the facet.
func rel(p string) (string, error) {
	if err := CheckPath(p); err != nil {
		return "", err
	}
	if p == "/" {
		return ".", nil
	}
	return p[1:], nil
}

// fail is the error of a file call on path p. folderMissing says that a path
// that isn't there is the folder of one that is made.
func fail(p string, err error, folderMissing bool) error {
	var k *kindError
	if errors.As(err, &k) {
		return err
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if folderMissing {
			return Errorf(ErrPrecondition, "the folder of %s is not there", p)
		}
		return Errorf(ErrNotFound, "%s is not there", p)
	case errors.Is(err, syscall.ENOTEMPTY):
		return Errorf(ErrPrecondition, "%s is a folder that isn't empty", p)
	case errors.Is(err, fs.ErrExist):
		return Errorf(ErrExists, "%s is there", p)
	case errors.Is(err, fs.ErrPermission):
		return Errorf(ErrDenied, "%s may not be reached", p)
	case errors.Is(err, syscall.ENOTDIR):
		return Errorf(ErrPrecondition, "a part of %s is not a folder", p)
	case errors.Is(err, syscall.EISDIR):
		return Errorf(ErrPrecondition, "%s is a folder", p)
	case errors.Is(err, syscall.EINVAL), errors.Is(err, syscall.EXDEV):
		return Errorf(ErrPrecondition, "%s can't be moved there: a folder can't go inside itself, nor to another filesystem", p)
	case errors.Is(err, syscall.ELOOP):
		return Errorf(ErrPrecondition, "%s has too many symbolic links in it", p)
	// os.Root's error for a name that leads out of the folder has no value to
	// compare with.
	case strings.Contains(err.Error(), "path escapes from parent"):
		return Errorf(ErrDenied, "%s leads out of the folder", p)
	}
	return err
}

// FromOS is the error of a backend for what the system answered a call on
// the path p with: not found, taken, denied, a wrong type, or a path that
// leads out of the folder. Errors it does not know it gives back.
func FromOS(p string, err error) error { return fail(p, err, false) }

func statOf(fi fs.FileInfo, link bool) Stat {
	s := Stat{Dir: fi.IsDir(), Modified: fi.ModTime(), Link: link, ReadOnly: fi.Mode().Perm()&0o222 == 0}
	if fi.Mode().IsRegular() {
		s.Size = uint64(fi.Size())
		s.MediaType = mime.TypeByExtension(pathpkg.Ext(fi.Name()))
	}
	return s
}

func (d *Dir) Stat(_ context.Context, p string) (Stat, error) {
	r, err := rel(p)
	if err != nil {
		return Stat{}, err
	}
	fi, err := d.root.Lstat(r)
	if err != nil {
		return Stat{}, fail(p, err, false)
	}
	link := fi.Mode()&fs.ModeSymlink != 0
	if link {
		if fi, err = d.root.Stat(r); err != nil {
			return Stat{}, fail(p, err, false)
		}
	}
	return statOf(fi, link), nil
}

func (d *Dir) List(_ context.Context, p string) ([]Entry, error) {
	r, err := rel(p)
	if err != nil {
		return nil, err
	}
	// A file is not opened to be told it isn't a folder: a pipe would wait.
	if fi, err := d.root.Stat(r); err != nil {
		return nil, fail(p, err, false)
	} else if !fi.IsDir() {
		return nil, Errorf(ErrPrecondition, "%s is not a folder", p)
	}
	f, err := d.root.Open(r)
	if err != nil {
		return nil, fail(p, err, false)
	}
	defer f.Close()
	des, err := f.ReadDir(-1)
	if err != nil {
		return nil, fail(p, err, false)
	}
	out := make([]Entry, 0, len(des))
	for _, de := range des {
		// A name that isn't UTF-8 has no path.
		if !utf8.ValidString(de.Name()) {
			continue
		}
		fi, err := de.Info()
		if err != nil {
			continue // gone since the folder was read
		}
		e := Entry{Name: de.Name()}
		if de.Type()&fs.ModeSymlink != 0 {
			e.Link = true
			// A link that leads nowhere, or out of the folder, is a file.
			if target, err := d.root.Stat(pathpkg.Join(r, de.Name())); err == nil {
				fi = target
			}
		}
		e.Dir, e.Modified = fi.IsDir(), fi.ModTime()
		if fi.Mode().IsRegular() {
			e.Size = uint64(fi.Size())
		}
		out = append(out, e)
	}
	return out, nil
}

type readCloser struct {
	io.Reader
	io.Closer
}

func (d *Dir) Read(_ context.Context, p string, offset, length int64) (io.ReadCloser, error) {
	r, err := rel(p)
	if err != nil {
		return nil, err
	}
	fi, err := d.root.Stat(r)
	if err != nil {
		return nil, fail(p, err, false)
	}
	switch {
	case fi.IsDir():
		return nil, Errorf(ErrPrecondition, "%s is a folder", p)
	case !fi.Mode().IsRegular():
		// Opening a pipe would wait for someone to write to it.
		return nil, Errorf(ErrPrecondition, "%s is not a file with bytes", p)
	}
	f, err := d.root.Open(r)
	if err != nil {
		return nil, fail(p, err, false)
	}
	if offset > 0 {
		// Some filesystems reject seeks past their maximum file size.
		// A read beyond EOF is empty even for those offsets.
		info, err := f.Stat()
		if err != nil {
			f.Close()
			return nil, fail(p, err, false)
		}
		if offset >= info.Size() {
			return readCloser{io.LimitReader(f, 0), f}, nil
		}
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			f.Close()
			return nil, fail(p, err, false)
		}
	}
	var in io.Reader = f
	if length >= 0 {
		in = io.LimitReader(f, length)
	}
	return readCloser{in, f}, nil
}

// maxLinks is how many links one path may lead through.
const maxLinks = 40

// resolve is the path in the folder that a path of a file leads to, through
// the symbolic links it ends in; the folders of a path are followed by the
// system.
func (d *Dir) resolve(p, r string) (string, error) {
	for range maxLinks {
		fi, err := d.root.Lstat(r)
		if err != nil || fi.Mode()&fs.ModeSymlink == 0 {
			return r, nil
		}
		to, err := d.root.Readlink(r)
		if err != nil {
			return "", fail(p, err, false)
		}
		if filepath.IsAbs(to) {
			return "", Errorf(ErrDenied, "%s leads out of the folder", p)
		}
		r = pathpkg.Join(pathpkg.Dir(r), filepath.ToSlash(to))
		if r == ".." || strings.HasPrefix(r, "../") {
			return "", Errorf(ErrDenied, "%s leads out of the folder", p)
		}
	}
	return "", Errorf(ErrPrecondition, "%s has too many symbolic links in it", p)
}

func (d *Dir) Write(_ context.Context, p string, data io.Reader, create, overwrite bool) (Stat, error) {
	r, err := rel(p)
	if err != nil {
		return Stat{}, err
	}
	if p == "/" {
		return Stat{}, Errorf(ErrPrecondition, "/ is a folder")
	}
	target, err := d.resolve(p, r)
	if err != nil {
		return Stat{}, err
	}
	perm := fs.FileMode(0o666) // less the umask
	fi, err := d.root.Lstat(target)
	exists := err == nil
	switch {
	case exists && fi.IsDir():
		return Stat{}, Errorf(ErrPrecondition, "%s is a folder", p)
	case exists:
		perm = fi.Mode().Perm()
	case !errors.Is(err, fs.ErrNotExist):
		return Stat{}, fail(p, err, false)
	default:
		dir := pathpkg.Dir(target)
		if di, err := d.root.Stat(dir); err != nil {
			return Stat{}, fail(p, err, true)
		} else if !di.IsDir() {
			return Stat{}, Errorf(ErrPrecondition, "a part of %s is not a folder", p)
		}
	}
	switch {
	case exists && !overwrite:
		return Stat{}, Errorf(ErrExists, "%s is there", p)
	case !exists && !create:
		return Stat{}, Errorf(ErrNotFound, "%s is not there", p)
	}
	// What replaces the file is made beside it, so that it takes its place in
	// one step, and is never half written. The owner of a file it replaces is
	// not kept.
	tmp := pathpkg.Join(pathpkg.Dir(target), TempName(pathpkg.Base(target)))
	f, err := d.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return Stat{}, fail(p, err, true)
	}
	done := false
	defer func() {
		if !done {
			f.Close()
			_ = d.root.Remove(tmp)
		}
	}()
	if exists {
		if err := f.Chmod(perm); err != nil {
			return Stat{}, fail(p, err, false)
		}
	}
	if _, err := io.CopyBuffer(f, data, make([]byte, 256<<10)); err != nil {
		return Stat{}, err
	}
	if err := f.Sync(); err != nil {
		return Stat{}, fail(p, err, false)
	}
	if err := f.Close(); err != nil {
		return Stat{}, fail(p, err, false)
	}
	done = true
	if err := d.commit(tmp, target, overwrite); err != nil {
		_ = d.root.Remove(tmp)
		return Stat{}, fail(p, err, false)
	}
	return d.Stat(context.Background(), p)
}

// commit puts the file tmp where target is. Without overwrite it is made
// with a link, which fails where the target has appeared since, and that
// makes no other file lose its bytes.
func (d *Dir) commit(tmp, target string, overwrite bool) error {
	if overwrite {
		return d.root.Rename(tmp, target)
	}
	err := d.root.Link(tmp, target)
	if err == nil {
		return d.root.Remove(tmp)
	}
	if errors.Is(err, fs.ErrExist) {
		return err
	}
	// A filesystem without links.
	if _, err := d.root.Lstat(target); err == nil {
		return fs.ErrExist
	}
	return d.root.Rename(tmp, target)
}

func (d *Dir) MakeDirectory(_ context.Context, p string) error {
	r, err := rel(p)
	if err != nil {
		return err
	}
	if p == "/" {
		return Errorf(ErrExists, "/ is there")
	}
	return d.fail1(p, d.root.Mkdir(r, 0o777), true)
}

// fail1 is fail for an error that may be nil.
func (d *Dir) fail1(p string, err error, folderMissing bool) error {
	if err == nil {
		return nil
	}
	return fail(p, err, folderMissing)
}

func (d *Dir) Delete(_ context.Context, p string, recursive bool) error {
	r, err := rel(p)
	if err != nil {
		return err
	}
	if p == "/" {
		return Errorf(ErrPrecondition, "the top folder stays")
	}
	fi, err := d.root.Lstat(r)
	if err != nil {
		return fail(p, err, false)
	}
	if fi.IsDir() && recursive {
		return d.fail1(p, d.root.RemoveAll(r), false)
	}
	return d.fail1(p, d.root.Remove(r), false)
}

func (d *Dir) Rename(_ context.Context, from, to string, overwrite bool) error {
	fr, err := rel(from)
	if err != nil {
		return err
	}
	tr, err := rel(to)
	if err != nil {
		return err
	}
	if from == "/" || to == "/" {
		return Errorf(ErrPrecondition, "the top folder stays where it is")
	}
	src, err := d.root.Lstat(fr)
	if err != nil {
		return fail(from, err, false)
	}
	dst, err := d.root.Lstat(tr)
	switch {
	case err != nil:
	case !overwrite:
		return Errorf(ErrExists, "%s is there", to)
	case from == to:
		return nil
	case src.IsDir() != dst.IsDir():
		return Errorf(ErrPrecondition, "%s and %s are not of one type, so one can't replace the other", from, to)
	case dst.IsDir():
		if Within(to, from) {
			return Errorf(ErrPrecondition, "%s can't go inside itself", from)
		}
		// os.Root, like os.Rename, does not move a folder over one that is
		// there: an empty one is removed first, which a full one refuses.
		if err := d.root.Remove(tr); err != nil {
			return fail(to, err, false)
		}
	}
	return d.fail1(to, d.root.Rename(fr, tr), true)
}

func (d *Dir) Watch(ctx context.Context, p string, recursive bool) (*Feed, error) {
	if err := CheckPath(p); err != nil {
		return nil, err
	}
	feed, err := Notify(ctx, d.Open, p, recursive)
	if err != nil {
		return nil, FromOS(p, err)
	}
	return feed, nil
}

// Open opens a file or a folder of the folder to read, as Notify needs to
// reach one. Its errors are the system's: FromOS says what they mean.
func (d *Dir) Open(p string) (*os.File, error) {
	r, err := rel(p)
	if err != nil {
		return nil, err
	}
	return d.root.Open(r)
}
