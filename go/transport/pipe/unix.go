package pipe

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"syscall"
)

// PeerCred is the process at the other end of a unix socket, as the
// kernel recorded it when the connection was made (SO_PEERCRED on Linux).
// It names the process that called connect or listen, not whoever holds
// the socket now: a descriptor passed on to another process keeps the
// original credentials.
type PeerCred struct {
	UID, GID uint32
	PID      int32
}

// ErrNoPeerCred means the platform gives no peer credentials for unix
// sockets (only Linux is supported).
var ErrNoPeerCred = errors.New("pipe: peer credentials are not supported on this platform")

// Peer returns the peer's credentials, for a connection on a unix socket
// (from Listener.Accept, DialUnix, or New on a *net.UnixConn). ok is false
// for other byte streams and where the platform has none.
func (c *Conn) Peer() (cred PeerCred, ok bool) {
	if c.peer == nil {
		return PeerCred{}, false
	}
	return *c.peer, true
}

// peerOf reads the credentials of a unix socket's peer.
func peerOf(uc *net.UnixConn) (*PeerCred, error) {
	raw, err := uc.SyscallConn()
	if err != nil {
		return nil, err
	}
	var cred *PeerCred
	var gerr error
	if err := raw.Control(func(fd uintptr) { cred, gerr = getPeerCred(fd) }); err != nil {
		return nil, err
	}
	return cred, gerr
}

// DefaultSocketMode is the permission of a socket file Listen creates:
// only its owner may connect.
const DefaultSocketMode fs.FileMode = 0o600

// ListenOptions configure Listen.
type ListenOptions struct {
	// Options apply to every accepted connection.
	Options *Options
	// Mode is the socket file's permission (DefaultSocketMode when zero).
	// It is set right after the socket is bound, so a socket that must
	// never be reachable by others belongs in a directory only its owner
	// can enter.
	Mode fs.FileMode
}

// Listener accepts pipe connections on a unix socket. The side that
// accepts is normally the Sparrow server: the connecting process sends
// Hello (sparrow.streams.pipe).
type Listener struct {
	ln   *net.UnixListener
	opts *Options
}

// Listen listens on the unix socket at path. A socket file left behind by
// a process that is gone (nothing accepts on it) is replaced; a socket
// that answers, or a path that is not a socket, is an error.
func Listen(path string, o *ListenOptions) (*Listener, error) {
	if o == nil {
		o = &ListenOptions{}
	}
	mode := o.Mode
	if mode == 0 {
		mode = DefaultSocketMode
	}
	addr := &net.UnixAddr{Name: path, Net: "unix"}
	ln, err := net.ListenUnix("unix", addr)
	if err != nil && errors.Is(err, syscall.EADDRINUSE) {
		if rerr := removeStale(path); rerr != nil {
			return nil, rerr
		}
		ln, err = net.ListenUnix("unix", addr)
	}
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, mode); err != nil {
		_ = ln.Close()
		return nil, err
	}
	return &Listener{ln: ln, opts: o.Options}, nil
}

// removeStale removes the socket at path if nothing accepts on it.
func removeStale(path string) error {
	fi, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if fi.Mode()&fs.ModeSocket == 0 {
		return fmt.Errorf("pipe: %s exists and is not a socket", path)
	}
	c, err := net.Dial("unix", path)
	if err == nil {
		_ = c.Close()
		return fmt.Errorf("pipe: another process listens on %s", path)
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return fmt.Errorf("pipe: %s is in use: %w", path, err)
	}
	return os.Remove(path)
}

// Accept waits for the next connection. The peer's credentials are read
// before it returns (Conn.Peer); a connection whose credentials cannot be
// read is closed and Accept waits for the next one, except where the
// platform has none (then Peer reports ok false).
func (l *Listener) Accept() (*Conn, error) {
	for {
		uc, err := l.ln.AcceptUnix()
		if err != nil {
			return nil, err
		}
		cred, err := peerOf(uc)
		if err != nil && !errors.Is(err, ErrNoPeerCred) {
			_ = uc.Close()
			continue
		}
		return newUnix(uc, cred, l.opts), nil
	}
}

// Addr is the socket's address.
func (l *Listener) Addr() net.Addr { return l.ln.Addr() }

// Close stops listening and removes the socket file. Connections already
// accepted are not affected.
func (l *Listener) Close() error { return l.ln.Close() }

// DialUnix connects to the unix socket at path. The returned connection is
// the connecting side's end, normally the Sparrow client (it sends Hello).
// Peer gives the listening process's credentials, so a client can check
// it talks to the process it expects (for example one running as root).
func DialUnix(ctx context.Context, path string, o *Options) (*Conn, error) {
	var d net.Dialer
	c, err := d.DialContext(ctx, "unix", path)
	if err != nil {
		return nil, err
	}
	uc := c.(*net.UnixConn)
	cred, err := peerOf(uc)
	if err != nil && !errors.Is(err, ErrNoPeerCred) {
		_ = uc.Close()
		return nil, err
	}
	return newUnix(uc, cred, o), nil
}

func newUnix(uc *net.UnixConn, cred *PeerCred, o *Options) *Conn {
	c := newConn(uc, uc, uc.CloseWrite, uc.Close, o)
	c.peer = cred
	return c
}
