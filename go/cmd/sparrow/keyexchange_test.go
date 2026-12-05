package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/transport"
	"github.com/aiviarium/sparrow/go/wire"
)

// syncBuffer is a log sink the hub writes to while the test reads it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// TestKeyExchangeIsHybrid dials a self-signed hub over WebTransport and over
// WebSocket on TLS, and checks that both negotiate the hybrid post-quantum
// group X25519MLKEM768, on the client's side and in the hub's log
// (sparrow.security.key_exchange).
func TestKeyExchangeIsHybrid(t *testing.T) {
	t.Parallel()
	cfg := &Config{WebTransport: "127.0.0.1:0", WebSocket: "127.0.0.1:0", SelfSigned: true, DataDir: t.TempDir()}
	cfg.Bootstrap = []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}}
	logs := &syncBuffer{}
	logger := slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan Addrs, 1)
	done := make(chan error, 1)
	go func() { done <- Run(ctx, cfg, logger, func(a Addrs) { ready <- a }) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	var a Addrs
	select {
	case a = <-ready:
	case err := <-done:
		t.Fatal(err)
	}
	if !strings.HasPrefix(a.WebSocket, "wss://") {
		t.Fatalf("WebSocket listener %q is not on TLS", a.WebSocket)
	}
	p := &hubProc{t: t, addrs: a, log: &bytes.Buffer{}}
	for _, url := range []string{a.WebTransport, a.WebSocket} {
		c := p.client(t, url, "adm", nil)
		st := transport.TLSState(c.Session().Conn())
		if st == nil {
			t.Fatalf("%s: the connection reports no TLS state", url)
		}
		if st.CurveID != tls.X25519MLKEM768 {
			t.Errorf("%s: negotiated %v, want X25519MLKEM768", url, st.CurveID)
		}
	}
	testutil.Eventually(t, 10*time.Second, func() bool {
		return strings.Count(logs.String(), "tls_group=X25519MLKEM768") >= 2
	}, "the hub logged no hybrid group for both sessions:\n%s", logs.String())
	if strings.Contains(logs.String(), "classical") {
		t.Errorf("the hub logged a classical key exchange:\n%s", logs.String())
	}
}

// TestClassicalKeyExchangeIsLogged dials the hub with a client that offers
// only X25519. The session still runs, and the hub says at info that it was
// classical.
func TestClassicalKeyExchangeIsLogged(t *testing.T) {
	t.Parallel()
	cfg := &Config{WebSocket: "127.0.0.1:0", SelfSigned: true, DataDir: t.TempDir()}
	cfg.Bootstrap = []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}}
	logs := &syncBuffer{}
	logger := slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan Addrs, 1)
	done := make(chan error, 1)
	go func() { done <- Run(ctx, cfg, logger, func(a Addrs) { ready <- a }) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	var a Addrs
	select {
	case a = <-ready:
	case err := <-done:
		t.Fatal(err)
	}
	h, _ := hex.DecodeString(a.CertHash)
	hc := pinnedClient(h)
	// A peer from before hybrid key exchange, such as Bun 1.3 or an old Safari.
	hc.Transport.(*http.Transport).TLSClientConfig.CurvePreferences = []tls.CurveID{tls.X25519}
	n := node.New(node.Options{Auth: &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, "adm")}})
	dctx, dcancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer dcancel()
	if err := n.Dial(dctx, a.WebSocket, node.DialOptions{HTTPClient: hc}); err != nil {
		t.Fatalf("a classical peer could not connect: %v\n%s", err, logs.String())
	}
	if st := transport.TLSState(n.Session().Conn()); st == nil || st.CurveID != tls.X25519 {
		t.Fatalf("negotiated %v, want X25519", st)
	}
	testutil.Eventually(t, 10*time.Second, func() bool {
		return strings.Contains(logs.String(), "key exchange was classical") && strings.Contains(logs.String(), "tls_group=X25519")
	}, "the hub did not log the classical key exchange at info:\n%s", logs.String())
}
