package hub

import (
	"context"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/keyauth"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

func enrollFixture(t *testing.T) *fixture {
	return newFixture(t, func(o *Options) {
		o.Keys = true
		o.Enroll = &EnrollOptions{}
	})
}

func keyClient(t *testing.T, f *fixture, k *keyauth.Key) *nd.Node {
	t.Helper()
	n := nd.New(nd.Options{Auth: k.Auth("", time.Now()), Logger: testLogger(t), Session: fastSession(nil)})
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := n.Dial(ctx, f.wsURL, nd.DialOptions{}); err != nil {
		t.Fatalf("key client dial: %v", err)
	}
	f.onCleanup(n.Close)
	return n
}

func recvUpdate(t *testing.T, c *session.ClientCall) value.Struct {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	v, err := c.Recv(ctx)
	if err != nil {
		t.Fatalf("recv: %v", err)
	}
	return v.(value.Struct)
}

// A key client asks to enroll, an administrator adopts it, and the client
// dials in as the node with the credential it got.
func TestEnrollAdopt(t *testing.T) {
	f := enrollFixture(t)
	k, _ := keyauth.Generate()
	n := keyClient(t, f, k)
	ctx := tctx(t)
	c, err := n.Open(ctx, EnrollFacetName, "request", value.Struct{0: "svc-a", 3: "test service"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if u := recvUpdate(t, c); u[0] != EnrollPending {
		t.Fatalf("first update %v, want pending", u)
	}
	adm := f.client("websocket", adminToken)
	list, err := adm.Call(ctx, EnrollFacetName, "list", nil)
	if err != nil {
		t.Fatal(err)
	}
	l := list.([]any)
	if len(l) != 1 || l[0].(value.Struct)[0] != k.Fingerprint() {
		t.Fatalf("list = %v", l)
	}
	if _, err := adm.Call(ctx, EnrollFacetName, "adopt", value.Struct{0: k.Fingerprint()}); err != nil {
		t.Fatal(err)
	}
	u := recvUpdate(t, c)
	cred, _ := u[2].(string)
	if u[0] != EnrollApproved || u[1] != "svc-a" || cred == "" {
		t.Fatalf("update %v, want approved with a credential", u)
	}
	if nc := f.h.Admin().Get().Config.Nodes["svc-a"]; nc == nil {
		t.Fatal("svc-a is not in the document")
	}
	node := nd.New(nd.Options{Auth: linkAuth(cred), Logger: testLogger(t), Session: fastSession(nil)})
	dctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := node.Dial(dctx, f.wsURL, nd.DialOptions{}); err != nil {
		t.Fatalf("dial in as svc-a: %v", err)
	}
	node.Close()

	// Asking again answers approved at once.
	c2, err := n.Open(ctx, EnrollFacetName, "request", value.Struct{0: "svc-a"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if u := recvUpdate(t, c2); u[0] != EnrollApproved || u[2] != cred {
		t.Fatalf("second request %v", u)
	}
}

// An enrollment token adopts at once, within its node prefix.
func TestEnrollToken(t *testing.T) {
	f := enrollFixture(t)
	ctx := tctx(t)
	adm := f.client("websocket", adminToken)
	out, err := adm.Call(ctx, EnrollFacetName, "mintToken", value.Struct{0: "ci-", 2: uint64(1)})
	if err != nil {
		t.Fatal(err)
	}
	tok := out.(value.Struct)[0].(string)

	k, _ := keyauth.Generate()
	n := keyClient(t, f, k)
	c, err := n.Open(ctx, EnrollFacetName, "request", value.Struct{0: "web-1", 2: tok}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if u := recvUpdate(t, c); u[0] != EnrollRejected {
		t.Fatalf("outside the prefix: %v", u)
	}
	c, err = n.Open(ctx, EnrollFacetName, "request", value.Struct{0: "ci-1", 2: tok}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if u := recvUpdate(t, c); u[0] != EnrollApproved || u[2] == nil {
		t.Fatalf("with the token: %v", u)
	}
	k2, _ := keyauth.Generate()
	n2 := keyClient(t, f, k2)
	c, err = n2.Open(ctx, EnrollFacetName, "request", value.Struct{0: "ci-2", 2: tok}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if u := recvUpdate(t, c); u[0] != EnrollRejected {
		t.Fatalf("a used-up token: %v", u)
	}
}

// Key clients may only call request; a replayed credential is refused.
func TestKeyAuthLimits(t *testing.T) {
	f := enrollFixture(t)
	ctx := tctx(t)
	k, _ := keyauth.Generate()
	n := keyClient(t, f, k)
	if _, err := n.Call(ctx, EnrollFacetName, "list", nil); err == nil {
		t.Fatal("a key client listed requests")
	}
	auth := k.Auth("", time.Now())
	a := nd.New(nd.Options{Auth: auth, Logger: testLogger(t), Session: fastSession(nil)})
	if err := a.Dial(ctx, f.wsURL, nd.DialOptions{}); err != nil {
		t.Fatal(err)
	}
	a.Close()
	b := nd.New(nd.Options{Auth: auth, Logger: testLogger(t), Session: fastSession(nil)})
	err := b.Dial(ctx, f.wsURL, nd.DialOptions{})
	if err == nil {
		b.Close()
		t.Fatal("a replayed key credential was accepted")
	}
	if session.Code(err) != status.Unauthenticated {
		t.Logf("replay refused with %v", err)
	}
}
