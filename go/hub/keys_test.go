package hub

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/keyauth"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
)

// welcomedAs returns the principal the hub's Welcome names.
func welcomedAs(t *testing.T, n *nd.Node) string {
	t.Helper()
	w := n.Session().Welcome()
	p, ok := w.Props["principal"]
	if !ok {
		t.Fatal("Welcome names no principal")
	}
	s, err := cbor.NewDecoder(p).Text()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// dialKey signs in to the hub with k and returns the node, or the error.
func dialKey(t *testing.T, f *fixture, k *keyauth.Key) (*nd.Node, error) {
	t.Helper()
	n := nd.New(nd.Options{Auth: k.Auth("", time.Now()), Logger: testLogger(t), Session: fastSession(nil)})
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := n.Dial(ctx, f.wsURL, nd.DialOptions{}); err != nil {
		return nil, err
	}
	f.onCleanup(n.Close)
	return n, nil
}

type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// A program with an mldsa65-ed25519 key signs in as key:<SHA-256 of its
// 1984-byte public key>, and can be a bootstrap administrator by that
// principal (sparrow.hub.identity.key_principal).
func TestHybridKeySignsIn(t *testing.T) {
	t.Parallel()
	k, err := keyauth.GenerateType(keyauth.MLDSA65Ed25519)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(k.PublicBytes())
	want := "key:" + hex.EncodeToString(sum[:])
	if len(k.PublicBytes()) != 1984 || k.Principal() != want {
		t.Fatalf("principal %s of a %d-byte key", k.Principal(), len(k.PublicBytes()))
	}
	logs := &lockedBuf{}
	f := newFixture(t, func(o *Options) {
		o.Keys = true
		o.Bootstrap = append(o.Bootstrap, Credential{Principal: want})
		o.Logger = slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelInfo}))
	})
	n, err := dialKey(t, f, k)
	if err != nil {
		t.Fatal(err)
	}
	if got := welcomedAs(t, n); got != want {
		t.Fatalf("signed in as %s, want %s", got, want)
	}
	if n.Session().PeerFacet("sparrow.hub.admin") == nil {
		t.Fatal("the hybrid bootstrap administrator does not see sparrow.hub.admin")
	}
	if strings.Contains(logs.String(), "classical") {
		t.Fatalf("a hybrid key was logged as classical:\n%s", logs.String())
	}

	// An Ed25519 key still signs in by default, and the hub says so once.
	ed, _ := keyauth.GenerateType(keyauth.Ed25519)
	for range 2 {
		n, err := dialKey(t, f, ed)
		if err != nil {
			t.Fatal(err)
		}
		if got := welcomedAs(t, n); got != ed.Principal() {
			t.Fatalf("signed in as %s, want %s", got, ed.Principal())
		}
	}
	if c := strings.Count(logs.String(), "classical Ed25519 key"); c != 1 {
		t.Fatalf("the classical sign-in was logged %d times, want once a day:\n%s", c, logs.String())
	}
	if !strings.Contains(logs.String(), "principal="+ed.Principal()) {
		t.Fatalf("the log does not name the principal:\n%s", logs.String())
	}
}

// ClassicalKeys "refuse" turns Ed25519 keys away with GoAway(unauthenticated)
// and a message that says what to do, and still lets composite keys in
// (sparrow.hub.identity.classical_keys).
func TestClassicalKeysRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t, func(o *Options) {
		o.Keys = true
		o.ClassicalKeys = ClassicalKeysRefuse
	})
	ed, _ := keyauth.GenerateType(keyauth.Ed25519)
	_, err := dialKey(t, f, ed)
	if session.Code(err) != status.Unauthenticated || !strings.Contains(err.Error(), "sparrow key upgrade") {
		t.Fatalf("an Ed25519 key on a hub that refuses them: %v", err)
	}
	hy, _ := keyauth.GenerateType(keyauth.MLDSA65Ed25519)
	if _, err := dialKey(t, f, hy); err != nil {
		t.Fatalf("a composite key on a hub that refuses classical ones: %v", err)
	}
	if _, err := New(Options{Store: f.opts.Store, Bootstrap: f.opts.Bootstrap, ClassicalKeys: "maybe"}); err == nil {
		t.Fatal("New took ClassicalKeys \"maybe\"")
	}
}

// A replayed composite credential is refused like an Ed25519 one.
func TestHybridKeyReplayRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t, func(o *Options) { o.Keys = true })
	k, _ := keyauth.GenerateType(keyauth.MLDSA65Ed25519)
	a := k.Auth("", time.Now())
	dial := func() error {
		n := nd.New(nd.Options{Auth: a, Logger: testLogger(t), Session: fastSession(nil)})
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := n.Dial(ctx, f.wsURL, nd.DialOptions{})
		if err == nil {
			f.onCleanup(n.Close)
		}
		return err
	}
	if err := dial(); err != nil {
		t.Fatal(err)
	}
	if err := dial(); session.Code(err) != status.Unauthenticated || !strings.Contains(err.Error(), "already used") {
		t.Fatalf("a replayed composite credential: %v", err)
	}
}
