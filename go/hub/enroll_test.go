package hub

import (
	"context"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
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

// A slice's controller mints a token for its own scope; a node that redeems
// it is added to the slice's document, after the controller's pending commit
// has ended, and dials in with the credential it got. A commit on the
// revision before fails with aborted.
func TestEnrollSliceToken(t *testing.T) {
	f := enrollFixture(t)
	ctx := tctx(t)
	ck, _ := keyauth.Generate()
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope),
		Grants: policy(grant(ck.Principal(), sliceFacetName("rookery"), "manage"))})
	ac, cn := controller(t, f, ck, "rookery")
	waitFacet(t, cn, EnrollFacetName)

	// Only for a slice it controls, and only inside its scope.
	_, err := cn.Call(ctx, EnrollFacetName, "mintToken", value.Struct{0: "host.1"})
	mustCode(t, err, status.PermissionDenied)
	_, err = cn.Call(ctx, EnrollFacetName, "mintToken", value.Struct{0: "magpie.1", 4: "rookery"})
	mustCode(t, err, status.InvalidArgument)
	_, err = cn.Call(ctx, EnrollFacetName, "mintToken", value.Struct{0: "host", 4: "rookery"})
	mustCode(t, err, status.InvalidArgument)
	_, err = cn.Call(ctx, EnrollFacetName, "mintToken", value.Struct{0: "host.1", 4: "other"})
	mustCode(t, err, status.NotFound)
	out, err := cn.Call(ctx, EnrollFacetName, "mintToken", value.Struct{0: "host.1", 4: "rookery"})
	if err != nil {
		t.Fatal(err)
	}
	tok := out.(value.Struct)[0].(string)

	// Another key client sees the facet but may not mint.
	hk, _ := keyauth.Generate()
	hn := keyClient(t, f, hk)
	_, err = hn.Call(ctx, EnrollFacetName, "mintToken", value.Struct{0: "host.2", 4: "rookery"})
	mustCode(t, err, status.PermissionDenied)

	if err := ac.SetSecret(ctx, "rookery-link", []byte("rookery-cred")); err != nil {
		t.Fatal(err)
	}
	pending := sliceCommit(t, ac, &admin.Config{Nodes: nodesOf("rookery", "rookery-link")}, 60_000)
	c, err := hn.Open(ctx, EnrollFacetName, "request", value.Struct{0: "host.1", 2: tok}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan value.Struct, 1)
	go func() {
		v, err := c.Recv(ctx)
		if err == nil {
			got <- v.(value.Struct)
		}
	}()
	select {
	case u := <-got:
		t.Fatalf("answered %v while the slice's commit was pending", u)
	case <-time.After(300 * time.Millisecond):
	}
	if err := ac.Confirm(ctx, pending); err != nil {
		t.Fatal(err)
	}
	var u value.Struct
	select {
	case u = <-got:
	case <-time.After(10 * time.Second):
		t.Fatal("no answer after the commit was confirmed")
	}
	cred, _ := u[2].(string)
	if u[0] != EnrollApproved || u[1] != "host.1" || cred == "" {
		t.Fatalf("update %v, want approved with a credential", u)
	}
	snap, err := ac.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	n := snap.Config.Nodes["host.1"]
	if snap.Revision <= pending || snap.State != admin.Confirmed || n == nil || n.CredentialName() != secretFor(hk.Fingerprint()) || snap.Config.Nodes["rookery"] == nil {
		t.Fatalf("slice document %+v at %d", snap.Config.Nodes, snap.Revision)
	}
	if f.h.Admin().Get().Config.Nodes["host.1"] != nil {
		t.Fatal("the node went into the hub's document")
	}
	_, err = ac.Commit(ctx, pending, &admin.Config{Nodes: nodesOf("rookery", "rookery-link")}, 0)
	mustCode(t, err, status.Aborted)
	node := nd.New(nd.Options{Auth: linkAuth(cred), Logger: testLogger(t), Session: fastSession(nil)})
	dctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := node.Dial(dctx, f.wsURL, nd.DialOptions{}); err != nil {
		t.Fatalf("dial in as host.1: %v", err)
	}
	node.Close()

	// Asking again answers the same credential from the slice's secrets.
	c2, err := hn.Open(ctx, EnrollFacetName, "request", value.Struct{0: "host.1"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if u := recvUpdate(t, c2); u[0] != EnrollApproved || u[2] != cred {
		t.Fatalf("second request %v", u)
	}
}
