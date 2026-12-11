package hub

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/viewsiface"
	"github.com/aiviarium/sparrow/go/wire"
)

// The hub's views facet (sparrow.views.serving.hub_facet): sparrow.views 3,
// open to every principal by the fixed grant. open streams the view of a
// facet the caller's schema lists: the facet's authored view of that name, from
// its annotation or its view assets, or for its main view the one derived for
// the caller, and its patch whenever it would change. navigation streams the
// merged navigation of the caller's schema. A facet that serves its own
// views, or names the facet that builds them, is the facet's own business:
// the hub answers for the latter as for a facet without authored views
// (provider_not_served).

func viewsErr(code status.Code, format string, args ...any) error {
	return &session.Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// serveViews serves sparrow.views 3 to v. Every principal may call it (the
// fixed grant), so it checks nothing; the view it derives is for the acting
// principals of the call.
func (h *Hub) serveViews(ctx context.Context, v *viewer, c *session.ServerCall, actors []Actor) {
	session.HandlerFunc(func(ctx context.Context, c *session.ServerCall) (any, error) {
		switch c.MethodID() {
		case viewsiface.MethodOpen:
		case viewsiface.MethodNavigation:
			facet, err := viewsiface.DecodeOpenNavigation(c.Request().Input)
			if err != nil {
				return nil, viewsErr(status.InvalidArgument, "navigation takes an OpenNavigation: %v", err)
			}
			return nil, h.watchNavigation(ctx, v, c, actors, facet)
		default:
			return nil, viewsErr(status.Unimplemented, "sparrow.views has no method %d", c.MethodID())
		}
		req, err := viewsiface.DecodeOpenView(c.Request().Input)
		if err != nil {
			return nil, viewsErr(status.InvalidArgument, "open takes an OpenView: %v", err)
		}
		if req.Facet == "" { // facet_required
			return nil, viewsErr(status.InvalidArgument, "the hub's views facet opens a view of the facet the request names")
		}
		return nil, h.watchView(ctx, v, c, actors, req)
	}).ServeCall(ctx, c)
}

// watchView sends the view at once and its patch whenever it differs from
// the last one, until the call or the hub ends, or the facet leaves the
// caller's schema (changed_views, view_patches).
func (h *Hub) watchView(ctx context.Context, v *viewer, c *session.ServerCall, actors []Actor, req viewsiface.OpenView) error {
	var last *viewsiface.View
	return h.watch(ctx, func() (cbor.Raw, error) {
		view, err := h.currentView(ctx, v, actors, req)
		if err != nil {
			return nil, err
		}
		u, changed := viewsiface.ViewUpdate{Tag: viewsiface.UpdateView, View: *view}, true
		if last != nil {
			u, changed = viewsiface.Changes(last, view)
		}
		if last = view; !changed {
			return nil, nil
		}
		return viewsiface.EncodeUpdate(u)
	}, c)
}

// watch sends what next gives at once and again whenever the hub changes,
// skipping nil, until the call or the hub ends or next fails. Whatever
// changes a view or a navigation, a facet's definition, a grant or a node,
// wakes it through the hub's statusCh.
func (h *Hub) watch(ctx context.Context, next func() (cbor.Raw, error), c *session.ServerCall) error {
	for {
		h.mu.Lock()
		changed := h.statusCh
		h.mu.Unlock()
		raw, err := next()
		if err != nil {
			return err
		}
		if raw != nil {
			if err := c.SendRaw(ctx, (&wire.Item{Value: raw}).AppendTo(nil)); err != nil {
				return err
			}
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-h.ctx.Done():
			return nil
		}
	}
}

// watchNavigation sends the merged navigation of the caller's schema, or of
// the one facet it names, at once and whole again whenever it changes
// (navigation_answer, navigation_changes).
func (h *Hub) watchNavigation(ctx context.Context, v *viewer, c *session.ServerCall, actors []Actor, facet string) error {
	var last cbor.Raw
	return h.watch(ctx, func() (cbor.Raw, error) {
		n, err := h.currentNavigation(ctx, v, actors, facet)
		if err != nil {
			return nil, err
		}
		raw, err := viewsiface.EncodeNavigation(n)
		if err != nil || bytes.Equal(raw, last) {
			return nil, err
		}
		last = raw
		return raw, nil
	}, c)
}

// currentNavigation is the merged navigation of the caller's schema, once
// the caller acknowledged every facet's definition (after_ack).
func (h *Hub) currentNavigation(ctx context.Context, v *viewer, actors []Actor, facet string) (viewsiface.Navigation, error) {
	var none viewsiface.Navigation
	for {
		v.refresh()
		facets, pending, ifaces := v.listedFacets()
		if pending != 0 {
			if err := v.session().WaitFacetAck(ctx, pending); err != nil {
				return none, err
			}
			continue
		}
		if facet != "" && !slices.ContainsFunc(facets, func(f *schema.Facet) bool { return f.Name == facet }) {
			return none, viewsErr(status.NotFound, "the caller's schema lists no facet %q", facet)
		}
		var fs []viewsiface.NavFacet
		for _, def := range facets {
			views, err := h.viewInputs(ctx, def)
			if err != nil {
				return none, err
			}
			if viewsiface.ClientFacet(def, slices.Collect(maps.Keys(views))) {
				continue
			}
			allowed, ok := h.allowedFor(def, actors)
			if !ok {
				continue
			}
			fs = append(fs, viewsiface.NavFacet{Facet: def, Views: views, Interface: ifaces[string(def.Implements)], Allowed: allowed})
		}
		n := viewsiface.Merge(fs)
		if facet != "" {
			n.Nodes = slices.DeleteFunc(n.Nodes, func(x viewsiface.NavNode) bool { return x.Facet != facet })
		}
		return n, nil
	}
}

// listedFacets is the facets of the session's schema, the id of one whose
// definition still waits for its acknowledgement, 0 where none does, and the
// names of the interfaces they implement, by hash.
func (v *viewer) listedFacets() ([]*schema.Facet, uint64, map[string]string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	s := v.session()
	if s == nil || s.LocalSchema() == nil {
		return nil, 0, nil
	}
	sc := s.LocalSchema().Schema()
	out := make([]*schema.Facet, 0, len(sc.Facets))
	for i := range sc.Facets {
		if s.NeedsFacetAck(sc.Facets[i].ID) {
			return nil, sc.Facets[i].ID, nil
		}
		out = append(out, &sc.Facets[i])
	}
	return out, 0, viewsiface.InterfaceNames(sc.Annotations[InterfacesAnnotation])
}

// viewInputs is the input types of the views a facet authors, in its
// annotation and as assets, by name.
func (h *Hub) viewInputs(ctx context.Context, def *schema.Facet) (map[string]uint64, error) {
	out := map[string]uint64{}
	for name, raw := range viewsiface.Authored(def.Annotations) {
		if v, err := viewsiface.Decode(raw); err == nil {
			out[name] = v.Input
		}
	}
	files, err := h.ViewAssets(ctx, def)
	if err != nil {
		return nil, err
	}
	for name, e := range files {
		if _, ok := out[name]; ok {
			continue
		}
		if raw, err := h.viewAsset(ctx, def, e); err == nil {
			v, _ := viewsiface.Decode(raw)
			out[name] = v.Input
		}
	}
	return out, nil
}

// allowedFor says which methods of a facet the acting principals may call,
// and false where the hub no longer lists the facet.
func (h *Hub) allowedFor(def *schema.Facet, actors []Actor) (func(*schema.Method) bool, bool) {
	h.mu.Lock()
	lf, _ := h.facetLocked(def.ID)
	pol := h.decide
	h.mu.Unlock()
	if lf == nil {
		return nil, false
	}
	return func(m *schema.Method) bool {
		for _, a := range actors {
			if !pol.Allowed(a, lf.ref, m) {
				return false
			}
		}
		return true
	}, true
}

// currentView is the encoded view req names, built from the facet's
// definition as the caller's schema holds it. The session is brought up to
// the schema the hub composed for it first, and a definition the caller has
// not acknowledged yet is waited for (after_ack): the view never names an id
// the caller's schema doesn't hold.
func (h *Hub) currentView(ctx context.Context, v *viewer, actors []Actor, req viewsiface.OpenView) (*viewsiface.View, error) {
	for {
		v.refresh()
		def, pending := v.facetNamed(req.Facet)
		switch {
		case def == nil: // facet_required: not listed, or no longer
			return nil, viewsErr(status.NotFound, "the caller's schema lists no facet %q", req.Facet)
		case viewsiface.Implements(def): // own_views_elsewhere
			return nil, viewsErr(status.FailedPrecondition, "%s implements sparrow.views: open its views on it", req.Facet)
		case pending:
			if err := v.session().WaitFacetAck(ctx, def.ID); err != nil {
				return nil, err
			}
			continue
		}
		return h.answerView(ctx, def, actors, req.View)
	}
}

// facetNamed is the facet the session's schema lists under a name, and
// whether an update that changed it still waits for its acknowledgement.
// Updates of the session's schema happen under v.mu, so the two agree.
func (v *viewer) facetNamed(name string) (def *schema.Facet, pending bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	s := v.session()
	if s == nil || s.LocalSchema() == nil {
		return nil, false
	}
	sc := s.LocalSchema().Schema()
	for i := range sc.Facets {
		if sc.Facets[i].Name == name {
			return &sc.Facets[i], s.NeedsFacetAck(sc.Facets[i].ID)
		}
	}
	return nil, false
}

// answerView answers which_view: the authored view of that name, from the
// annotation or else from the view assets (one_namespace), served for what
// the acting principals may call, or the derived
// main view of a facet, or the derived view of one of its things that it
// doesn't author, built for what the acting principals may call.
func (h *Hub) answerView(ctx context.Context, def *schema.Facet, actors []Actor, name string) (*viewsiface.View, error) {
	allowed, ok := h.allowedFor(def, actors)
	if !ok {
		return nil, viewsErr(status.NotFound, "the caller's schema lists no facet %q", def.Name)
	}
	// An authored view is served for the caller (authored_served).
	served := func(raw cbor.Raw, err error) (*viewsiface.View, error) {
		if err != nil {
			return nil, err
		}
		v, err := viewsiface.Decode(raw)
		if err != nil {
			return nil, viewsErr(status.Internal, "the view %q of %s is not a View: %v", name, def.Name, err)
		}
		return viewsiface.Served(def, v, allowed), nil
	}
	authored := viewsiface.Authored(def.Annotations)
	if raw, ok := authored[name]; ok {
		return served(raw, nil)
	}
	files, err := h.ViewAssets(ctx, def)
	if err != nil {
		return nil, err
	}
	if e, ok := files[name]; ok {
		return served(h.viewAsset(ctx, def, e))
	}
	if name != "" {
		v := viewsiface.DeriveThing(def, name, allowed)
		if v == nil {
			return nil, viewsErr(status.NotFound, "%s has no view %q", def.Name, name)
		}
		return v, nil
	}
	names := map[string]cbor.Raw{}
	maps.Copy(names, authored)
	for n := range files {
		names[n] = nil
	}
	return viewsiface.Derive(def, slices.Sorted(maps.Keys(names)), allowed), nil
}

// ViewAssets is the view assets of a facet's manifest by name, read through
// the hub's assets. A facet with none, a malformed reference (which the hub
// refuses a node's facet for) or a manifest that is not valid brings none;
// a manifest the hub cannot get fails the call (unavailable_assets).
func (h *Hub) ViewAssets(ctx context.Context, def *schema.Facet) (map[string]assets.Entry, error) {
	m, err := h.manifest(ctx, def)
	if m == nil {
		return nil, err
	}
	return viewsiface.AssetViews(m), nil
}

// CodeAssets is the code assets of a facet's manifest (sparrow.views.code),
// read as ViewAssets reads its views.
func (h *Hub) CodeAssets(ctx context.Context, def *schema.Facet) ([]viewsiface.Code, error) {
	m, err := h.manifest(ctx, def)
	if m == nil {
		return nil, err
	}
	return viewsiface.CodeAssets(m), nil
}

// manifest is a facet's valid manifest, nil where it brings none or one that
// isn't valid, and an error where the hub cannot get it.
func (h *Hub) manifest(ctx context.Context, def *schema.Facet) (*assets.Manifest, error) {
	mh, ok, err := assets.ManifestHash(def)
	if err != nil || !ok {
		return nil, nil
	}
	m, valid, found := h.assets.Manifest(ctx, mh)
	switch {
	case !found:
		return nil, viewsErr(status.Unavailable, "the hub cannot get the assets %s names", def.Name)
	case !valid:
		return nil, nil
	}
	return m, nil
}

// viewAsset is the view a usable entry names: its bytes, checked against the
// hash and the size the entry gives, which must decode as a View
// (unavailable_assets, not_a_view).
func (h *Hub) viewAsset(ctx context.Context, def *schema.Facet, e assets.Entry) (cbor.Raw, error) {
	b, ok := h.assets.Open(ctx, e.Hash)
	if !ok || uint64(len(b)) != e.Size {
		return nil, viewsErr(status.Unavailable, "the hub cannot get the view %q of %s", e.Name, def.Name)
	}
	if _, err := viewsiface.Decode(b); err != nil {
		return nil, viewsErr(status.Internal, "the view %q of %s is not a View: %v", e.Name, def.Name, err)
	}
	return b, nil
}
