package gateway

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

func calcFacet() *nd.Facet {
	b := nd.NewFacet("calc", "1.0.0")
	pair := b.Struct("Pair", nd.Field("a", nd.Int), nd.Field("b", nd.Int))
	svc := b.Service("Calc")
	svc.Method("add", pair, nd.Int, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		s := in.(value.Struct)
		return s[0].(int64) + s[1].(int64), nil
	})
	svc.Method("count", nd.Uint, nd.Stream(nd.Uint), func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, _ := c.Input()
		for i := uint64(1); i <= in.(uint64); i++ {
			if err := c.Send(ctx, i); err != nil {
				return nil, err
			}
		}
		return nil, nil
	})
	svc.Method("secret", nd.Unit, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		return "hidden", nil
	})
	return b.MustBuild()
}

func setup(t *testing.T) string {
	t.Helper()
	st, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	tk := &web.Tickets{Key: key, Audience: "gw"}
	h, err := hub.New(hub.Options{Store: st, Bootstrap: []hub.Credential{{Token: "admin", Principal: "user:admin"}},
		Authenticate: hub.TicketAuth(tk), Anonymous: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(time.Second) })
	if err := h.Admin().SetSecret("calc-cred", []byte("s3cret")); err != nil {
		t.Fatal(err)
	}
	snap := h.Admin().Get()
	doc := snap.Config.Clone()
	doc.Nodes = map[string]*admin.NodeConfig{"calc": {Link: admin.DialIn("calc-cred")}}
	doc.Extensions = map[string][]byte{hub.PolicyExtension: hub.EncodeGrants([]hub.Grant{
		{Principal: "*", Facet: "calc", Level: hub.LevelUse},
	})}
	if _, err := h.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
		t.Fatal(err)
	}
	n := nd.New(nd.Options{ID: "calc", Auth: &wire.Auth{Scheme: "link", Credentials: cbor.AppendText(nil, "s3cret")}})
	if _, err := n.Add(context.Background(), calcFacet()); err != nil {
		t.Fatal(err)
	}
	cc, sc := mem.Pipe(mem.Options{})
	go h.ServeConn(context.Background(), sc)
	if err := n.Connect(context.Background(), cc, true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Close)
	auth := &web.StaticTokens{Tokens: []web.StaticToken{{Token: "alice", Principal: "user:alice"}}}
	g := New(Options{Hub: h, Auth: auth, Tickets: tk, Anonymous: true, AnonymousRate: 5})
	t.Cleanup(g.Close)
	mux := http.NewServeMux()
	mux.Handle(Path, g)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

func post(t *testing.T, url, token, body string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, string(b)
}

func TestGateway(t *testing.T) {
	base := setup(t)
	// The node's facets reach the hub's views asynchronously.
	deadline := time.Now().Add(5 * time.Second)
	var resp *http.Response
	var body string
	for {
		resp, body = post(t, base+Path+"calc/add", "alice", `{"a": 2, "b": 40}`)
		if resp.StatusCode != http.StatusNotFound || time.Now().After(deadline) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if resp.StatusCode != 200 || strings.TrimSpace(body) != "42" {
		t.Fatalf("add: %d %s", resp.StatusCode, body)
	}
	resp, body = post(t, base+Path+"calc/Calc.count", "", `3`)
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "application/x-ndjson" {
		t.Fatalf("count: %d %s", resp.StatusCode, body)
	}
	var got []int
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		var n int
		_ = json.Unmarshal(sc.Bytes(), &n)
		got = append(got, n)
	}
	if len(got) != 3 || got[2] != 3 {
		t.Fatalf("count lines %v", got)
	}
	resp, body = post(t, base+Path+"calc/add", "", `{"a": "x", "b": 1}`)
	if resp.StatusCode != 400 || !strings.Contains(body, "invalid_argument") {
		t.Fatalf("bad input: %d %s", resp.StatusCode, body)
	}
	resp, body = post(t, base+Path+"calc/add", "wrong", `{"a": 1, "b": 1}`)
	if resp.StatusCode != 401 {
		t.Fatalf("bad token: %d %s", resp.StatusCode, body)
	}
	resp, body = post(t, base+Path+"sparrow.hub.admin/get", "", ``)
	if resp.StatusCode != 404 {
		t.Fatalf("admin anonymously: %d %s", resp.StatusCode, body)
	}
	limited := false
	for i := 0; i < 10; i++ {
		if resp, _ = post(t, base+Path+"calc/add", "", `{"a": 1, "b": 1}`); resp.StatusCode == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("anonymous calls were not rate limited")
	}
}
