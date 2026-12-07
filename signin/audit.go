package signin

import (
	"context"
	"time"
)

// Values are values by name.
type Values = map[string]any

// Failure is an error as data: a core status code and what went wrong.
type Failure struct {
	Code    uint64
	Message string
	// Reason is a stable dotted code for programs, when there is one.
	Reason string
}

// AuditEntry is one thing done.
type AuditEntry struct {
	Seq     uint64
	At      time.Time
	Actor   string
	Via     string // the node it came through, when not the actor
	Action  string
	Subject string
	Details Values
	Outcome *Failure // nil: it succeeded
}

// Audit is the embedder's record of what was done. Entries are never
// changed.
type Audit interface {
	Record(ctx context.Context, e AuditEntry) (uint64, error)
}
