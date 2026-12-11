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

// The hub's views facet (sparrow.views.serving.hub_facet): sparrow.views 2,
// open to every principal by the fixed grant. open streams the view of a
// facet the caller's schema lists: the facet's authored view of that name, from
// its annotation or its view assets, or for its main view the one derived for
// the caller, and the whole view again
// whenever it would change. A facet that serves its own views, or names the
// facet that builds them, is the facet's own business: the hub answers for
// the latter as for a facet without authored views (provider_not_served).

func viewsErr(code status.Code, format string, args ...any) error {
	return &session.Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// serveViews serves sparrow.views 2 to v. Every principal may call it (the
// fixed grant), so it checks nothing; the view it derives is for the acting
// principals of the call.
func (h *Hub) serveViews(ctx context.Context, v *viewer, c *session.ServerCall, actors []Actor) {
	session.HandlerFunc(func(ctx context.Context, c *session.ServerCall) (any, error) {
		if c.MethodID() != viewsiface.MethodOpen {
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

// watchView sends the view at once and again whenever it differs from the
// last one, until the call or the hub ends, or the facet leaves the caller's
// schema (changed_views). Whatever changes a view, a facet's definition, a
// grant or a node, wakes it through the hub's statusCh.
func (h *Hub) watchView(ctx context.Context, v *viewer, c *session.ServerCall, actors []Actor, req viewsiface.OpenView) error {
	var last []byte
	for {
		h.mu.Lock()
		changed := h.statusCh
		h.mu.Unlock()
		raw, err := h.currentView(ctx, v, actors, req)
		if err != nil {
			return err
		}
		if !bytes.Equal(raw, last) {
			if err := c.SendRaw(ctx, (&wire.Item{Value: raw}).AppendTo(nil)); err != nil {
				return err
			}
			last = raw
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

// currentView is the encoded view req names, built from the facet's
// definition as the caller's schema holds it. The session is brought up to
// the schema the hub composed for it first, and a definition the caller has
// not acknowledged yet is waited for (after_ack): the view never names an id
// the caller's schema doesn't hold.
func (h *Hub) currentView(ctx context.Context, v *viewer, actors []Actor, req viewsiface.OpenView) (cbor.Raw, error) {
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
func (h *Hub) answerView(ctx context.Context, def *schema.Facet, actors []Actor, name string) (cbor.Raw, error) {
	h.mu.Lock()
	lf, _ := h.facetLocked(def.ID)
	pol := h.decide
	h.mu.Unlock()
	if lf == nil {
		return nil, viewsErr(status.NotFound, "the caller's schema lists no facet %q", def.Name)
	}
	allowed := func(m *schema.Method) bool {
		for _, a := range actors {
			if !pol.Allowed(a, lf.ref, m) {
				return false
			}
		}
		return true
	}
	// An authored view is served for the caller (authored_served).
	served := func(raw cbor.Raw, err error) (cbor.Raw, error) {
		if err != nil {
			return nil, err
		}
		v, err := viewsiface.Decode(raw)
		if err != nil {
			return nil, viewsErr(status.Internal, "the view %q of %s is not a View: %v", name, def.Name, err)
		}
		return viewsiface.Encode(viewsiface.Served(def, v, allowed))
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
		return viewsiface.Encode(v)
	}
	names := map[string]cbor.Raw{}
	maps.Copy(names, authored)
	for n := range files {
		names[n] = nil
	}
	return viewsiface.Encode(viewsiface.Derive(def, slices.Sorted(maps.Keys(names)), allowed))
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
