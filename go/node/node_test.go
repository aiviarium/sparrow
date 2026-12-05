package node

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/transport/websocket"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/wire"
)

func tctx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func facetID(t *testing.T, s *session.Session, name string) uint64 {
	t.Helper()
	f := s.PeerFacet(name)
	if f == nil {
		t.Fatalf("peer has no facet %q", name)
	}
	return f.ID
}

func methodID(t *testing.T, s *session.Session, facet, method string) (uint64, uint64) {
	t.Helper()
	f := s.PeerFacet(facet)
	if f == nil {
		t.Fatalf("no facet %q", facet)
	}
	m, err := MethodByName(f, method)
	if err != nil {
		t.Fatal(err)
	}
	return f.ID, m.ID
}

func greeter(t *testing.T, name, version string, extra bool) *Facet {
	b := NewFacet(name, version)
	person := b.Struct("Person", Field("name", String), OptionalField("age", Uint))
	color, values := b.Enum("Color", "red", "green")
	_ = values
	svc := b.Service("Greeter")
	svc.Method("greet", person, String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		st := in.(value.Struct)
		return "hello " + st[0].(string), nil
	})
	svc.Method("favorite", Unit, color, func(ctx context.Context, c *session.ServerCall) (any, error) {
		return uint64(64), nil
	})
	if extra {
		svc.Method("bye", String, String, func(ctx context.Context, c *session.ServerCall) (any, error) {
			in, _ := c.Input()
			return "bye " + in.(string), nil
		})
	}
	f, err := b.Build()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// TestNodePublish: a node publishes facets while connected; the hub side
// sees each change after its SchemaUpdate.
func TestNodePublish(t *testing.T) {
	t.Parallel()
	cc, sc := mem.Pipe(mem.Options{})
	ctx := tctx(t)
	hubFacet := NewFacet("sparrow.hub", "1.0.0")
	hubFacet.Service("Hub").Method("time", Unit, Uint, func(ctx context.Context, c *session.ServerCall) (any, error) {
		return uint64(42), nil
	})
	hf := hubFacet.MustBuild()
	hf.Def.ID = 16
	mux := session.NewMux()
	for id, h := range hf.handlers {
		mux.Handle(16, id, h)
	}
	hubCh := make(chan *session.Session, 1)
	go func() {
		s, err := session.NewServer(ctx, sc, session.Config{Schema: &schema.Schema{Format: 2, Name: "hub", Version: "1",
			Facets: []schema.Facet{hf.Def}, Annotations: schema.Annotations{}}, Handler: mux})
		if err != nil {
			t.Error(err)
		}
		hubCh <- s
	}()
	n := New(Options{ID: "greeter"})
	if _, err := n.Add(ctx, greeter(t, "greeter", "1.0.0", false)); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Add(ctx, greeter(t, "other", "1.0.0", false)); err == nil {
		t.Fatal("a facet not named after the node was accepted")
	}
	if err := n.Connect(ctx, cc, true); err != nil {
		t.Fatal(err)
	}
	hub := <-hubCh
	// The node calls the hub by name.
	if v, err := n.Call(ctx, "sparrow.hub", "time", nil); err != nil || v != uint64(42) {
		t.Fatalf("%v %v", v, err)
	}
	f, m := methodID(t, hub, "greeter", "greet")
	if v, err := hub.Unary(ctx, f, m, value.Struct{0: "ann"}, nil); err != nil || v != "hello ann" {
		t.Fatalf("%v %v", v, err)
	}
	// Publish a compatible replacement and a second facet at runtime.
	if _, err := n.Add(ctx, greeter(t, "greeter", "1.1.0", true)); err != nil {
		t.Fatal(err)
	}
	id2, err := n.Add(ctx, greeter(t, "greeter.extra", "1.0.0", false))
	if err != nil {
		t.Fatal(err)
	}
	if id, _ := n.FacetID("greeter"); id != f {
		t.Fatal("replacing a facet changed its ID")
	}
	_, m = methodID(t, hub, "greeter", "bye")
	if v, err := hub.Unary(ctx, f, m, "bob", nil); err != nil || v != "bye bob" {
		t.Fatalf("%v %v", v, err)
	}
	if facetID(t, hub, "greeter.extra") != id2 {
		t.Fatal("facet ID")
	}
	// An incompatible replacement is refused and nothing changes.
	bad := greeter(t, "greeter", "2.0.0", true)
	if _, err := n.Add(ctx, bad); err == nil {
		t.Fatal("incompatible replacement accepted")
	}
	if err := n.Remove(ctx, "greeter.extra"); err != nil {
		t.Fatal(err)
	}
	if hub.PeerFacet("greeter.extra") != nil {
		t.Fatal("removed facet still listed")
	}
	if st := hub.Stats(); st.PeerEpoch != 3 {
		t.Fatalf("peer epoch %d", st.PeerEpoch)
	}
}

// TestNodeAddWhileConnecting: a facet added after the handshake's schema
// was taken, before the session is attached, still reaches the peer.
func TestNodeAddWhileConnecting(t *testing.T) {
	t.Parallel()
	cc, sc := mem.Pipe(mem.Options{})
	ctx := tctx(t)
	hubCh := make(chan *session.Session, 1)
	go func() {
		s, err := session.NewServer(ctx, sc, session.Config{Schema: &schema.Schema{Format: 2, Name: "hub", Version: "1",
			Annotations: schema.Annotations{}}, Handler: session.NewMux()})
		if err != nil {
			t.Error(err)
		}
		hubCh <- s
	}()
	var n *Node
	added := false
	n = New(Options{ID: "greeter", Session: func(*session.Config) {
		if !added {
			added = true
			if _, err := n.Add(ctx, greeter(t, "greeter.late", "1.0.0", false)); err != nil {
				t.Error(err)
			}
		}
	}})
	if _, err := n.Add(ctx, greeter(t, "greeter", "1.0.0", false)); err != nil {
		t.Fatal(err)
	}
	if err := n.Connect(ctx, cc, true); err != nil {
		t.Fatal(err)
	}
	hub := <-hubCh
	if hub.PeerFacet("greeter") == nil || hub.PeerFacet("greeter.late") == nil {
		t.Fatalf("the hub sees %v", hub.PeerSchema())
	}
}

// TestNodeServe: a hub dials a node (the node is the Sparrow server and
// publishes its facets in Welcome) over WebSocket.
func TestNodeServe(t *testing.T) {
	t.Parallel()
	n := New(Options{ID: "greeter"})
	ctx := tctx(t)
	if _, err := n.Add(ctx, greeter(t, "greeter", "1.0.0", false)); err != nil {
		t.Fatal(err)
	}
	served := make(chan error, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		served <- n.Serve(context.Background(), c, func(a *wire.Auth) error {
			if a == nil || a.Scheme != "link" {
				return &session.Error{Code: status.Unauthenticated, Message: "link credential required"}
			}
			return nil
		})
	}))
	defer srv.Close()
	conn, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	hub, err := session.NewClient(ctx, conn, session.Config{Auth: &wire.Auth{Scheme: "link", Credentials: cbor.AppendText(nil, "secret")}})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-served; err != nil {
		t.Fatal(err)
	}
	f, m := methodID(t, hub, "greeter", "greet")
	if v, err := hub.Unary(ctx, f, m, value.Struct{0: "zed"}, nil); err != nil || v != "hello zed" {
		t.Fatalf("%v %v", v, err)
	}
	// Principal metadata is honoured on the authenticated hub link.
	hub.Close(status.OK, "done")
	if err := n.Wait(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestBuilderFlags(t *testing.T) {
	t.Parallel()
	b := NewFacet("x", "1.0.0")
	blob := b.Struct("Blob", Field("data", ByteStream()))
	svc := b.Service("S")
	up := svc.Method("up", blob, Unit, nil)
	down := svc.Method("down", Unit, Stream(Uint), nil)
	plain := svc.Method("plain", String, String, nil, MethodID(40), Idempotent())
	note := svc.Notification("note", String, nil)
	f := b.MustBuild()
	flags := map[uint64]uint64{}
	for _, m := range f.Def.Services[0].Methods {
		flags[m.ID] = m.Flags
	}
	if flags[up] != schema.MethodInputEnd || flags[down] != schema.MethodOutputEnd ||
		flags[plain] != schema.MethodIdempotent || flags[note] != schema.MethodNotification || plain != 40 {
		t.Fatalf("flags %v", flags)
	}
	if _, err := NewFacet("Bad Name", "1.0.0").Build(); err == nil {
		t.Fatal("bad facet name accepted")
	}
}

// TestBuilderEnumSigilNames: an enum value's sigil is named
// "<enum>.<value>" (sparrow.schema.interfaces), so two enums can share a value name, and
// sigil names stay unique within the facet.
func TestBuilderEnumSigilNames(t *testing.T) {
	t.Parallel()
	b := NewFacet("x", "1.0.0")
	_, mode := b.Enum("Mode", "none", "fast")
	_, level := b.Enum("Level", "none")
	f := b.MustBuild()
	names := map[uint64]string{}
	for _, s := range f.Def.Sigils {
		names[s.ID] = s.Name
	}
	if names[mode["none"]] != "Mode.none" || names[mode["fast"]] != "Mode.fast" || names[level["none"]] != "Level.none" {
		t.Fatalf("sigil names %v", names)
	}
	dup := NewFacet("x", "1.0.0")
	dup.ErrorCode("conflict")
	dup.Symbol("conflict")
	if _, err := dup.Build(); err == nil {
		t.Fatal("two sigils named conflict accepted")
	}
}

// TestRunDialReconnects: after the hub drains a session, the node dials
// again (after retry_after_ms) and republishes its facets.
func TestRunDialReconnects(t *testing.T) {
	t.Parallel()
	sessions := make(chan *session.Session, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		s, err := session.NewServer(context.Background(), c, session.Config{MaxClientSchemaSize: -1})
		if err == nil {
			sessions <- s
		}
	}))
	defer srv.Close()
	n := New(Options{ID: "greeter"})
	ctx, cancel := context.WithCancel(tctx(t))
	defer cancel()
	if _, err := n.Add(ctx, greeter(t, "greeter", "1.0.0", false)); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- n.RunDial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), DialOptions{}) }()
	first := <-sessions
	if first.PeerFacet("greeter") == nil {
		t.Fatal("no facet")
	}
	retry := uint64(10)
	first.GoAway(status.GoingAway, "redeploy", &retry)
	select {
	case second := <-sessions:
		f, m := methodID(t, second, "greeter", "greet")
		if v, err := second.Unary(ctx, f, m, value.Struct{0: "again"}, nil); err != nil || v != "hello again" {
			t.Fatalf("%v %v", v, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("no reconnect")
	}
	cancel()
	if err := <-done; err != context.Canceled {
		t.Fatal(err)
	}
}

func TestInterfaceDocumentsAnnotation(t *testing.T) {
	iface := &schema.Interface{Name: "acme.render", Version: "1.0.0", Types: []schema.TypeDef{}, Sigils: []schema.Sigil{},
		Services: []schema.Service{{ID: 0, Name: "R", Annotations: schema.Annotations{}, Methods: []schema.Method{
			{ID: 0, Name: "render", Input: schema.Named(schema.TypeString), Output: schema.Named(schema.TypeString), Errors: []uint64{}, Annotations: schema.Annotations{}},
		}}}}
	hash, _ := iface.Hash()
	want, _ := iface.CanonicalBytes()
	docs := func(n *Node) [][]byte {
		return schema.DecodeInterfaceDocuments(n.Schema().Annotations[schema.InterfaceDocumentsAnnotation])
	}
	ctx := context.Background()

	// The builder keeps the document.
	b := NewFacet("acme.charts", "1.0.0").Implements(iface)
	svc := b.Service("R")
	svc.Method("render", schema.Named(schema.TypeString), schema.Named(schema.TypeString), nil)
	f, err := b.Build()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(f.Def.Implements, hash) || f.Interface == nil {
		t.Fatal("Implements did not set the claim and keep the document")
	}
	n := New(Options{ID: "acme"})
	if got := docs(n); len(got) != 0 {
		t.Fatalf("an empty node lists %d documents", len(got))
	}
	if _, ok := n.Schema().Annotations[schema.InterfaceDocumentsAnnotation]; ok {
		t.Fatal("the annotation is not left out when empty")
	}
	if _, err := n.Add(ctx, f); err != nil {
		t.Fatal(err)
	}
	if got := docs(n); len(got) != 1 || !bytes.Equal(got[0], want) {
		t.Fatalf("documents %x", got)
	}

	// A raw facet takes its document from Options.Interfaces; a claim with
	// no document leaves the annotation out and is logged once.
	raw := &Facet{Def: *f.Def.Clone()}
	raw.Def.Name = "acme.other"
	raw.Interface = nil
	var log bytes.Buffer
	lg := slog.New(slog.NewTextHandler(&log, nil))
	m := New(Options{ID: "acme", Logger: lg})
	if _, err := m.Add(ctx, raw); err != nil {
		t.Fatal(err)
	}
	m.Schema()
	m.Schema()
	if got := docs(m); len(got) != 0 {
		t.Fatalf("documents %x for a claim without one", got)
	}
	if c := strings.Count(log.String(), "no document"); c != 1 {
		t.Fatalf("logged %d times:\n%s", c, log.String())
	}
	p := New(Options{ID: "acme", Interfaces: []*schema.Interface{iface}})
	if _, err := p.Add(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if got := docs(p); len(got) != 1 || !bytes.Equal(got[0], want) {
		t.Fatalf("pool documents %x", got)
	}
}
