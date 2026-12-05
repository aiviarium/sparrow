package client_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/web"
)

// testHub serves a hub with the Web Profile over plain HTTP, whose logins
// last life from each request.
func testHub(t *testing.T, life time.Duration) string {
	t.Helper()
	st, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	tk := &web.Tickets{Key: key, Audience: "test-edge"}
	h, err := hub.New(hub.Options{Store: st, Bootstrap: []hub.Credential{{Token: "admin-token", Principal: "user:admin"}},
		Authenticate: hub.TicketAuth(tk), ExpiryWarning: life / 4})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(time.Second) })
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	ws := "ws" + strings.TrimPrefix(srv.URL, "http") + "/sparrow/ws"
	auth := &web.StaticTokens{Tokens: []web.StaticToken{{Token: "user-token", Principal: "user:alice"}}, SessionLifetime: life}
	ws2, err := web.NewServer(web.ServerOptions{Tickets: tk, Auth: auth, Host: h, Endpoints: web.Endpoints{WebSocket: ws}})
	if err != nil {
		t.Fatal(err)
	}
	mux.Handle("/sparrow/ws", h.WebSocketHandler(func(*http.Request) bool { return true }))
	ws2.Mount(mux)
	return srv.URL
}

// A session outlives several sign-in lifetimes because the keeper refreshes
// it before each end.
func TestConnectKeepsSignInFresh(t *testing.T) {
	const life = 2 * time.Second
	base := testHub(t, life)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, err := client.Connect(ctx, client.Options{Base: base, Tokens: client.StaticToken("user-token"), Client: web.ClientInfo{Name: "test", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	select {
	case <-c.Session.Done():
		t.Fatalf("the session ended: %v", c.Session.Err())
	case <-time.After(3 * life):
	}
}

// A refused token is an auth error.
func TestConnectRefusedToken(t *testing.T) {
	base := testHub(t, time.Minute)
	_, err := client.Connect(context.Background(), client.Options{Base: base, Tokens: client.StaticToken("wrong"), Client: web.ClientInfo{Name: "test", Version: "1"}})
	if !client.IsAuth(err) {
		t.Fatalf("got %v, want an auth error", err)
	}
}
