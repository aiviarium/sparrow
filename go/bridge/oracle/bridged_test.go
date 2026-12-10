package oracle

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge/bridgeclient"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// via is the node of a client bridge, whose facet the hub lists as `via/<facet>`.
const via = "via"

// bridged is a hub whose node is a client bridge of the facet f to a server
// of another protocol, and the session of its administrator, who calls it.
type bridged struct {
	t *testing.T
	s *session.Session
	f *schema.Facet
}

// bridge starts the hub. The bridge presents secret to the server as its
// credential; commands are the hub's bridge commands.
func bridge(t *testing.T, f *schema.Facet, br admin.Bridge, secret string, commands map[string][]string) *bridged {
	t.Helper()
	st, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	h, err := hub.New(hub.Options{Store: st, Bootstrap: []hub.Credential{{Token: "admin", Principal: "user:admin"}},
		Authenticate: hub.TicketAuth(&web.Tickets{Key: key, Audience: "test"}), Bridges: &bridgeclient.Bridges{Commands: commands, Grace: time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(time.Second) })
	if br.Facet, err = f.CanonicalBytes(); err != nil {
		t.Fatal(err)
	}
	if secret != "" {
		br.Secret = "key"
		if err := h.Admin().SetSecret("key", []byte(secret)); err != nil {
			t.Fatal(err)
		}
	}
	snap := h.Admin().Get()
	doc := snap.Config.Clone()
	doc.Nodes = map[string]*admin.NodeConfig{via: {Link: admin.Bridged(br)}}
	doc.Grants = append(doc.Grants, admin.Grant{Principal: "user:admin", Target: via + "/" + f.Name, Level: admin.LevelUse})
	if _, err := h.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
		t.Fatal(err)
	}
	b := &bridged{t: t}
	testutil.Eventually(t, 10*time.Second, func() bool {
		cc, sc := mem.Pipe(mem.Options{})
		go h.ServeConn(context.Background(), sc)
		s, err := session.NewClient(context.Background(), cc, session.Config{Auth: &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, "admin")}})
		if err != nil {
			return false
		}
		for i := range s.PeerSchema().Schema().Facets {
			if got := &s.PeerSchema().Schema().Facets[i]; got.Name == via+"/"+f.Name {
				b.s, b.f = s, got
				return true
			}
		}
		s.Close(status.GoingAway, "")
		return false
	}, "the hub lists %s/%s", via, f.Name)
	t.Cleanup(func() { b.s.Close(status.GoingAway, "") })
	return b
}

// method returns the ID of a method of the facet.
func (b *bridged) method(name string) uint64 {
	b.t.Helper()
	for _, s := range b.f.Services {
		for _, m := range s.Methods {
			if m.Name == name {
				return m.ID
			}
		}
	}
	b.t.Fatalf("no method %s", name)
	return 0
}

func (b *bridged) open(method string, in any) *session.ClientCall {
	b.t.Helper()
	cc, err := b.s.Call(context.Background(), b.f.ID, b.method(method), in, nil)
	if err != nil {
		b.t.Fatal(err)
	}
	return cc
}

// notify sends a notification.
func (b *bridged) notify(method string, in any) {
	b.t.Helper()
	if err := b.s.Notify(context.Background(), b.f.ID, b.method(method), in); err != nil {
		b.t.Fatal(err)
	}
}

// call makes a unary call and returns its output, or its error.
func (b *bridged) call(method string, in any) (any, error) {
	b.t.Helper()
	return b.open(method, in).Response(context.Background())
}

// items makes a call of a server stream and returns its items, and the error that ended it.
func (b *bridged) items(method string, in any) ([]any, error) {
	b.t.Helper()
	cc := b.open(method, in)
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

// failed returns the code and the message of a call's error.
func failed(t *testing.T, err error) (status.Code, string) {
	t.Helper()
	var e *session.Error
	if !errors.As(err, &e) {
		t.Fatalf("want an Error, got %v", err)
	}
	return e.Code, e.Message
}

// pin is the pin of a server's certificate.
func pin(s *httptest.Server) []byte {
	sum := sha256.Sum256(s.Certificate().RawSubjectPublicKeyInfo)
	return sum[:]
}

func bytesReader(b []byte) io.Reader { return bytes.NewReader(b) }

// canonicalJSON is a JSON text with its members in key order and no space.
func canonicalJSON(t *testing.T, text string) string {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("not JSON: %q", text)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// schemaDynamic is the type of an error's details.
var schemaDynamic = schema.Named(schema.TypeDynamic)
