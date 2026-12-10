package hub

import (
	"bytes"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/status"
)

// peerOffice peers two hubs: the upstream fixture's hub, whose own store holds
// the files of its acme.notes and which lets node:hub-b use that facet, and a
// hub that dials it and imports its facets as hub-a/<name>. It returns both,
// once the importing hub lists hub-a/acme.notes.
func peerOffice(t *testing.T, tune func(files fileMap)) (a, b *fixture, files fileMap) {
	t.Helper()
	files = fileMap{}
	u := newUpstreamSetup(t, func(o *Options) { o.Assets = files }, false, func(u *upstream) {
		u.files = files
		notesSetup(u)
	})
	if tune != nil {
		tune(files)
	}
	a = u.f
	a.secret("from-b", "b-to-a")
	a.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1"), "hub-b": peerDialIn("from-b")},
		Grants: policy(grant("node:hub-b", "acme.notes", "use"))})
	b = newFixture(t, func(o *Options) {
		o.Web = true
		o.DialLinger = 10 * time.Millisecond // the dial's close is what a test waits for
	})
	b.secret("to-a", "b-to-a")
	b.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"hub-a": peerDial(a, "to-a")},
		Grants: policy(grant("user:alice", "hub-a/*", "use"))})
	waitNode(t, b.h, "hub-a", true)
	waitFacet(t, b.client("websocket", aliceToken), "hub-a/acme.notes")
	return a, b, files
}

// TestPeerAssets: a web client of the importing hub loads the assets of a
// facet it imports over a peer link, which the hub gets from the other hub over
// the link, and no asset the other hub's facets do not reach.
func TestPeerAssets(t *testing.T) {
	t.Parallel()
	_, b, _ := peerOffice(t, nil)
	got, err := listedAssets(t, mountingWeb(t, b), "acme.icons")
	if err != nil || len(got) != 1 || !bytes.Equal(got[0], notesIcon) {
		t.Fatalf("assets: %q %v", got, err)
	}
	if got, err := listedAssets(t, mountingWeb(t, b), "sparrow.view"); err != nil || len(got) != 2 {
		t.Fatalf("view assets: %q %v", got, err)
	}
	if b, ok := b.h.Assets().Open(tctx(t), assets.Hash([]byte("a hash no facet reaches"))); ok {
		t.Fatalf("served an unreached asset: %q", b)
	}
}

// TestPeerAssetsTampered: a peer that holds other bytes than the hash names
// gives nothing, and the hub says it cannot serve the asset.
func TestPeerAssetsTampered(t *testing.T) {
	t.Parallel()
	_, b, _ := peerOffice(t, func(files fileMap) { files[string(assets.Hash(notesIcon))] = []byte("<svg onload='evil()'/>") })
	if got, err := listedAssets(t, mountingWeb(t, b), "acme.icons"); err == nil || len(got) != 0 {
		t.Fatalf("tampered bytes served: %q %v", got, err)
	}
	if got, ok := b.h.Assets().Open(tctx(t), assets.Hash(notesIcon)); ok {
		t.Fatalf("Open served %q", got)
	}
}

// TestPeerAssetsFacet: the facet the importing hub asks, sparrow.web.assets, is
// listed on the peer link and on no client's session, and answers by what the
// peer sees: the bytes of an asset of acme.notes, not found for one no facet
// of the peer reaches, though the hub holds it.
func TestPeerAssetsFacet(t *testing.T) {
	t.Parallel()
	secret := []byte("held, and reached by no facet")
	a, b, files := peerOffice(t, nil)
	files[string(assets.Hash(secret))] = secret
	if a.client("websocket", aliceToken).Session().PeerFacet(assets.FacetName) != nil {
		t.Fatal("a client's session lists the asset facet")
	}
	l := b.h.nodes["hub-a"].link
	if l == nil || l.sess.PeerFacet(assets.FacetName) == nil {
		t.Fatal("the peer link does not list the asset facet")
	}
	ctx := tctx(t)
	if got, err := fetchOverLink(ctx, l, assets.Hash(notesIcon)); err != nil || !bytes.Equal(got, notesIcon) {
		t.Fatalf("icon: %q %v", got, err)
	}
	if _, err := fetchOverLink(ctx, l, assets.Hash(secret)); err == nil {
		t.Fatal("an asset no facet reaches was served")
	} else {
		mustCode(t, err, status.NotFound)
	}
	if _, err := fetchOverLink(ctx, l, assets.Hash([]byte("a hash the hub does not hold"))); err == nil {
		t.Fatal("an unknown asset was served")
	} else {
		mustCode(t, err, status.NotFound)
	}
}
