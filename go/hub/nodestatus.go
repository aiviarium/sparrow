package hub

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/nodesiface"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/wire"
)

// Node status (Hub Profile, offline nodes; hub_facets.nodes). The hub's
// sparrow.nodes facet streams, to a session, the IDs of the facets of its
// schema that are offline. The status of a facet is computed from the hub's
// own state when it is wanted, so a status change never touches a schema.

const (
	// statusCoalesce is how long a watch waits after a change before it
	// computes and sends the new set (coalesced_status allows up to 1 s).
	statusCoalesce = 250 * time.Millisecond
	// upstreamBackoffFirst and upstreamBackoffMax bound the wait before the
	// watch of another hub's sparrow.nodes starts again after it ended.
	upstreamBackoffFirst = time.Second
	upstreamBackoffMax   = 30 * time.Second
)

// OfflineFacet decides whether a listed facet is offline
// (hub.offline.offline_facet): a facet of the hub itself never is; any other
// facet is when the session of its node, or of the link it was imported
// over, is not ready, and an imported one also when the hub at the other end
// of the link reports it offline.
func OfflineFacet(own, linkReady, imported, reported bool) bool {
	if own {
		return false
	}
	return !linkReady || (imported && reported)
}

// statusChangedLocked wakes every watch of sparrow.nodes: the offline state
// of some facet, or the facets a session lists, may have changed. h.mu must
// be held.
func (h *Hub) statusChangedLocked() {
	close(h.statusCh)
	h.statusCh = make(chan struct{})
}

// offlineSet returns, in ascending order, the IDs of the offline facets of
// the schema v has now.
func (h *Hub) offlineSet(v *viewer) []uint64 {
	vw := h.viewOf(v)
	h.mu.Lock()
	defer h.mu.Unlock()
	owner := map[uint64]*node{}
	for _, n := range h.nodes {
		for _, id := range n.listed {
			owner[id] = n
		}
	}
	out := []uint64{}
	for i := range vw.sc.Facets {
		id := vw.sc.Facets[i].ID
		n := owner[id]
		if n == nil {
			continue // one of the hub's own facets
		}
		l := n.link
		imported := n.imported()
		reported := false
		if imported && l != nil {
			if local, ok := l.localID(id); ok {
				reported = n.upstreamOffline[local]
			}
		}
		if OfflineFacet(false, l != nil, imported, reported) {
			out = append(out, id)
		}
	}
	return out
}

// serveNodes serves sparrow.nodes v1 to v: watch streams the complete set
// of offline facet IDs of the session's schema, at once and then whenever
// it differs, until the session ends. Every principal may call it (the
// fixed grant), so it checks nothing.
func (h *Hub) serveNodes(ctx context.Context, v *viewer, c *session.ServerCall) {
	session.HandlerFunc(func(ctx context.Context, c *session.ServerCall) (any, error) {
		if c.MethodID() != nodesiface.MethodWatch {
			return nil, &session.Error{Code: status.Unimplemented, Message: fmt.Sprintf("sparrow.nodes has no method %d", c.MethodID())}
		}
		return nil, h.watchStatus(ctx, v, c)
	}).ServeCall(ctx, c)
}

func (h *Hub) watchStatus(ctx context.Context, v *viewer, c *session.ServerCall) error {
	var last []uint64
	for first := true; ; first = false {
		// The signal is taken before the set is computed, so a change
		// during the computation wakes the next round.
		h.mu.Lock()
		changed := h.statusCh
		h.mu.Unlock()
		if cur := h.offlineSet(v); first || !slices.Equal(cur, last) {
			item := (&wire.Item{Value: nodesiface.EncodeNodeStatus(cur)}).AppendTo(nil)
			if err := c.SendRaw(ctx, item); err != nil {
				return err
			}
			last = cur
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-h.ctx.Done():
			return nil
		}
		// A change that a newer one follows within the delay is one
		// message: the set is computed when the delay has passed.
		if !h.sleep(ctx, statusCoalesce) {
			return context.Cause(ctx)
		}
	}
}

// sleep waits on the hub's clock; it reports false when ctx ended first.
func (h *Hub) sleep(ctx context.Context, d time.Duration) bool {
	done := make(chan struct{})
	t := h.clock.AfterFunc(d, func() { close(done) })
	defer t.Stop()
	select {
	case <-done:
		return true
	case <-ctx.Done():
		return false
	}
}

// Another hub's status (hub.offline.imported_status). While a peer link is
// ready and the hub at its other end lists sparrow.nodes, the hub watches it
// and keeps the facet IDs it reports offline, which are IDs of that hub, in
// node.upstreamOffline; offlineSet maps its imported facets to them.

// startUpstreamWatch starts watching the other hub's status over l, a
// routed link of a peer or a mount. It ends with the session.
func (h *Hub) startUpstreamWatch(n *node, l *link) {
	go func() {
		delay := upstreamBackoffFirst
		for {
			if h.watchUpstreamOnce(n, l) {
				delay = upstreamBackoffFirst
			}
			// The watch ended: its facets count as online until the next
			// one reports.
			h.setUpstreamOffline(n, l, nil)
			if !h.sleep(l.sess.Context(), delay) {
				return
			}
			delay = min(delay*2, upstreamBackoffMax)
		}
	}()
}

// watchUpstreamOnce runs one watch of the other hub's sparrow.nodes until it
// ends, and reports whether it brought a status.
func (h *Hub) watchUpstreamOnce(n *node, l *link) (reported bool) {
	var facetID uint64
	found := false
	if st := l.sess.PeerSchema(); st != nil {
		for _, f := range st.Schema().Facets {
			if f.Name == nodesiface.FacetName && string(f.Implements) == string(nodesiface.InterfaceHash()) {
				facetID, found = f.ID, true
				break
			}
		}
	}
	if !found {
		return false
	}
	ctx, cancel := context.WithCancel(l.sess.Context())
	defer cancel()
	cc, err := l.sess.OpenRaw(ctx, session.RawRequest{FacetID: facetID, MethodID: nodesiface.MethodWatch, Input: cbor.Null}, nil)
	if err != nil {
		h.log.Debug("cannot watch the status of a link", "node", n.id, "err", err)
		return false
	}
	for {
		m, err := cc.RecvRaw(ctx)
		if err != nil {
			return reported
		}
		item, ok := m.Message.(*wire.Item)
		if !ok {
			return reported // End or Error
		}
		ids, err := nodesiface.DecodeNodeStatus(item.Value)
		if err != nil {
			h.log.Warn("malformed node status", "node", n.id, "err", err)
			return reported
		}
		h.setUpstreamOffline(n, l, ids)
		reported = true
	}
}

// setUpstreamOffline records the facets the other hub reports offline over
// l (nil: none), unless l is no longer the node's link.
func (h *Hub) setUpstreamOffline(n *node, l *link, ids []uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if n.link != l {
		return
	}
	var m map[uint64]bool
	if len(ids) > 0 {
		m = make(map[uint64]bool, len(ids))
		for _, id := range ids {
			m[id] = true
		}
	}
	if len(m) == 0 && len(n.upstreamOffline) == 0 {
		return
	}
	n.upstreamOffline = m
	h.statusChangedLocked()
}
