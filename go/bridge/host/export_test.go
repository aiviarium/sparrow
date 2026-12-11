package host

import "time"

// Sweep runs the idle sweep as of now.
func (h *Host) Sweep(now time.Time) { h.sweep(now) }

// Open is how many sessions are pooled and how many calls are open on them.
func (h *Host) Open() (sessions, calls int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, p := range h.pool {
		calls += p.users
	}
	return len(h.pool), calls
}

// Idle is how long a session may go without a call.
const Idle = idle
