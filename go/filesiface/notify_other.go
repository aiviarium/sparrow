//go:build !linux

package filesiface

import (
	"context"
	"os"

	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
)

// Notify is not there but on Linux: a backend elsewhere watches its own way.
func Notify(context.Context, func(string) (*os.File, error), string, bool) (*Feed, error) {
	return nil, &session.Error{Code: status.Unimplemented, Message: "this system tells no changes of files"}
}

func isTemp(string) bool { return false }
