package bridgeclient_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge/bridgeclient"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/internal/bridgetest"
	"github.com/aiviarium/sparrow/go/internal/parcels"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

const helperEnv = "SPARROW_BRIDGE_TEST_SERVER"

func TestMain(m *testing.M) {
	if os.Getenv(helperEnv) != "" {
		serveParcels(os.Stdin, os.Stdout)
		return
	}
	os.Exit(m.Run())
}

// serveParcels is the JSON-RPC server a bridge command runs: it answers
// parcels.get over Content-Length frames, after a request of its own that
// the bridge must refuse with -32601.
func serveParcels(in io.Reader, out io.Writer) {
	tp := textproto.NewReader(bufio.NewReader(in))
	write := func(v string) { fmt.Fprintf(out, "Content-Length: %d\r\n\r\n%s", len(v), v) }
	read := func() string {
		h, err := tp.ReadMIMEHeader()
		if err != nil {
			os.Exit(0)
		}
		n, _ := strconv.Atoi(h.Get("Content-Length"))
		b := make([]byte, n)
		_, _ = io.ReadFull(tp.R, b)
		return string(b)
	}
	for {
		req := read()
		write(`{"jsonrpc": "2.0", "id": "srv-1", "method": "ping"}`)
		refused := strings.Contains(read(), `-32601`)
		var id int
		_, _ = fmt.Sscanf(req[strings.Index(req, `"id":`):], `"id":%d`, &id)
		switch {
		case !refused:
			write(fmt.Sprintf(`{"jsonrpc": "2.0", "id": %d, "result": {"id": "refused-not", "state": "delivered", "weight_grams": 1}}`, id))
		case strings.Contains(req, `"p_9"`):
			write(fmt.Sprintf(`{"jsonrpc": "2.0", "id": %d, "error": {"code": -32004, "message": "No parcel here.", "data": {"id": "not_found"}}}`, id))
		default:
			write(fmt.Sprintf(`{"jsonrpc": "2.0", "id": %d, "result": {"id": "p_1042", "state": "in_transit", "weight_grams": 1250}}`, id))
		}
	}
}

// loop is hub A, which hosts the parcels facet, and hub B, which bridges to
// A's hosted protocols as the nodes given.
type loop struct {
	a *bridgetest.Env
	b *hub.Hub
}

// via names the node of a protocol: its facet is listed as `<node>/acme.parcels`.
func via(node string) string { return node + "/" + parcels.Name }

func parcelsBytes(t *testing.T) []byte {
	t.Helper()
	b, err := parcels.Facet().Def.CanonicalBytes()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func str(s string) *string { return &s }

func hubPin(s *httptest.Server) []byte {
	sum := sha256.Sum256(s.Certificate().RawSubjectPublicKeyInfo)
	return sum[:]
}

// startB starts hub B with a node for each of the bridges, whose facet is
// the parcels facet. B's administrator may use each.
func startB(t *testing.T, bridges map[string]admin.Bridge, commands map[string][]string) *hub.Hub {
	t.Helper()
	st, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	b, err := hub.New(hub.Options{Store: st, Bootstrap: []hub.Credential{{Token: "admin", Principal: "user:admin"}},
		Authenticate: hub.TicketAuth(&web.Tickets{Key: key, Audience: "test"}), Bridges: &bridgeclient.Bridges{Commands: commands, Grace: time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Close(time.Second) })
	snap := b.Admin().Get()
	doc := snap.Config.Clone()
	doc.Nodes = map[string]*admin.NodeConfig{}
	n := 0
	for node, br := range bridges {
		br := br
		br.Facet = parcelsBytes(t)
		if br.Secret != "" {
			n++
			br.Secret = "key-" + node
			if err := b.Admin().SetSecret(br.Secret, []byte("alice-"+strconv.Itoa(n))); err != nil {
				t.Fatal(err)
			}
		}
		doc.Nodes[node] = &admin.NodeConfig{Link: admin.Bridged(br)}
		doc.Grants = append(doc.Grants, admin.Grant{Principal: "user:admin", Target: via(node), Level: admin.LevelUse})
	}
	if _, err := b.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
		t.Fatal(err)
	}
	return b
}

// bridgeTo is a bridge of A's hosted protocol at a path, presenting one of
// alice's tokens, which startB chooses, as a bearer token.
func bridgeTo(a *bridgetest.Env, p admin.Protocol, scheme, path string) admin.Bridge {
	return admin.Bridge{Protocol: p, At: admin.Endpoint{URL: str(scheme + strings.TrimPrefix(a.URL, "https") + path)}, Secret: "a", Pin: a.Pin}
}

// side is a session and the facet it calls.
type side struct {
	t *testing.T
	s *session.Session
	f *schema.Facet
}

func (x side) method(name string) uint64 {
	m, err := schemaMethod(x.f, name)
	if err != nil {
		x.t.Fatal(err)
	}
	return m
}

func schemaMethod(f *schema.Facet, name string) (uint64, error) {
	for _, s := range f.Services {
		for _, m := range s.Methods {
			if m.Name == name {
				return m.ID, nil
			}
		}
	}
	return 0, fmt.Errorf("no method %s", name)
}

func (x side) open(method string, in any) *session.ClientCall {
	x.t.Helper()
	cc, err := x.s.Call(context.Background(), x.f.ID, x.method(method), in, nil)
	if err != nil {
		x.t.Fatal(err)
	}
	return cc
}

func (x side) unary(method string, in any) (any, error) {
	cc := x.open(method, in)
	return cc.Response(context.Background())
}

func (x side) serverStream(method string, in any) ([]any, error) {
	cc := x.open(method, in)
	var out []any
	for {
		v, err := cc.Recv(context.Background())
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		out = append(out, v)
	}
}

func (x side) clientStream(method string, items ...any) (any, error) {
	cc := x.open(method, nil)
	for _, it := range items {
		if err := cc.Send(context.Background(), it); err != nil {
			return nil, err
		}
	}
	_ = cc.CloseSend(nil)
	return cc.Response(context.Background())
}

func (x side) bidi(method string, items ...any) ([]any, error) {
	cc := x.open(method, nil)
	var out []any
	for _, it := range items {
		if err := cc.Send(context.Background(), it); err != nil {
			return out, err
		}
		v, err := cc.Recv(context.Background())
		if err != nil {
			return out, err
		}
		out = append(out, v)
	}
	_ = cc.CloseSend(nil)
	if _, err := cc.Recv(context.Background()); !errors.Is(err, io.EOF) {
		return out, fmt.Errorf("the end of the stream: %v", err)
	}
	return out, nil
}

// sides returns A's session, called as alice, and B's, as its administrator,
// once B lists the node's facet.
func (l *loop) sides(t *testing.T, node string) (direct, bridged side) {
	t.Helper()
	req := httptest.NewRequest("POST", "/", nil)
	req.Header.Set("Authorization", "Bearer alice")
	as, release, err := l.a.Host.Session(context.Background(), httptest.NewRecorder(), req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(release)
	direct = side{t, as, facetOf(t, as, parcels.Name)}
	testutil.Eventually(t, 10*time.Second, func() bool {
		cc, sc := mem.Pipe(mem.Options{})
		go l.b.ServeConn(context.Background(), sc)
		s, err := session.NewClient(context.Background(), cc, session.Config{Auth: &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, "admin")}})
		if err != nil {
			return false
		}
		for i := range s.PeerSchema().Schema().Facets {
			if f := &s.PeerSchema().Schema().Facets[i]; f.Name == via(node) {
				bridged = side{t, s, f}
				return true
			}
		}
		s.Close(status.GoingAway, "")
		return false
	}, "B lists %s", via(node))
	// A's session is the host's, pooled for alice and shared with the bridges.
	t.Cleanup(func() { bridged.s.Close(status.GoingAway, "") })
	return direct, bridged
}

func facetOf(t *testing.T, s *session.Session, name string) *schema.Facet {
	t.Helper()
	for i := range s.PeerSchema().Schema().Facets {
		if f := &s.PeerSchema().Schema().Facets[i]; f.Name == name {
			return f
		}
	}
	t.Fatalf("no facet %s", name)
	return nil
}

// same checks that a call through the bridge answers as the direct call
// does: the same output, or the same error with the same code, message
// and details.
func same(t *testing.T, what string, direct, bridged any, derr, berr error) {
	t.Helper()
	var de, be *session.Error
	switch {
	case errors.As(derr, &de) != errors.As(berr, &be):
		t.Errorf("%s: direct %v, bridged %v", what, derr, berr)
	case de != nil:
		if de.Code != be.Code || de.Message != be.Message || !bytes.Equal(de.Details, be.Details) {
			t.Errorf("%s: direct %d %q %x, bridged %d %q %x", what, de.Code, de.Message, de.Details, be.Code, be.Message, be.Details)
		}
	case derr != nil || berr != nil:
		t.Errorf("%s: direct %v, bridged %v", what, derr, berr)
	case !reflect.DeepEqual(direct, bridged):
		t.Errorf("%s: direct %v, bridged %v", what, direct, bridged)
	}
}

func get(id string) any { return value.Struct{0: id} }

// unaryCases are the calls every protocol carries.
func unaryCases(t *testing.T, direct, bridged side) {
	for _, c := range []struct {
		name, method string
		in           any
	}{
		{"a parcel", "getParcel", get("p_1042")},
		{"a parcel that isn't there", "getParcel", get("p_9")},
		{"a label", "createLabel", value.Struct{0: value.Struct{0: value.Struct{0: "1 Main St", 1: "Springfield"}}}},
		{"an address that can't be delivered to", "createLabel", value.Struct{0: value.Struct{0: value.Struct{0: "1 Main St", 1: "Nowhere"}}}},
	} {
		d, derr := direct.unary(c.method, c.in)
		b, berr := bridged.unary(c.method, c.in)
		same(t, c.name, d, b, derr, berr)
		if c.name == "a parcel" && derr != nil {
			t.Fatal(derr)
		}
	}
}

func TestProtocols(t *testing.T) {
	var ended atomic.Bool
	a := bridgetest.New(t, []admin.Protocol{admin.HTTP, admin.JSONRPC, admin.GRPC, admin.GRPCWeb, admin.Connect}, false, func() { ended.Store(true) })
	b := startB(t, map[string]admin.Bridge{
		"viahttp":    bridgeTo(a, admin.HTTP, "https", "/sparrow/http/"+parcels.Name),
		"viapost":    bridgeTo(a, admin.JSONRPC, "https", "/sparrow/jsonrpc/"+parcels.Name),
		"viasocket":  bridgeTo(a, admin.JSONRPC, "wss", "/sparrow/jsonrpc/"+parcels.Name),
		"viagrpc":    bridgeTo(a, admin.GRPC, "https", ""),
		"viagrpcweb": bridgeTo(a, admin.GRPCWeb, "https", ""),
		"viaconnect": bridgeTo(a, admin.Connect, "https", ""),
	}, nil)
	l := &loop{a: a, b: b}
	for _, c := range []struct {
		node          string
		stream, bidi  bool
		clientStreams bool
	}{
		{"viahttp", true, false, true},
		{"viapost", false, false, false},
		{"viasocket", false, false, false},
		{"viagrpc", true, true, true},
		{"viagrpcweb", true, false, false},
		{"viaconnect", true, false, false},
	} {
		t.Run(c.node, func(t *testing.T) {
			direct, bridged := l.sides(t, c.node)
			unaryCases(t, direct, bridged)
			if c.stream {
				d, derr := direct.serverStream("watchParcel", get("p_1042"))
				b, berr := bridged.serverStream("watchParcel", get("p_1042"))
				same(t, "a server stream", d, b, derr, berr)
				if len(d) != 3 {
					t.Errorf("the stream has %d items", len(d))
				}
				// A caller that cancels ends the call at the server.
				ended.Store(false)
				cc := bridged.open("watchParcel", get(parcels.SlowID))
				if _, err := cc.Recv(context.Background()); err != nil {
					t.Fatal(err)
				}
				_ = cc.Cancel(status.Cancelled)
				testutil.Eventually(t, 5*time.Second, ended.Load, "the server's call ends")
			}
			if c.clientStreams {
				scans := []any{value.Struct{0: "a"}, value.Struct{0: "b"}, value.Struct{0: "c"}}
				d, derr := direct.clientStream("uploadScans", scans...)
				b, berr := bridged.clientStream("uploadScans", scans...)
				same(t, "a client stream", d, b, derr, berr)
			}
			if c.bidi {
				w := []any{value.Struct{0: int64(1), 1: int64(-1)}, value.Struct{0: int64(2), 1: int64(-2)}}
				d, derr := direct.bidi("navigate", w...)
				b, berr := bridged.bidi("navigate", w...)
				same(t, "a bidi stream", d, b, derr, berr)
				if len(d) != 2 {
					t.Errorf("the stream has %d items", len(d))
				}
			}
		})
	}
}

// A method a protocol doesn't carry is unimplemented.
func TestNotCarried(t *testing.T) {
	a := bridgetest.New(t, []admin.Protocol{admin.HTTP, admin.JSONRPC}, false, nil)
	b := startB(t, map[string]admin.Bridge{
		"viahttp": bridgeTo(a, admin.HTTP, "https", "/sparrow/http/"+parcels.Name),
		"viapost": bridgeTo(a, admin.JSONRPC, "https", "/sparrow/jsonrpc/"+parcels.Name),
	}, nil)
	l := &loop{a: a, b: b}
	_, viaHTTP := l.sides(t, "viahttp")
	// The bridge can reject the call before the first send. Read its
	// status on the receive half instead of racing it with an item.
	cc := viaHTTP.open("navigate", nil)
	_ = cc.CloseSend(nil)
	_, err := cc.Recv(context.Background())
	if session.Code(err) != status.Unimplemented {
		t.Errorf("a bidi stream over HTTP: %v", err)
	}
	_, post := l.sides(t, "viapost")
	if _, err := post.serverStream("watchParcel", get("p_1042")); session.Code(err) != status.Unimplemented {
		t.Errorf("a server stream over JSON-RPC: %v", err)
	}
}

// A secret goes in the bridge's header as the whole value, and in no other.
func TestSecretHeader(t *testing.T) {
	a := bridgetest.New(t, []admin.Protocol{admin.HTTP, admin.Connect}, false, nil)
	var keys, auths []string
	front := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-Api-Key")
		keys, auths = append(keys, key), append(auths, r.Header.Get("Authorization"))
		if !strings.HasPrefix(key, "alice-") {
			http.Error(w, "no key", http.StatusUnauthorized)
			return
		}
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Del("X-Api-Key")
		a.Mux.ServeHTTP(w, r)
	}))
	front.EnableHTTP2 = true
	front.StartTLS()
	t.Cleanup(front.Close)
	pin := hubPin(front)
	at := func(p admin.Protocol, path string) admin.Bridge {
		return admin.Bridge{Protocol: p, At: admin.Endpoint{URL: str(front.URL + path)}, Secret: "a", Header: "X-Api-Key", Pin: pin}
	}
	b := startB(t, map[string]admin.Bridge{"viahttp": at(admin.HTTP, "/sparrow/http/"+parcels.Name), "viaconnect": at(admin.Connect, "")}, nil)
	l := &loop{a: a, b: b}
	for _, node := range []string{"viahttp", "viaconnect"} {
		direct, bridged := l.sides(t, node)
		d, derr := direct.unary("getParcel", get("p_1042"))
		v, berr := bridged.unary("getParcel", get("p_1042"))
		same(t, node, d, v, derr, berr)
	}
	if len(keys) < 2 {
		t.Fatalf("the front saw %d calls", len(keys))
	}
	for i := range keys {
		if !strings.HasPrefix(keys[i], "alice-") || auths[i] != "" {
			t.Errorf("call %d: X-Api-Key %q, Authorization %q", i, keys[i], auths[i])
		}
	}
}

// A bridge whose server presents another key than its pin fails each call
// with unavailable, and stays connected.
func TestPinMismatch(t *testing.T) {
	a := bridgetest.New(t, []admin.Protocol{admin.HTTP}, false, nil)
	br := bridgeTo(a, admin.HTTP, "https", "/sparrow/http/"+parcels.Name)
	br.Pin = bytes.Repeat([]byte{1}, 32)
	l := &loop{a: a, b: startB(t, map[string]admin.Bridge{"viahttp": br}, nil)}
	_, bridged := l.sides(t, "viahttp")
	if _, err := bridged.unary("getParcel", get("p_1042")); session.Code(err) != status.Unavailable {
		t.Errorf("a call to a server with another key: %v", err)
	}
	if st := l.b.Admin().NodeStates()["viahttp"].State; st != admin.Connected {
		t.Errorf("the bridge is %v", st)
	}
}

// A bridge over a WebSocket that can't connect is offline, with the reason.
func TestSocketOffline(t *testing.T) {
	br := admin.Bridge{Protocol: admin.JSONRPC, At: admin.Endpoint{URL: str("wss://127.0.0.1:1/rpc")}}
	b := startB(t, map[string]admin.Bridge{"viasocket": br}, nil)
	testutil.Eventually(t, 10*time.Second, func() bool {
		ns := b.Admin().NodeStates()["viasocket"]
		return ns.State == admin.Offline && ns.Message != nil
	}, "the bridge is offline")
}

// A bridge command is a program the hub starts, and its facet answers
// through its standard input and output.
func TestCommand(t *testing.T) {
	t.Setenv(helperEnv, "1")
	a := bridgetest.New(t, nil, false, nil)
	br := admin.Bridge{Protocol: admin.JSONRPC, At: admin.Endpoint{Command: str("parcels")}}
	b := startB(t, map[string]admin.Bridge{"viacommand": br}, map[string][]string{"parcels": {os.Args[0]}})
	l := &loop{a: a, b: b}
	_, bridged := l.sides(t, "viacommand")
	out, err := bridged.unary("getParcel", get("p_1042"))
	if err != nil {
		t.Fatal(err)
	}
	if got := out.(value.Struct); got[0] != "p_1042" || got[2] != uint64(1250) {
		t.Errorf("a parcel: %v", out)
	}
	if _, err := bridged.unary("getParcel", get("p_9")); session.Code(err) != status.NotFound {
		t.Errorf("a parcel that isn't there: %v", err)
	}
	// A command the hub doesn't have is no valid document.
	snap := b.Admin().Get()
	doc := snap.Config.Clone()
	doc.Nodes["other"] = &admin.NodeConfig{Link: admin.Bridged(admin.Bridge{Protocol: admin.JSONRPC, At: admin.Endpoint{Command: str("nope")}, Facet: parcelsBytes(t)})}
	if _, err := b.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err == nil {
		t.Error("a command the hub lacks was accepted")
	}
}
