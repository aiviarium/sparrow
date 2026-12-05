package hub

import (
	"context"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// TicketAuth accepts a Web Profile ticket in Hello and AuthRefresh as
// ["bearer", ticket] (sparrow.web.tickets), once. The session ends with the login session
// the ticket names unless AuthRefresh extends it.
func TicketAuth(t *web.Tickets) func(context.Context, *wire.Hello) (Actor, error) {
	return func(ctx context.Context, h *wire.Hello) (Actor, error) {
		if h.Auth == nil || h.Auth.Scheme != "bearer" {
			return Actor{}, &session.Error{Code: status.Unauthenticated, Message: "a ticket is presented as [\"bearer\", ticket]"}
		}
		tok, err := cbor.NewDecoder(h.Auth.Credentials).Text()
		if err != nil {
			return Actor{}, &session.Error{Code: status.Unauthenticated, Message: "a ticket is a text string"}
		}
		c, err := t.Verify(tok)
		if err != nil {
			return Actor{}, &session.Error{Code: status.Unauthenticated, Message: err.Error()}
		}
		return Actor{Principal: c.Subject, Groups: c.Groups, LoginSession: c.LoginSession, Expires: c.SessionExpiresAt()}, nil
	}
}
