package hub

import (
	"testing"

	"github.com/aiviarium/sparrow/go/admin"
)

// TestNoFacetOne: the hub publishes no facet 1 (sparrow.web has none).
func TestNoFacetOne(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	f.secret("acme-1", "cred-one")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")}, Grants: policy(grant("user:bob", "acme", "use"))})
	cli := f.client("websocket", bobToken)
	if fc := cli.Session().PeerFacet("sparrow.web"); fc != nil {
		t.Fatalf("the hub lists facet 1: %+v", fc)
	}
}
