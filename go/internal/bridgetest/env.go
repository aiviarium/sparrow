// Package bridgetest is a hub for the tests of bridges: it serves the
// parcels facet, or the facet of a node the test adds, and the hub's hosted
// protocols over HTTPS and HTTP/2, to alice by her bearer token and, where
// it lets them, to no one.
package bridgetest

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge/grpchost"
	"github.com/aiviarium/sparrow/go/bridge/host"
	"github.com/aiviarium/sparrow/go/bridge/httphost"
	"github.com/aiviarium/sparrow/go/bridge/jsonrpchost"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/internal/parcels"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// Env is a hub with a node, whose hosted protocols are served by
// a test server. Alice, with the token "alice" or "alice-1" to "alice-8", may
// call the facet; Bob, with "bob", may not.
type Env struct {
	Hub *hub.Hub
	// URL is the server's address, Client the client that trusts it, and Pin
	// the SPKI hash of its certificate.
	URL    string
	Client *http.Client
	Pin    []byte
	// Host is the hosted protocols' host.
	Host *host.Host
	// Mux holds the hosted protocols, which Server serves.
	Mux    *http.ServeMux
	Server *httptest.Server
	// Node is the name of the node, which is also its facet's.
	Node string
}

// New returns an Env that hosts the protocols, and whose node's `watchParcel`
// calls ended when a watch of parcels.SlowID ends.
func New(t *testing.T, protocols []admin.Protocol, anonymous bool, ended func()) *Env {
	t.Helper()
	return NewServing(t, protocols, anonymous, parcels.Name, func(ctx context.Context, n *nd.Node) error {
		_, err := n.Add(ctx, parcels.FacetWith(ended))
		return err
	})
}

// NewServing is New for the node of that name, whose facets add puts on it.
func NewServing(t *testing.T, protocols []admin.Protocol, anonymous bool, node string, add func(context.Context, *nd.Node) error) *Env {
	t.Helper()
	st, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	tickets := &web.Tickets{Key: key, Audience: "test"}
	h, err := hub.New(hub.Options{Store: st, Bootstrap: []hub.Credential{{Token: "admin", Principal: "user:admin"}},
		Authenticate: hub.TicketAuth(tickets), Anonymous: anonymous, Web: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(time.Second) })
	snap := h.Admin().Get()
	doc := snap.Config.Clone()
	doc.Host = &admin.Hosting{Protocols: protocols}
	if err := h.Admin().SetSecret("parcels-cred", []byte("parcels-secret")); err != nil {
		t.Fatal(err)
	}
	doc.Nodes = map[string]*admin.NodeConfig{node: {Link: admin.DialIn("parcels-cred")}}
	doc.Grants = append(doc.Grants, admin.Grant{Principal: "user:alice", Target: node, Level: admin.LevelUse})
	if _, err := h.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
		t.Fatal(err)
	}
	n := nd.New(nd.Options{ID: node, Auth: &wire.Auth{Scheme: "link", Credentials: cbor.AppendText(nil, "parcels-secret")}})
	if err := add(context.Background(), n); err != nil {
		t.Fatal(err)
	}
	cc, sc := mem.Pipe(mem.Options{})
	go h.ServeConn(context.Background(), sc)
	if err := n.Connect(context.Background(), cc, true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Close)

	// Alice has a token for each bridge that signs in as her: a hub keeps the
	// secrets of its links apart.
	tokens := []web.StaticToken{{Token: "alice", Principal: "user:alice"}, {Token: "bob", Principal: "user:bob"}}
	for i := 1; i <= 8; i++ {
		tokens = append(tokens, web.StaticToken{Token: "alice-" + strconv.Itoa(i), Principal: "user:alice"})
	}
	auth := &web.StaticTokens{Tokens: tokens}
	hosted := host.New(host.Options{Hub: h, Auth: auth, Tickets: tickets, Anonymous: anonymous})
	t.Cleanup(hosted.Close)
	mux := http.NewServeMux()
	httphost.New(hosted).Mount(mux)
	jsonrpchost.New(hosted, nil).Mount(mux)
	grpchost.New(hosted).Mount(mux)
	srv := httptest.NewUnstartedServer(mux)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)
	sum := sha256.Sum256(srv.Certificate().RawSubjectPublicKeyInfo)
	e := &Env{Hub: h, URL: srv.URL, Client: srv.Client(), Pin: sum[:], Host: hosted, Mux: mux, Server: srv, Node: node}
	e.Listed(t)
	return e
}

// Listed waits until the hub lists the node's facet to alice, as its link
// settles.
func (e *Env) Listed(t *testing.T) {
	t.Helper()
	testutil.Eventually(t, 10*time.Second, func() bool {
		r := httptest.NewRequest("POST", "/", nil)
		r.Header.Set("Authorization", "Bearer alice")
		s, release, err := e.Host.Session(context.Background(), httptest.NewRecorder(), r)
		if err != nil {
			return false
		}
		defer release()
		if s.PeerSchema() == nil {
			return false
		}
		for _, f := range s.PeerSchema().Schema().Facets {
			if f.Name == e.Node {
				return true
			}
		}
		return false
	}, "the hub lists the node's facet")
}
