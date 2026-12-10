package hub

import (
	"context"
	"fmt"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
)

// The hub's asset facet (sparrow.assets.links): sparrow.web.assets, listed on
// a peer link alone, for the hub at the other end to ask for the assets of the
// facets it imports. get_asset answers as the web endpoint does for a signed-in
// requester, by what the caller's schema reaches: here the schema of the peer.

func assetsErr(code status.Code, format string, args ...any) error {
	return &session.Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// serveAssets serves sparrow.web.assets to v. Every principal may call it (the
// fixed grant), and what it answers depends on what v's schema reaches alone.
func (h *Hub) serveAssets(ctx context.Context, v *viewer, c *session.ServerCall) {
	session.HandlerFunc(func(ctx context.Context, c *session.ServerCall) (any, error) {
		if c.MethodID() != assets.MethodGetAsset {
			return nil, assetsErr(status.Unimplemented, "%s has no method %d", assets.FacetName, c.MethodID())
		}
		hash, err := assets.DecodeGetAsset(c.Request().Input)
		if err != nil {
			return nil, assetsErr(status.InvalidArgument, "%v", err)
		}
		rc := h.assets.Reach(ctx, h.viewFor(v).Facets, hash)
		switch {
		case rc.Unavailable:
			return nil, assetsErr(status.Unavailable, "the hub cannot get a manifest it needs to decide")
		case !rc.Found:
			return nil, assetsErr(status.NotFound, "no facet the caller sees reaches this asset")
		}
		b, ok := h.assets.Open(ctx, hash)
		if !ok {
			return nil, assetsErr(status.Unavailable, "the hub cannot get this asset")
		}
		for _, size := range rc.Sizes {
			if uint64(len(b)) != size {
				h.log.Error("asset bytes do not match their entry's size", "hash", assets.URL(hash), "size", size)
				return nil, assetsErr(status.Unavailable, "the hub cannot get this asset")
			}
		}
		if err := c.RespondRaw(ctx, cbor.AppendBytes(nil, b)); err != nil {
			if session.Code(err) == status.MessageTooLarge {
				return nil, assetsErr(status.Unavailable, "the asset does not fit a message of this link")
			}
			return nil, err
		}
		return nil, nil
	}).ServeCall(ctx, c)
}
