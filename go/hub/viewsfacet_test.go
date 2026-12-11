package hub

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/viewsiface"
	"github.com/aiviarium/sparrow/go/wire"
)

// viewWatch is a client's open of a view: the views it receives in order,
// and how the call ends.
type viewWatch struct {
	t     *testing.T
	views chan *viewsiface.View
	end   chan status.Code
}

// openView opens the view of a facet on the hub's views facet. A facet
// left empty is left out of the request.
func openView(t *testing.T, cli *nd.Node, facet, view string) *viewWatch {
	t.Helper()
	id := waitFacet(t, cli, viewsiface.FacetName)
	req := cbor.AppendArrayHead(nil, 0)
	if facet != "" {
		req = cbor.AppendText(cbor.AppendText(cbor.AppendArrayHead(nil, 2), facet), view)
	}
	ctx, cancel := context.WithCancel(tctx(t))
	t.Cleanup(cancel)
	cc, err := cli.Session().OpenRaw(ctx, session.RawRequest{FacetID: id, MethodID: viewsiface.MethodOpen, Input: req}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w := &viewWatch{t: t, views: make(chan *viewsiface.View, 64), end: make(chan status.Code, 1)}
	go func() {
		for {
			m, err := cc.RecvRaw(ctx)
			if err != nil {
				return
			}
			switch x := m.Message.(type) {
			case *wire.Item:
				v, err := viewsiface.Decode(x.Value)
				if err != nil {
					t.Errorf("view: %v", err)
					return
				}
				w.views <- v
			case *wire.Error:
				w.end <- status.Code(x.Status)
				return
			default:
				w.end <- status.OK
				return
			}
		}
	}()
	return w
}

func (w *viewWatch) next() *viewsiface.View {
	w.t.Helper()
	select {
	case v := <-w.views:
		return v
	case code := <-w.end:
		w.t.Fatalf("the call ended with %v, want a view", code)
	case <-time.After(15 * time.Second):
		w.t.Fatal("no view")
	}
	return nil
}

func (w *viewWatch) wantView(want *viewsiface.View) {
	w.t.Helper()
	if got := w.next(); !reflect.DeepEqual(got, want) {
		w.t.Fatalf("view\n%+v\nwant\n%+v", got, want)
	}
}

func (w *viewWatch) wantEnd(want status.Code) {
	w.t.Helper()
	select {
	case got := <-w.end:
		if got != want {
			w.t.Fatalf("the call ended with %v, want %v", got, want)
		}
	case v := <-w.views:
		w.t.Fatalf("view %+v, want the call to end with %v", v, want)
	case <-time.After(15 * time.Second):
		w.t.Fatalf("the call did not end, want %v", want)
	}
}

func body(els ...viewsiface.Element) *viewsiface.View { return &viewsiface.View{Body: els} }

func show(m uint64) viewsiface.Element {
	return viewsiface.Element{Tag: viewsiface.ElementShow, Show: viewsiface.Show{Call: &viewsiface.Call{Method: m}}}
}

func form(tag, m uint64) viewsiface.Element {
	a := viewsiface.Action{Call: viewsiface.Call{Method: m}}
	if tag == viewsiface.ElementForm {
		return viewsiface.Element{Tag: tag, Form: viewsiface.Form{Action: a}}
	}
	return viewsiface.Element{Tag: tag, Action: a}
}

func text(s string) viewsiface.Element {
	return viewsiface.Element{Tag: viewsiface.ElementText, Text: s}
}

var manageHint = cbor.AppendText(nil, "manage")

// casesFacet is acme.cases with methods 0 list (idempotent, nothing to fill:
// shown), 1 find (a required field: a form), 2 clear (an action), 3 purge
// (an action, for managers only), and the facet's own annotations.
func casesFacet(version string, extra func(*nd.FacetBuilder)) *nd.Facet {
	b := nd.NewFacet("acme.cases", version)
	svc := b.Service("Cases")
	noop := func(context.Context, *session.ServerCall) (any, error) { return nil, nil }
	svc.Method("list", nd.Unit, nd.List(nd.String), func(context.Context, *session.ServerCall) (any, error) { return []any{}, nil }, nd.Idempotent())
	svc.Method("find", b.Struct("Find", nd.Field("id", nd.String)), nd.Unit, noop)
	svc.Method("clear", nd.Unit, nd.Unit, noop)
	svc.Method("purge", nd.Unit, nd.Unit, noop, nd.Annotate("sparrow.level", manageHint))
	if extra != nil {
		extra(b)
	}
	return b.MustBuild()
}

// viewsHub is a hub whose node acme publishes facet and where alice may use
// everything of acme.
func viewsHub(t *testing.T, facet *nd.Facet) (*fixture, *nd.Node) {
	t.Helper()
	f := acmeHub(t)
	n, err := dialInNode(t, f, "websocket", "acme", "cred-one", facet)
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	return f, n
}

// sparrow.views.serving.hub_facet.views_facet, which_view, and
// sparrow.views.derived: a caller with use gets the derived main view of a
// facet, without the method for managers, and with it once the caller's
// level rises.
func TestViewsDerivedAndLevel(t *testing.T) {
	t.Parallel()
	f, _ := viewsHub(t, casesFacet("1.0.0", nil))
	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "acme.cases")
	w := openView(t, cli, "acme.cases", "")
	w.wantView(body(show(0), form(viewsiface.ElementForm, 1), form(viewsiface.ElementAction, 2)))

	// The hub's own facets have views too: sparrow.nodes' one method is a
	// stream, drawn as a button.
	nodes := openView(t, cli, "sparrow.nodes", "")
	nodes.wantView(body(form(viewsiface.ElementAction, 0)))

	// alice's level on acme.* rises to manage: the view is sent again, whole.
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Grants: policy(grant("user:alice", "acme", "use"), grant("user:alice", "acme.*", "manage"))})
	w.wantView(body(show(0), form(viewsiface.ElementForm, 1), form(viewsiface.ElementAction, 2), form(viewsiface.ElementAction, 3)))
}

// sparrow.views.serving.authored_served: an authored view is served for the
// caller, without the command for managers until its level rises, and with
// the methods it names nowhere in its rest.
func TestViewsAuthoredServed(t *testing.T) {
	t.Parallel()
	main, err := viewsiface.AuthoredAnnotation(map[string]*viewsiface.View{
		"": {Rest: "More", Body: []viewsiface.Element{form(viewsiface.ElementAction, 3), show(0)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	f, _ := viewsHub(t, casesFacet("1.0.0", func(b *nd.FacetBuilder) { b.Annotation(viewsiface.Annotation, main) }))
	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "acme.cases")
	rest := viewsiface.Element{Tag: viewsiface.ElementSection, Section: viewsiface.Section{Title: "More", Collapsed: true,
		Body: []viewsiface.Element{form(viewsiface.ElementForm, 1), form(viewsiface.ElementAction, 2)}}}
	w := openView(t, cli, "acme.cases", "")
	w.wantView(&viewsiface.View{Rest: "More", Body: []viewsiface.Element{show(0), rest}})
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Grants: policy(grant("user:alice", "acme", "use"), grant("user:alice", "acme.*", "manage"))})
	w.wantView(&viewsiface.View{Rest: "More", Body: []viewsiface.Element{form(viewsiface.ElementAction, 3), show(0), rest}})
}

// sparrow.views.serving.hub_facet.which_view, annotation.provider_not_served
// and malformed_annotation: authored views by name, a derived main view with
// links to them, and no authored views for a facet that names a provider or
// whose annotation is malformed.
func TestViewsAuthored(t *testing.T) {
	t.Parallel()
	authored, err := viewsiface.AuthoredAnnotation(map[string]*viewsiface.View{
		"":       {Title: "Cases", Body: []viewsiface.Element{text("authored main")}},
		"detail": {Title: "Detail", Input: schema.TypeString, Body: []viewsiface.Element{text("authored detail")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	onlyDetail, _ := viewsiface.AuthoredAnnotation(map[string]*viewsiface.View{"detail": {Body: []viewsiface.Element{text("authored detail")}}})
	annotated := func(name string, ann []byte) *nd.Facet {
		b := nd.NewFacet(name, "1.0.0").Annotation(viewsiface.Annotation, ann)
		b.Service("Svc").Method("ping", nd.Unit, nd.Unit, func(context.Context, *session.ServerCall) (any, error) { return nil, nil })
		return b.MustBuild()
	}
	f := acmeHub(t)
	_, err = dialInNode(t, f, "websocket", "acme", "cred-one",
		annotated("acme", authored), annotated("acme.linked", onlyDetail),
		annotated("acme.docs", cbor.AppendText(nil, "acme.docs.views")), annotated("acme.broken", cbor.AppendUint(nil, 7)))
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	cli := f.client("websocket", aliceToken)
	for _, n := range []string{"acme", "acme.linked", "acme.docs", "acme.broken"} {
		waitFacet(t, cli, n)
	}
	openView(t, cli, "acme", "").wantView(&viewsiface.View{Title: "Cases", Body: []viewsiface.Element{text("authored main")}})
	openView(t, cli, "acme", "detail").wantView(&viewsiface.View{Title: "Detail", Input: schema.TypeString, Body: []viewsiface.Element{text("authored detail")}})
	openView(t, cli, "acme", "other").wantEnd(status.NotFound)
	link := viewsiface.Element{Tag: viewsiface.ElementLink, Link: viewsiface.ViewLink{View: "detail"}}
	openView(t, cli, "acme.linked", "").wantView(body(link, form(viewsiface.ElementAction, 0)))
	openView(t, cli, "acme.linked", "detail").wantView(body(text("authored detail")))
	openView(t, cli, "acme.docs", "").wantView(body(form(viewsiface.ElementAction, 0)))
	openView(t, cli, "acme.docs", "detail").wantEnd(status.NotFound)
	openView(t, cli, "acme.broken", "").wantView(body(form(viewsiface.ElementAction, 0)))
}

// sparrow.views.serving.hub_facet.facet_required and own_views_elsewhere: a
// request without a facet, with one the caller's schema doesn't list, and
// with one that implements sparrow.views.
func TestViewsOpenErrors(t *testing.T) {
	t.Parallel()
	f, _ := viewsHub(t, casesFacet("1.0.0", nil))
	bob := f.client("websocket", bobToken) // no grant on acme.cases
	openView(t, bob, "", "").wantEnd(status.InvalidArgument)
	openView(t, bob, "acme.cases", "").wantEnd(status.NotFound)
	openView(t, bob, "acme.nothing", "").wantEnd(status.NotFound)
	openView(t, bob, viewsiface.FacetName, "").wantEnd(status.FailedPrecondition)
}

// sparrow.views.serving.hub_facet.changed_views and after_ack: a facet's new
// definition changes the view only after the caller acknowledged the schema
// update that brought it, and the call ends when the facet leaves the
// caller's schema.
func TestViewsFollowTheSchema(t *testing.T) {
	t.Parallel()
	f, n := viewsHub(t, casesFacet("1.0.0", nil))
	held, release := make(chan struct{}, 1), make(chan struct{})
	cli := f.client("websocket", aliceToken, func(o *nd.Options) {
		o.Session = func(c *session.Config) {
			c.OnPeerSchemaUpdate = func(ctx context.Context, s *session.Session, u *session.PeerSchemaUpdate) error {
				for _, op := range u.Delta {
					if op.Op == schema.OpPut && op.Facet.Name == "acme.cases" && op.Facet.Version == "1.1.0" {
						held <- struct{}{} // the update is applied; its acknowledgement waits
						select {
						case <-release:
						case <-s.Done():
						}
					}
				}
				return nil
			}
		}
	})
	waitFacet(t, cli, "acme.cases")
	w := openView(t, cli, "acme.cases", "")
	w.wantView(body(show(0), form(viewsiface.ElementForm, 1), form(viewsiface.ElementAction, 2)))

	// A compatible new definition: one more method.
	more := casesFacet("1.1.0", func(b *nd.FacetBuilder) {
		b.Service("More").Method("archive", nd.Unit, nd.Unit, func(context.Context, *session.ServerCall) (any, error) { return nil, nil })
	})
	if _, err := n.Add(tctx(t), more); err != nil {
		t.Fatal(err)
	}
	<-held
	testutil.Never(t, 100*time.Millisecond, func() bool { return len(w.views) > 0 }, "a view of a definition the caller has not acknowledged")
	close(release)
	section := func(title string, els ...viewsiface.Element) viewsiface.Element {
		return viewsiface.Element{Tag: viewsiface.ElementSection, Section: viewsiface.Section{Title: title, Body: els}}
	}
	w.wantView(body(section("Cases", show(0), form(viewsiface.ElementForm, 1), form(viewsiface.ElementAction, 2)), section("More", form(viewsiface.ElementAction, 4))))

	if err := n.Remove(tctx(t), "acme.cases"); err != nil {
		t.Fatal(err)
	}
	w.wantEnd(status.NotFound)
}

// sparrow.views.serving.hub_facet.which_view and sparrow.views.derived.thing:
// a facet with a thing has its view by name, derived for the caller, and any
// other name is not found.
func TestViewsDerivedThing(t *testing.T) {
	t.Parallel()
	noop := func(context.Context, *session.ServerCall) (any, error) { return nil, nil }
	b := nd.NewFacet("acme.notes", "1.0.0")
	noteID := b.Alias("NoteId", nd.String)
	note := b.Struct("Note", nd.Field("id", noteID), nd.Field("title", nd.String))
	svc := b.Service("Notes")
	svc.Method("listNotes", nd.Unit, nd.List(note), noop, nd.Idempotent())
	svc.Method("getNote", b.Struct("GetNote", nd.Field("id", noteID)), note, noop, nd.Idempotent())
	f, _ := viewsHub(t, b.MustBuild())
	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "acme.notes")

	got := openView(t, cli, "acme.notes", "note").next()
	if got.Input != noteID.ID || len(got.Body) != 1 || got.Body[0].Tag != viewsiface.ElementRecord {
		t.Fatalf("the note view is %+v", got)
	}
	main := openView(t, cli, "acme.notes", "").next()
	if len(main.Body) != 1 || main.Body[0].Tag != viewsiface.ElementCollection || main.Body[0].Collection.Open == nil || main.Body[0].Collection.Open.View != "note" {
		t.Fatalf("the main view is %+v", main)
	}
	openView(t, cli, "acme.notes", "other").wantEnd(status.NotFound)
}
