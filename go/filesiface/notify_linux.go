package filesiface

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// Notify watches a file or a folder of the files a backend keeps with the
// system's inotify, and tells what changes at a path, or under a folder
// where recursive, as a feed (sparrow.files.serving.watches). open opens the
// folder or file at a path of the backend, the way it reaches its files: the
// watch never goes where open does not, and it fails with open's errors.
//
// A file is watched through its folder, so that a file that is replaced by
// another moved over it, as editors save, is still watched. Files that a
// write of this package makes, as TempSuffix ends their names, are not told.
func Notify(ctx context.Context, open func(path string) (*os.File, error), path string, recursive bool) (*Feed, error) {
	n := &notifier{open: open, recursive: recursive, dirs: map[int32]string{}, wds: map[string]int32{}}
	f, err := open(path)
	if err != nil {
		return nil, err
	}
	fi, err := f.Stat()
	f.Close()
	if err != nil {
		return nil, err
	}
	n.base = path
	if !fi.IsDir() {
		n.base, n.only = Split(path)
		recursive, n.recursive = false, false
	}
	fd, err := syscall.InotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK)
	if err != nil {
		return nil, notifyErr(err)
	}
	n.file = os.NewFile(uintptr(fd), "inotify")
	n.feed = NewFeed(ctx)
	n.feed.OnClose(func() { n.file.Close() })
	if err := n.add(n.base, false); err != nil {
		n.feed.Close()
		return nil, err
	}
	go n.run()
	return n.feed, nil
}

// The events a watch asks for.
const watchMask = syscall.IN_CREATE | syscall.IN_DELETE | syscall.IN_MODIFY | syscall.IN_ATTRIB | syscall.IN_MOVED_FROM |
	syscall.IN_MOVED_TO | syscall.IN_DELETE_SELF | syscall.IN_MOVE_SELF | syscall.IN_ONLYDIR | syscall.IN_EXCL_UNLINK

type notifier struct {
	open      func(string) (*os.File, error)
	recursive bool
	file      *os.File
	feed      *Feed
	// base is the folder watched, and only the one name in it that a watch
	// of a file tells.
	base, only string
	// dirs and wds are the folders watched, by their watch and their path.
	// Only the first adds, and then run, so they need no lock.
	dirs map[int32]string
	wds  map[string]int32
}

func notifyErr(err error) error {
	switch {
	case errors.Is(err, syscall.ENOSPC), errors.Is(err, syscall.EMFILE), errors.Is(err, syscall.ENFILE):
		return Errorf(ErrExhausted, "the system has no more folders to watch for this user: raise fs.inotify.max_user_watches or fs.inotify.max_user_instances")
	}
	return err
}

// add watches the folder at a path, and the folders in it where recursive.
// With found, what it finds in a folder that is new is told as created.
func (n *notifier) add(path string, found bool) error {
	f, err := n.open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	rc, err := f.SyscallConn()
	if err != nil {
		return err
	}
	var wd int
	var werr error
	// The folder is reached through its descriptor, which os.Root or the
	// backend's own open confined; a path would be looked up again.
	if err := rc.Control(func(fd uintptr) {
		wd, werr = n.control(func(ifd int) (int, error) {
			return syscall.InotifyAddWatch(ifd, fmt.Sprintf("/proc/self/fd/%d", fd), watchMask)
		})
	}); err != nil {
		return err
	}
	if werr != nil {
		return notifyErr(werr)
	}
	n.dirs[int32(wd)], n.wds[path] = path, int32(wd)
	if !n.recursive {
		return nil
	}
	des, err := f.ReadDir(-1)
	if err != nil {
		return err
	}
	for _, de := range des {
		if isTemp(de.Name()) {
			continue
		}
		sub := Join(path, de.Name())
		if found {
			n.feed.Send(Change{Created, sub})
		}
		if de.IsDir() {
			if err := n.add(sub, found); err != nil && !errors.Is(err, os.ErrNotExist) && !errors.Is(err, os.ErrPermission) {
				return err
			}
		}
	}
	return nil
}

// control runs a call on the inotify descriptor, which stays open while it
// does.
func (n *notifier) control(call func(ifd int) (int, error)) (int, error) {
	rc, err := n.file.SyscallConn()
	if err != nil {
		return 0, err
	}
	var r int
	var cerr error
	if err := rc.Control(func(fd uintptr) { r, cerr = call(int(fd)) }); err != nil {
		return 0, err
	}
	return r, cerr
}

func isTemp(name string) bool { return strings.HasSuffix(name, TempSuffix) }

// forget stops watching the folder at a path and those in it.
func (n *notifier) forget(path string) {
	for wd, p := range n.dirs {
		if Within(p, path) {
			_, _ = n.control(func(ifd int) (int, error) { return syscall.InotifyRmWatch(ifd, uint32(wd)) })
			delete(n.dirs, wd)
			delete(n.wds, p)
		}
	}
}

func (n *notifier) run() {
	buf := make([]byte, 64<<10)
	for {
		k, err := n.file.Read(buf)
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, os.ErrClosed) {
				n.feed.Fail(err)
			}
			return
		}
		for off := 0; off+syscall.SizeofInotifyEvent <= k; {
			ev := (*syscall.InotifyEvent)(unsafe.Pointer(&buf[off]))
			name := ""
			if ev.Len > 0 {
				raw := buf[off+syscall.SizeofInotifyEvent : off+syscall.SizeofInotifyEvent+int(ev.Len)]
				name = strings.TrimRight(string(raw), "\x00")
			}
			off += syscall.SizeofInotifyEvent + int(ev.Len)
			if err := n.event(ev, name); err != nil {
				n.feed.Fail(err)
				return
			}
		}
	}
}

func (n *notifier) event(ev *syscall.InotifyEvent, name string) error {
	if ev.Mask&syscall.IN_Q_OVERFLOW != 0 {
		return Errorf(ErrExhausted, "the system dropped changes: watch again, and read what changed")
	}
	dir, ok := n.dirs[ev.Wd]
	if !ok {
		return nil
	}
	if ev.Mask&syscall.IN_IGNORED != 0 {
		delete(n.dirs, ev.Wd)
		delete(n.wds, dir)
		return nil
	}
	if name == "" {
		// The folder watched is itself gone; those under it were told by their folders.
		if dir == n.base && n.only == "" && ev.Mask&(syscall.IN_DELETE_SELF|syscall.IN_MOVE_SELF) != 0 {
			n.feed.Send(Change{Deleted, dir})
		}
		return nil
	}
	if isTemp(name) || (n.only != "" && name != n.only) {
		return nil
	}
	p, isDir := Join(dir, name), ev.Mask&syscall.IN_ISDIR != 0
	switch {
	case ev.Mask&(syscall.IN_CREATE|syscall.IN_MOVED_TO) != 0:
		n.feed.Send(Change{Created, p})
		if isDir && n.recursive {
			if err := n.add(p, true); err != nil && !errors.Is(err, os.ErrNotExist) && !errors.Is(err, os.ErrPermission) {
				return err
			}
		}
	case ev.Mask&(syscall.IN_DELETE|syscall.IN_MOVED_FROM) != 0:
		n.feed.Send(Change{Deleted, p})
		if isDir {
			n.forget(p)
		}
	default:
		n.feed.Send(Change{Changed, p})
	}
	return nil
}
