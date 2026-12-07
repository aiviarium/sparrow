package hub

import (
	"context"
	"testing"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/web"
)

func webMap(kv ...any) []byte {
	b := cbor.AppendMapHead(nil, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		b = cbor.AppendRaw(cbor.AppendText(b, kv[i].(string)), kv[i+1].([]byte))
	}
	return b
}

// TestNoFacetOne: the hub publishes no facet 1, the ref.web annotations
// stay at the top level of every schema, and a node's facet with a
// malformed sparrow.assets reference is refused
// (sparrow.assets.reference.malformed_reference).
func TestNoFacetOne(t *testing.T) {
	t.Parallel()
	f := newFixture(t, func(o *Options) { o.Web = true })
	f.secret("acme-1", "cred-one")
	ext := map[string][]byte{}
	ext[WebExtension] = webMap(web.AnnApply, cbor.AppendText(nil, "reload"), "web.layout", cbor.AppendText(nil, "wide"))
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")}, Extensions: ext, Grants: policy(grant("user:bob", "acme", "use"))})
	cli := f.client("websocket", bobToken)
	if fc := cli.Session().PeerFacet("sparrow.web"); fc != nil {
		t.Fatalf("the hub lists facet 1: %+v", fc)
	}
	anns := cli.Session().PeerSchema().Schema().Annotations
	if s, _ := cbor.NewDecoder(anns[web.AnnApply]).Text(); s != "reload" {
		t.Fatalf("top-level annotations %v", anns)
	}
	// A facet whose sparrow.assets is not a byte string holding a hash is
	// refused with GoAway(invalid_argument).
	b := nd.NewFacet("acme", "1.0.0").Annotation(web.AnnAssets, cbor.AppendText(nil, "not a hash"))
	b.Service("A").Method("ping", nd.Unit, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) { return "pong", nil })
	_, err := dialInNode(t, f, "websocket", "acme", "cred-one", b.MustBuild())
	mustCode(t, err, status.InvalidArgument)
	// A facet with a reserved ID is ignored: its checks are skipped, so a
	// malformed sparrow.assets reference there is not refused
	// (schema.ids.unknown_reserved_facets).
	reserved := nd.NewFacet("acme", "1.0.0").ID(1).Annotation(web.AnnAssets, cbor.AppendText(nil, "not a hash"))
	reserved.Service("A").Method("ping", nd.Unit, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) { return "pong", nil })
	if _, err := dialInNode(t, f, "websocket", "acme", "cred-one", reserved.MustBuild()); err != nil {
		t.Fatalf("a reserved facet was not ignored: %v", err)
	}
	// ref.web with invalid contents is a validation problem.
	c, _ := f.adminClient("websocket")
	snap, _ := c.Get(tctx(t))
	bad := &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Extensions: map[string][]byte{WebExtension: webMap(web.AnnApply, cbor.AppendText(nil, "now"))}}
	if ps, err := c.Validate(tctx(t), snap.Revision, bad); err != nil || len(ps) != 1 || ps[0].Path[1] != WebExtension {
		t.Fatalf("problems %v %v", ps, err)
	}
}

// TestWebExtensionNeedsWeb: without the Web Profile, ref.web is not
// supported.
func TestWebExtensionNeedsWeb(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	c, _ := f.adminClient("websocket")
	snap, _ := c.Get(tctx(t))
	cfg := &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Extensions: map[string][]byte{WebExtension: webMap(web.AnnApply, cbor.AppendText(nil, "hot"))}}
	if ps, err := c.Validate(tctx(t), snap.Revision, cfg); err != nil || len(ps) != 1 {
		t.Fatalf("problems %v %v", ps, err)
	}
}
