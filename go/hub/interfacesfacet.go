package hub

import (
	"context"
	"fmt"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
)

// interfacesHandler serves sparrow.interfaces v1: get answers the canonical
// encoding of the held document with the interface hash given, or not_found.
// Every principal may call it (the fixed grant), so it checks nothing.
func interfacesHandler(h *Hub) session.Handler {
	return session.HandlerFunc(func(ctx context.Context, c *session.ServerCall) (any, error) {
		if c.MethodID() != interfacesiface.MethodGet {
			return nil, &session.Error{Code: status.Unimplemented, Message: fmt.Sprintf("sparrow.interfaces has no method %d", c.MethodID())}
		}
		hash, err := cbor.NewDecoder(c.Request().Input).Bytes()
		if err != nil {
			return nil, &session.Error{Code: status.InvalidArgument, Message: "get takes an interface hash as bytes"}
		}
		h.mu.Lock()
		doc, ok := h.docs.find(hash)
		h.mu.Unlock()
		if !ok {
			return nil, &session.Error{Code: status.NotFound, Message: "the hub holds no interface document with this hash"}
		}
		return nil, c.RespondRaw(ctx, cbor.AppendBytes(nil, doc.enc))
	})
}
