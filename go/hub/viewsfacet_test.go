package hub

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/viewsiface"
	"github.com/aiviarium/sparrow/go/wire"
)

// viewWatch is a client's open of a view: the views it receives in order,
// each patch applied to the view before it, and how the call ends.
type viewWatch struct {
	t       *testing.T
	views   chan *viewsiface.View
	patches chan []viewsiface.Patch
	end     chan status.Code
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
	w := &viewWatch{t: t, views: make(chan *viewsiface.View, 64), patches: make(chan []viewsiface.Patch, 64), end: make(chan status.Code, 1)}
	go func() {
		var last *viewsiface.View
		for {
			m, err := cc.RecvRaw(ctx)
			if err != nil {
				return
			}
			switch x := m.Message.(type) {
			case *wire.Item:
				u, err := viewsiface.DecodeUpdate(x.Value)
				switch {
				case err != nil:
					t.Errorf("view: %v", err)
					return
				case u.Tag == viewsiface.UpdateView:
					last = &u.View
				case last == nil:
					t.Error("a patch before a view")
					return
				default:
					w.patches <- u.Patch
					next := *last
					next.Body = applyPatch(slices.Clone(last.Body), u.Patch)
					last = &next
				}
				w.views <- last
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
	if got, want := viewJSON(w.t, w.next()), viewJSON(w.t, want); got != want {
		w.t.Fatalf("view\n%s\nwant\n%s", got, want)
	}
}

// viewJSON is a view in its JSON form, which leaves out what is empty.
func viewJSON(t *testing.T, v *viewsiface.View) string {
	t.Helper()
	raw, err := viewsiface.Encode(v)
	if err != nil {
		t.Fatal(err)
	}
	views := viewsiface.Facet(schema.FirstFreeFacetID)
	codec, err := value.New(views)
	if err != nil {
		t.Fatal(err)
	}
	x, err := codec.Decode(schema.Named(viewsiface.TypeView), raw)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(value.ToJSON(views, schema.Named(viewsiface.TypeView), x))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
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

// applyPatch is a renderer's reading of a patch of a view's body, the
// elements inserted into it, not into one of its elements
// (sparrow.views.state.patches).
func applyPatch(body []viewsiface.Element, p []viewsiface.Patch) []viewsiface.Element {
	at := func(id string) int {
		return slices.IndexFunc(body, func(e viewsiface.Element) bool { return e.Common().ID == id })
	}
	for _, x := range p {
		switch x.Tag {
		case viewsiface.PatchRemove:
			if i := at(x.Remove); i >= 0 {
				body = slices.Delete(body, i, i+1)
			}
		case viewsiface.PatchReplace:
			if i := at(x.Replace.Common().ID); i >= 0 {
				body[i] = x.Replace
			}
		case viewsiface.PatchInsert:
			i := len(body)
			if x.Insert.Before != "" {
				i = at(x.Insert.Before)
			}
			body = slices.Insert(body, i, x.Insert.Elements...)
		}
	}
	return body
}

func body(els ...viewsiface.Element) *viewsiface.View { return &viewsiface.View{Body: els} }

// viewOfCmds is a view of a body and commands.
func viewOfCmds(actions []viewsiface.Element, body ...viewsiface.Element) *viewsiface.View {
	return &viewsiface.View{Actions: actions, Body: append(els(), body...)}
}

func els(e ...viewsiface.Element) []viewsiface.Element { return e }

func id(s string) viewsiface.Common { return viewsiface.Common{ID: s} }

func show(name string, m uint64) viewsiface.Element {
	return viewsiface.El(viewsiface.Show{Common: id(name), Call: &viewsiface.Call{Method: m}})
}

func action(name string, m uint64) viewsiface.Element {
	return viewsiface.El(viewsiface.Action{Command: viewsiface.Command{Common: id(name), Call: &viewsiface.Call{Method: m}}})
}

// lookup is the form of a lookup, a command presented beside the view, or
// with present 0 the form the view is for.
func lookup(name string, m uint64, present viewsiface.Present) viewsiface.Element {
	return viewsiface.El(viewsiface.Form{Command: viewsiface.Command{Common: id(name), Call: &viewsiface.Call{Method: m}}, Present: present})
}

func text(s string) viewsiface.Element { return viewsiface.El(viewsiface.Text{Text: s}) }

var manageHint = cbor.AppendText(nil, "manage")

// casesFacet is acme.cases with methods 0 list (idempotent, nothing to fill:
// shown), 1 find (a required field: a lookup, beside the view), 2 clear (an
// action), 3 purge (an action, for managers only), and the facet's own
// annotations.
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
	w.wantView(viewOfCmds(els(lookup("find", 1, viewsiface.PresentSheet), action("clear", 2)), show("list", 0)))

	// The hub's own facets have views too: sparrow.nodes' one method is a
	// stream it reads, the form the view is for.
	nodes := openView(t, cli, "sparrow.nodes", "")
	nodes.wantView(body(lookup("watch", 0, 0)))

	// alice's level on acme.* rises to manage: the view's commands change,
	// so it is sent again, whole.
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Grants: policy(grant("user:alice", "acme", "use"), grant("user:alice", "acme.*", "manage"))})
	purge := action("purge", 3)
	purge.Action.Menu = true // a delete, in the menu
	w.wantView(viewOfCmds(els(lookup("find", 1, viewsiface.PresentSheet), action("clear", 2), purge), show("list", 0)))
	if len(w.patches) > 0 {
		t.Fatal("a patch for a view whose commands changed")
	}
}

// sparrow.views.serving.hub_facet.view_patches: a view whose body alone
// changes is sent as its patch.
func TestViewsPatched(t *testing.T) {
	t.Parallel()
	noop := func(context.Context, *session.ServerCall) (any, error) { return nil, nil }
	b := nd.NewFacet("acme.cases", "1.0.0")
	svc := b.Service("Cases")
	svc.Method("list", nd.Unit, nd.List(nd.String), noop, nd.Idempotent())
	svc.Method("get_count", nd.Unit, nd.Int, noop, nd.Idempotent(), nd.Annotate("sparrow.level", manageHint))
	f, _ := viewsHub(t, b.MustBuild())
	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "acme.cases")
	w := openView(t, cli, "acme.cases", "")
	w.wantView(body(show("list", 0)))
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Grants: policy(grant("user:alice", "acme", "use"), grant("user:alice", "acme.*", "manage"))})
	w.wantView(body(show("list", 0), show("get-count", 1)))
	if p := <-w.patches; len(p) != 1 || p[0].Tag != viewsiface.PatchInsert || p[0].Insert.Before != "" || len(p[0].Insert.Elements) != 1 || p[0].Insert.Elements[0].Show.ID != "get-count" {
		t.Fatalf("patch %+v", p)
	}
}

// sparrow.views.serving.authored_served: an authored view is served for the
// caller, without the command for managers until its level rises, and with
// the methods it names nowhere in its rest.
func TestViewsAuthoredServed(t *testing.T) {
	t.Parallel()
	main, err := viewsiface.AuthoredAnnotation(map[string]*viewsiface.View{
		"": {Rest: "More", Body: []viewsiface.Element{action("", 3), show("", 0)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	f, _ := viewsHub(t, casesFacet("1.0.0", func(b *nd.FacetBuilder) { b.Annotation(viewsiface.Annotation, main) }))
	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "acme.cases")
	// The rest: find, a lookup the rest would show nothing beside, is its
	// form, and clear its command.
	rest := viewsiface.El(viewsiface.Section{Title: "More", Collapsed: true, Actions: els(action("clear", 2)), Body: els(lookup("find", 1, 0))})
	w := openView(t, cli, "acme.cases", "")
	w.wantView(&viewsiface.View{Rest: "More", Actions: els(), Body: []viewsiface.Element{show("", 0), rest}})
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Grants: policy(grant("user:alice", "acme", "use"), grant("user:alice", "acme.*", "manage"))})
	w.wantView(&viewsiface.View{Rest: "More", Actions: els(), Body: []viewsiface.Element{action("", 3), show("", 0), rest}})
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
	link := viewsiface.El(viewsiface.ViewLink{Common: id("view-detail"), View: "detail"})
	ping := els(action("ping", 0))
	openView(t, cli, "acme.linked", "").wantView(viewOfCmds(ping, link))
	openView(t, cli, "acme.linked", "detail").wantView(body(text("authored detail")))
	openView(t, cli, "acme.docs", "").wantView(viewOfCmds(ping))
	openView(t, cli, "acme.docs", "detail").wantEnd(status.NotFound)
	openView(t, cli, "acme.broken", "").wantView(viewOfCmds(ping))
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
	w.wantView(viewOfCmds(els(lookup("find", 1, viewsiface.PresentSheet), action("clear", 2)), show("list", 0)))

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
	section := func(title string, actions []viewsiface.Element, body ...viewsiface.Element) viewsiface.Element {
		return viewsiface.El(viewsiface.Section{Common: id(strings.ToLower(title)), Title: title, Actions: actions, Body: append(els(), body...)})
	}
	w.wantView(body(section("Cases", els(lookup("find", 1, viewsiface.PresentSheet), action("clear", 2)), show("list", 0)), section("More", els(action("archive", 4)))))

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

// sparrow.views.serving.hub_facet.navigation_answer and
// sparrow.views.navigation: the caller's navigation holds the places of the
// facets it may open, derived where they author none, without the facets a
// client works through, and one facet's alone where it names one.
func TestViewsNavigation(t *testing.T) {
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
	nav := func(facet string) (viewsiface.Navigation, status.Code) {
		id := waitFacet(t, cli, viewsiface.FacetName)
		req := cbor.AppendArrayHead(nil, 0)
		if facet != "" {
			req = cbor.AppendText(cbor.AppendArrayHead(nil, 1), facet)
		}
		ctx, cancel := context.WithCancel(tctx(t))
		defer cancel()
		cc, err := cli.Session().OpenRaw(ctx, session.RawRequest{FacetID: id, MethodID: viewsiface.MethodNavigation, Input: req}, nil)
		if err != nil {
			t.Fatal(err)
		}
		m, err := cc.RecvRaw(ctx)
		if err != nil {
			t.Fatal(err)
		}
		switch x := m.Message.(type) {
		case *wire.Item:
			n, err := viewsiface.DecodeNavigation(x.Value)
			if err != nil {
				t.Fatal(err)
			}
			return n, status.OK
		case *wire.Error:
			return viewsiface.Navigation{}, status.Code(x.Status)
		}
		t.Fatalf("navigation: %T", m.Message)
		return viewsiface.Navigation{}, 0
	}
	all, _ := nav("")
	var ids []string
	for _, n := range all.Nodes {
		if n.Facet == viewsiface.FacetName || n.Facet == "sparrow.nodes" {
			t.Errorf("a node of a facet a client works through: %+v", n)
		}
		if n.Facet == "acme.notes" {
			ids = append(ids, n.ID)
		}
	}
	if !slices.Equal(ids, []string{"main", "list-notes"}) {
		t.Fatalf("the nodes of acme.notes are %v", ids)
	}
	one, _ := nav("acme.notes")
	if len(one.Nodes) != 2 || one.Nodes[1].Collection == nil || one.Nodes[1].Collection.Open.View != "note" {
		t.Fatalf("acme.notes alone: %+v", one.Nodes)
	}
	if _, code := nav("acme.nothing"); code != status.NotFound {
		t.Fatalf("a facet the schema doesn't list: %v", code)
	}
}
