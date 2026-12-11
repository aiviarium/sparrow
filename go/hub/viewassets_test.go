package hub

import (
	"context"
	"testing"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// assetFacet is a facet named name whose sparrow.assets names the manifest
// with the bytes manifest, and which has one method, ping; ann adds more
// annotations.
func assetFacet(name string, manifest []byte, ann map[string][]byte) *nd.Facet {
	b := nd.NewFacet(name, "1.0.0").Annotation(assets.Annotation, cbor.AppendBytes(nil, assets.Hash(manifest)))
	for k, v := range ann {
		b.Annotation(k, v)
	}
	b.Service("Svc").Method("ping", nd.Unit, nd.Unit, func(context.Context, *session.ServerCall) (any, error) { return nil, nil })
	return b.MustBuild()
}

// pingView is the derived main view of a facet with the method ping, and
// links to the views it authors.
func pingView(links ...string) *viewsiface.View {
	v := viewOfCmds(els(action("ping", 0)))
	for _, n := range links {
		v.Body = append(v.Body, viewsiface.El(viewsiface.ViewLink{Common: id("view-" + n), View: n}))
	}
	return v
}

// sparrow.views.serving.view_assets: the hub's views facet serves the views a
// facet brings as assets, in the namespace of its authored views, and says
// unavailable or internal where it cannot.
func TestViewAssets(t *testing.T) {
	t.Parallel()
	src := fileMap{}
	put := func(b []byte) []byte { src[string(assets.Hash(b))] = b; return b }
	manifestOf := func(es ...assets.Entry) []byte { return put(assets.Encode(&assets.Manifest{Assets: es})) }
	viewOf := func(title string) []byte {
		return mustEncodeView(&viewsiface.View{Title: title, Body: []viewsiface.Element{text(title)}})
	}
	entryOf := func(name, title string) assets.Entry {
		b := put(viewOf(title))
		return viewsiface.AssetEntry(name, b)
	}
	want := func(title string) *viewsiface.View {
		return &viewsiface.View{Title: title, Body: []viewsiface.Element{text(title)}}
	}

	authored, err := viewsiface.AuthoredAnnotation(map[string]*viewsiface.View{"detail": want("from the annotation")})
	if err != nil {
		t.Fatal(err)
	}
	// An entry whose bytes are not the size it names, and one whose bytes are not a View.
	wrongSize := entryOf("detail", "wrong size")
	wrongSize.Size++
	notAView := put([]byte("not a view"))
	badMedia := entryOf("detail", "wrong media type")
	badMedia.MediaType = "text/plain"

	late := assets.Encode(&assets.Manifest{Assets: []assets.Entry{entryOf("detail", "late")}}) // not in src yet
	f := newFixture(t, func(o *Options) { o.Assets = src })
	f.secret("acme-1", "cred-one")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Grants: policy(grant("user:alice", "acme", "use"), grant("user:alice", "acme.*", "use"))})
	_, err = dialInNode(t, f, "websocket", "acme", "cred-one",
		assetFacet("acme.notes", manifestOf(entryOf("", "main"), entryOf("detail", "detail")), nil),
		assetFacet("acme.mixed", manifestOf(entryOf("detail", "from the manifest"), entryOf("extra", "extra")),
			map[string][]byte{viewsiface.Annotation: authored}),
		assetFacet("acme.late", late, nil),
		assetFacet("acme.size", manifestOf(wrongSize), nil),
		assetFacet("acme.broken", manifestOf(viewsiface.AssetEntry("detail", notAView)), nil),
		assetFacet("acme.media", manifestOf(badMedia), nil),
		assetFacet("acme.invalid", put([]byte("not a manifest")), nil))
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	cli := f.client("websocket", aliceToken)
	for _, n := range []string{"acme.notes", "acme.mixed", "acme.late", "acme.size", "acme.broken", "acme.media", "acme.invalid"} {
		waitFacet(t, cli, n)
	}

	// Views by name, the main view among them.
	openView(t, cli, "acme.notes", "").wantView(want("main"))
	openView(t, cli, "acme.notes", "detail").wantView(want("detail"))
	openView(t, cli, "acme.notes", "other").wantEnd(status.NotFound)

	// One namespace: the annotation outranks the manifest for a name both give,
	// and the derived main view links to every name of either.
	openView(t, cli, "acme.mixed", "detail").wantView(want("from the annotation"))
	openView(t, cli, "acme.mixed", "extra").wantView(want("extra"))
	openView(t, cli, "acme.mixed", "").wantView(pingView("detail", "extra"))

	// What the hub cannot use: entries that are skipped, a manifest that is not
	// valid, and where it cannot get the bytes or they are not a View.
	openView(t, cli, "acme.media", "detail").wantEnd(status.NotFound)
	openView(t, cli, "acme.media", "").wantView(pingView())
	openView(t, cli, "acme.invalid", "detail").wantEnd(status.NotFound)
	openView(t, cli, "acme.invalid", "").wantView(pingView())
	openView(t, cli, "acme.size", "detail").wantEnd(status.Unavailable)
	openView(t, cli, "acme.broken", "detail").wantEnd(status.Internal)
	openView(t, cli, "acme.late", "detail").wantEnd(status.Unavailable)
	openView(t, cli, "acme.late", "").wantEnd(status.Unavailable)

	// Failures are not remembered: once the hub can get the manifest it serves the view.
	src[string(assets.Hash(late))] = late
	openView(t, cli, "acme.late", "detail").wantView(want("late"))
}

// sparrow.assets.reference.malformed_reference: the hub refuses a node's facet
// whose sparrow.assets is not a hash.
func TestNodeFacetMalformedAssetsReference(t *testing.T) {
	t.Parallel()
	f := acmeHub(t)
	for name, ann := range map[string][]byte{
		"text":        cbor.AppendText(nil, "a hash"),
		"short hash":  cbor.AppendBytes(nil, make([]byte, 32)),
		"wrong alg":   cbor.AppendBytes(nil, append([]byte{2}, make([]byte, 32)...)),
		"not a bytes": cbor.AppendUint(nil, 1),
	} {
		b := nd.NewFacet("acme.bad", "1.0.0").Annotation(assets.Annotation, ann)
		b.Service("Svc").Method("ping", nd.Unit, nd.Unit, func(context.Context, *session.ServerCall) (any, error) { return nil, nil })
		if _, err := dialInNode(t, f, "websocket", "acme", "cred-one", b.MustBuild()); err == nil {
			t.Errorf("%s: a facet with a malformed sparrow.assets was accepted", name)
		}
	}
	// A well-formed reference to assets the hub does not hold is accepted: the facet is listed.
	if _, err := dialInNode(t, f, "websocket", "acme", "cred-one", assetFacet("acme.fine", []byte("a manifest the hub lacks"), nil)); err != nil {
		t.Fatalf("a well-formed reference refused: %v", err)
	}
	waitFacet(t, f.client("websocket", aliceToken), "acme.fine")
}
