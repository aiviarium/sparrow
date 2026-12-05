package client_test

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/hub"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/wire"
)

// Join enrolls with a token, stores the credential, and the node dials in
// with it.
func TestJoinWithToken(t *testing.T) {
	st, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h, err := hub.New(hub.Options{Store: st, Bootstrap: []hub.Credential{{Token: "admin-token", Principal: "user:admin"}},
		Keys: true, Enroll: &hub.EnrollOptions{}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(time.Second) })
	srv := httptest.NewServer(h.WebSocketHandler(nil))
	t.Cleanup(srv.Close)
	ws := "ws" + strings.TrimPrefix(srv.URL, "http")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	adm := nd.New(nd.Options{Auth: &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, "admin-token")}})
	if err := adm.Dial(ctx, ws, nd.DialOptions{}); err != nil {
		t.Fatal(err)
	}
	defer adm.Close()
	out, err := adm.Call(ctx, hub.EnrollFacetName, "mintToken", value.Struct{0: "printer"})
	if err != nil {
		t.Fatal(err)
	}
	link, err := client.ParseNodeLink((&client.NodeLink{URL: ws, ID: "printer", Enroll: out.(value.Struct)[0].(string)}).String())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	key, cred := client.DefaultJoinPaths(dir, "printer")
	j := &client.Join{Link: link, KeyPath: key, CredentialPath: cred}
	auth, err := j.Auth(ctx)
	if err != nil {
		t.Fatal(err)
	}
	n := nd.New(nd.Options{Auth: auth})
	if err := n.Dial(ctx, ws, link.DialOptions()); err != nil {
		t.Fatalf("dial in: %v", err)
	}
	n.Close()
	// The second start reads the stored credential.
	j2 := &client.Join{Link: &client.NodeLink{URL: "ws://unreachable.invalid", ID: "printer"}, KeyPath: filepath.Join(dir, "key"), CredentialPath: cred}
	if _, err := j2.Credential(ctx); err != nil {
		t.Fatal(err)
	}
}
