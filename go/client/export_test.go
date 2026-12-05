package client

import (
	"context"
	"time"

	"github.com/aiviarium/sparrow/go/session"
)

// The timing knobs the external tests of this package turn.
var (
	TokenTimeout = &tokenTimeout
	BackoffBase  = &backoffBase
)

// Keeper is the session keeper, for the tests that drive it directly.
type Keeper struct{ k *keeper }

// NewKeeper returns a keeper with a status channel of 4.
func NewKeeper() *Keeper { return &Keeper{&keeper{statuses: make(chan time.Time, 4)}} }

// Run runs the keeper until ctx or the session ends.
func (k *Keeper) Run(ctx context.Context, sess *session.Session, ticket func(context.Context, bool) (string, error), exp time.Time) {
	k.k.run(ctx, sess, ticket, exp)
}

// Report sends the keeper a status report, as AuthStatus does.
func (k *Keeper) Report(exp time.Time) { k.k.statuses <- exp }
