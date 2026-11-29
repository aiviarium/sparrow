//go:build linux

package pipe

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport"
	"github.com/aiviarium/sparrow/go/wire"
)

func sockPath(t *testing.T) string {
	// Socket paths are limited to about 108 bytes; t.TempDir can be longer.
	dir, err := os.MkdirTemp("", "sp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return filepath.Join(dir, "s")
}

func listen(t *testing.T, path string) *Listener {
	t.Helper()
	l, err := Listen(path, &ListenOptions{Options: fast})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l
}

func me() PeerCred {
	return PeerCred{UID: uint32(os.Getuid()), GID: uint32(os.Getgid()), PID: int32(os.Getpid())}
}

// TestUnixPeerCred: both ends of a unix socket see the other's process;
// the socket file is only its owner's; messages cross both ways.
func TestUnixPeerCred(t *testing.T) {
	t.Parallel()
	path := sockPath(t)
	l := listen(t, path)
	fi, err := os.Stat(path)
	if err != nil || fi.Mode().Perm() != DefaultSocketMode {
		t.Fatalf("socket mode %v, %v", fi.Mode(), err)
	}
	accepted := make(chan *Conn, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			t.Error(err)
		}
		accepted <- c
	}()
	cli, err := DialUnix(context.Background(), path, fast)
	if err != nil {
		t.Fatal(err)
	}
	srv := <-accepted
	for name, c := range map[string]*Conn{"server": srv, "client": cli} {
		if p, ok := c.Peer(); !ok || p != me() {
			t.Fatalf("%s: Peer() = %+v, %v; want %+v", name, p, ok, me())
		}
	}
	ls, _ := srv.SharedLane(context.Background())
	lc, _ := cli.SharedLane(context.Background())
	big := bytes.Repeat([]byte{5}, 300_000)
	go func() { _ = lc.WriteMessage(big) }() // more than the socket buffer
	if got, err := ls.ReadMessage(); err != nil || !bytes.Equal(got, big) {
		t.Fatalf("server read %d bytes, %v", len(got), err)
	}
	// The client finishes its direction: the server reads the end, closes,
	// and the client's Close returns well before its linger.
	go func() {
		if _, err := ls.ReadMessage(); err == io.EOF {
			_ = srv.Close(status.OK, "")
		}
	}()
	go func() {
		for {
			if _, err := lc.ReadMessage(); err != nil {
				return
			}
		}
	}()
	_ = cli.Close(status.OK, "")
	<-srv.Done()
}

// TestUnixPeerCredChild: the peer is another process, and Peer names it.
func TestUnixPeerCredChild(t *testing.T) {
	t.Parallel()
	path := sockPath(t)
	l := listen(t, path)
	cmd := child(t, "unixecho")
	cmd.Env = append(cmd.Env, "PIPE_TEST_SOCK="+path)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	p, ok := c.Peer()
	if !ok || p.PID != int32(cmd.Process.Pid) || p.UID != uint32(os.Getuid()) {
		t.Fatalf("Peer() = %+v, %v; want pid %d", p, ok, cmd.Process.Pid)
	}
	lane, _ := c.SharedLane(context.Background())
	m := bytes.Repeat([]byte{7}, 100_000)
	if err := lane.WriteMessage(m); err != nil {
		t.Fatal(err)
	}
	if got, err := lane.ReadMessage(); err != nil || !bytes.Equal(got, m) {
		t.Fatalf("echo: %d bytes, %v", len(got), err)
	}
	go func() {
		for {
			if _, err := lane.ReadMessage(); err != nil {
				return
			}
		}
	}()
	_ = c.Close(status.OK, "")
	if err := cmd.Wait(); err != nil {
		t.Fatalf("child: %v", err)
	}
}

// TestUnixPeerKilled: a peer killed in the middle of a message ends the
// connection with unavailable, and a write to it then fails.
func TestUnixPeerKilled(t *testing.T) {
	t.Parallel()
	path := sockPath(t)
	l := listen(t, path)
	cmd := child(t, "unixhalf")
	cmd.Env = append(cmd.Env, "PIPE_TEST_SOCK="+path)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	lane, _ := c.SharedLane(context.Background())
	read := make(chan error, 1)
	go func() {
		_, err := lane.ReadMessage()
		read <- err
	}()
	time.Sleep(50 * time.Millisecond)
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	select {
	case err := <-read:
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("read: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("read did not end when the peer died")
	}
	<-c.Done()
	var ce *transport.CloseError
	if !errors.As(c.Err(), &ce) || ce.Code != status.Unavailable || !ce.Remote {
		t.Fatalf("Err() = %v", c.Err())
	}
	if err := lane.WriteMessage([]byte{0xf6}); err != transport.ErrClosed {
		t.Fatalf("write after the end: %v", err)
	}
}

// TestUnixStaleSocket: a socket file nobody accepts on is replaced; a live
// socket and a path that is not a socket are refused. Not parallel: a
// child that another test forks holds the closed listener's descriptor
// until it execs, and a dial in that window connects.
func TestUnixStaleSocket(t *testing.T) {
	path := sockPath(t)
	old, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	old.SetUnlinkOnClose(false)
	_ = old.Close() // the file stays, as after a crash
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	l := listen(t, path)
	if _, err := Listen(path, nil); err == nil || !strings.Contains(err.Error(), "another process listens") {
		t.Fatalf("second Listen on a live socket: %v", err)
	}
	_ = l.Close()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Close left the socket file: %v", err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Listen(path, nil); err == nil || !strings.Contains(err.Error(), "not a socket") {
		t.Fatalf("Listen on a regular file: %v", err)
	}
}

// TestUnixListenerClose: Close unblocks Accept; DialUnix to a missing
// socket fails at once.
func TestUnixListenerClose(t *testing.T) {
	t.Parallel()
	path := sockPath(t)
	l := listen(t, path)
	done := make(chan error, 1)
	go func() {
		_, err := l.Accept()
		done <- err
	}()
	time.Sleep(20 * time.Millisecond)
	_ = l.Close()
	select {
	case err := <-done:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatalf("Accept after Close: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Accept did not return after Close")
	}
	if _, err := DialUnix(context.Background(), path, nil); err == nil {
		t.Fatal("dialed a closed socket")
	}
}

// TestUnixNewDetectsPeer: New on a *net.UnixConn reads the credentials too.
func TestUnixNewDetectsPeer(t *testing.T) {
	t.Parallel()
	fds, err := unixPair()
	if err != nil {
		t.Fatal(err)
	}
	a, b := New(fds[0], fast), New(fds[1], fast)
	defer a.Close(status.ProtocolError, "")
	defer b.Close(status.ProtocolError, "")
	if p, ok := a.Peer(); !ok || p != me() {
		t.Fatalf("Peer() = %+v, %v", p, ok)
	}
	x, y := net.Pipe()
	defer x.Close()
	if _, ok := New(y, fast).Peer(); ok {
		t.Fatal("a net.Pipe has no peer credentials")
	}
}

func unixPair() ([2]*net.UnixConn, error) {
	var out [2]*net.UnixConn
	dir, err := os.MkdirTemp("", "sp")
	if err != nil {
		return out, err
	}
	defer os.RemoveAll(dir)
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(dir, "p"), Net: "unix"})
	if err != nil {
		return out, err
	}
	defer ln.Close()
	c, err := net.DialUnix("unix", nil, ln.Addr().(*net.UnixAddr))
	if err != nil {
		return out, err
	}
	s, err := ln.AcceptUnix()
	if err != nil {
		return out, err
	}
	out[0], out[1] = s, c
	return out, nil
}

// TestUnixSessionAuthorizesByPeer: a Sparrow server on a unix socket takes
// the principal from the peer's credentials (no credential in Hello), and
// refuses a peer it does not know with GoAway(permission_denied).
func TestUnixSessionAuthorizesByPeer(t *testing.T) {
	t.Parallel()
	for _, allow := range []bool{true, false} {
		t.Run(fmt.Sprint("allow=", allow), func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			path := sockPath(t)
			l := listen(t, path)
			served := make(chan error, 1)
			go func() {
				c, err := l.Accept()
				if err != nil {
					served <- err
					return
				}
				served <- serveLocal(ctx, c, allow)
			}()
			conn, err := DialUnix(ctx, path, fast)
			if err != nil {
				t.Fatal(err)
			}
			cli := node.New(node.Options{})
			defer cli.Close()
			err = cli.Connect(ctx, conn, false)
			if allow {
				if err != nil {
					t.Fatal(err)
				}
				if err := <-served; err != nil {
					t.Fatal(err)
				}
				got, err := cli.Call(ctx, "local", "whoami", nil)
				if want := fmt.Sprintf("local:uid-%d", os.Getuid()); err != nil || got != want {
					t.Fatalf("whoami = %v, %v; want %s", got, err, want)
				}
				return
			}
			if err == nil {
				// The client may be ready before the GoAway arrives.
				_, err = cli.Call(ctx, "local", "whoami", nil)
			}
			if err == nil {
				t.Fatal("a refused peer could call")
			}
			if serr := <-served; serr == nil {
				t.Fatal("the server accepted a refused peer")
			}
			<-conn.Done()
		})
	}
}

// serveLocal serves facet "local" on c, authorizing by the peer's uid.
func serveLocal(ctx context.Context, c *Conn, allow bool) error {
	b := node.NewFacet("local", "1.0.0")
	b.Service("Local").Method("whoami", node.Unit, node.String, func(ctx context.Context, call *session.ServerCall) (any, error) {
		return call.Session().Principal(), nil
	})
	srv := node.New(node.Options{ID: "local", Session: func(cfg *session.Config) {
		cfg.Authenticate = func(context.Context, *wire.Hello) (string, error) {
			p, ok := c.Peer()
			if !ok || !allow || p.UID != uint32(os.Getuid()) {
				return "", &session.Error{Code: status.PermissionDenied, Message: "this uid may not use the socket"}
			}
			return fmt.Sprintf("local:uid-%d", p.UID), nil
		}
	}})
	if _, err := srv.Add(ctx, b.MustBuild()); err != nil {
		return err
	}
	if err := srv.Serve(ctx, c, nil); err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	return nil
}
