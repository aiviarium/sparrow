package filesiface

import (
	"context"
	"io"
	"sync"
)

// feedMax is how many changes a feed holds for a caller that reads slowly
// before it drops them (sparrow.files.serving.watch_coalesced).
const feedMax = 4096

// Feed is the queue a backend's watch tells its changes through, and the
// adapter reads: it never blocks the watch, tells one `changed` for a file
// that changed again before it was read, and ends with ErrExhausted where
// more changes are waiting than a caller can have been given.
type Feed struct {
	mu      sync.Mutex
	queue   []Change
	changed map[string]bool // the paths of a Changed in queue
	err     error
	done    bool
	wake    chan struct{}
	stop    []func()
}

// NewFeed makes the feed of a watch that ends when ctx does, or the feed is
// closed. A backend adds what it must release with OnClose.
func NewFeed(ctx context.Context) *Feed {
	f := &Feed{changed: map[string]bool{}, wake: make(chan struct{}, 1)}
	context.AfterFunc(ctx, func() { f.Fail(ctx.Err()) })
	return f
}

// OnClose runs fn once the feed has ended, for what the watch holds.
func (f *Feed) OnClose(fn func()) {
	f.mu.Lock()
	if f.done {
		f.mu.Unlock()
		fn()
		return
	}
	f.stop = append(f.stop, fn)
	f.mu.Unlock()
}

// Send adds a change. It never blocks.
func (f *Feed) Send(c Change) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.done {
		return
	}
	if c.Kind == Changed {
		if f.changed[c.Path] {
			return
		}
		f.changed[c.Path] = true
	}
	if len(f.queue) >= feedMax {
		f.finish(Errorf(ErrExhausted, "more than %d changes are waiting for the caller: watch again, and read what changed", feedMax))
		return
	}
	f.queue = append(f.queue, c)
	f.poke()
}

// Fail ends the feed with err, after the changes it holds.
func (f *Feed) Fail(err error) {
	f.mu.Lock()
	f.finish(err)
	f.mu.Unlock()
}

// Close ends the feed.
func (f *Feed) Close() { f.Fail(nil) }

func (f *Feed) finish(err error) {
	if f.done {
		return
	}
	f.done, f.err = true, err
	f.poke()
	stop := f.stop
	f.stop = nil
	go func() {
		for _, fn := range stop {
			fn()
		}
	}()
}

func (f *Feed) poke() {
	select {
	case f.wake <- struct{}{}:
	default:
	}
}

// Next is the next change in the order they came, then, once the feed has
// ended, what it ended with: io.EOF for a close, and ctx's error for a
// context that ended.
func (f *Feed) Next(ctx context.Context) (Change, error) {
	for {
		f.mu.Lock()
		if len(f.queue) > 0 {
			c := f.queue[0]
			f.queue = f.queue[1:]
			if c.Kind == Changed {
				delete(f.changed, c.Path)
			}
			f.mu.Unlock()
			return c, nil
		}
		if f.done {
			err := f.err
			f.mu.Unlock()
			f.poke() // for another reader
			if err == nil {
				err = io.EOF
			}
			return Change{}, err
		}
		f.mu.Unlock()
		select {
		case <-f.wake:
		case <-ctx.Done():
			return Change{}, ctx.Err()
		}
	}
}
