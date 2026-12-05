package hub

import (
	"sync"
	"time"
)

// The values of Options.ClassicalKeys.
const (
	ClassicalKeysAccept = "accept"
	ClassicalKeysRefuse = "refuse"
)

// RefusedClassicalKey is the GoAway message for an Ed25519 key on a hub that
// refuses classical keys.
const RefusedClassicalKey = "this hub refuses classical keys; run `sparrow key upgrade` and grant the new principal"

// classicalLog says at info, at most once a day for each principal, that a
// program signed in with an Ed25519 key, so an administrator sees which
// keys are left to upgrade (sparrow.hub.identity.new_key_type).
type classicalLog struct {
	mu   sync.Mutex
	last map[string]time.Time
}

func (c *classicalLog) note(h *Hub, principal string, now time.Time) {
	c.mu.Lock()
	if c.last == nil {
		c.last = map[string]time.Time{}
	}
	if len(c.last) > 4096 {
		for p, t := range c.last {
			if now.Sub(t) >= 24*time.Hour {
				delete(c.last, p)
			}
		}
	}
	t, seen := c.last[principal]
	due := !seen || now.Sub(t) >= 24*time.Hour
	if due {
		c.last[principal] = now
	}
	c.mu.Unlock()
	if due {
		h.log.Info("a program signed in with a classical Ed25519 key; give it an mldsa65-ed25519 key (sparrow key upgrade)", "principal", principal)
	}
}
