package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
)

// schemaEvent is one line of "sparrow watch": a facet the hub offers now
// (at the start), one it added, replaced or removed, or new annotations.
type schemaEvent struct {
	Time    time.Time `json:"time"`
	Op      string    `json:"op"` // "facet", "put", "remove", "annotations", "closed"
	Facet   string    `json:"facet,omitempty"`
	Version string    `json:"version,omitempty"`
	Epoch   uint64    `json:"epoch,omitempty"`
	Reason  string    `json:"reason,omitempty"`
}

// schemaEvents are the events of an applied update: removals are named
// from the schema before it, since the delta carries only the facet's ID.
func schemaEvents(now time.Time, u *session.PeerSchemaUpdate) []schemaEvent {
	names := map[uint64]string{}
	if u.Old != nil {
		for _, f := range u.Old.Schema().Facets {
			names[f.ID] = f.Name
		}
	}
	var out []schemaEvent
	for _, op := range u.Delta {
		e := schemaEvent{Time: now, Epoch: u.Epoch}
		switch op.Op {
		case schema.OpPut:
			e.Op, e.Facet, e.Version = "put", op.Facet.Name, op.Facet.Version
		case schema.OpRemove:
			e.Op, e.Facet = "remove", names[op.FacetID]
		case schema.OpAnnotations:
			e.Op = "annotations"
		default:
			continue
		}
		out = append(out, e)
	}
	return out
}

// writeEvent prints an event as a JSON line, or for people.
func writeEvent(w io.Writer, e schemaEvent, asJSON bool) {
	if asJSON {
		_ = json.NewEncoder(w).Encode(e)
		return
	}
	at := e.Time.Format("15:04:05.000")
	switch e.Op {
	case "facet":
		fmt.Fprintf(w, "%s   %-32s %s\n", at, e.Facet, e.Version)
	case "put":
		fmt.Fprintf(w, "%s + %-32s %s\n", at, e.Facet, e.Version)
	case "remove":
		fmt.Fprintf(w, "%s - %s\n", at, e.Facet)
	case "annotations":
		fmt.Fprintf(w, "%s ~ annotations (epoch %d)\n", at, e.Epoch)
	case "closed":
		fmt.Fprintf(w, "%s closed: %s\n", at, e.Reason)
	}
}

// watchMain is "sparrow watch": the facets the hub offers now, then each
// change to them as it happens, until the session ends or is interrupted.
func watchMain(args []string) {
	fs := flag.NewFlagSet("sparrow watch", flag.ExitOnError)
	var h hubFlags
	h.register(fs)
	asJSON := fs.Bool("json", false, "print one JSON object per line")
	_ = fs.Parse(args)
	ctx, cancel := cmdContext(0)
	defer cancel()
	var mu sync.Mutex
	emit := func(e schemaEvent) {
		mu.Lock()
		defer mu.Unlock()
		writeEvent(os.Stdout, e, *asJSON)
	}
	// Updates that come before the first schema is printed wait for it.
	ready := make(chan struct{})
	dctx, dcancel := context.WithCancel(ctx)
	if h.timeout > 0 {
		dctx, dcancel = context.WithTimeout(ctx, h.timeout)
	}
	c, err := h.connectWith(dctx, func(cfg *session.Config) {
		cfg.OnPeerSchemaUpdate = func(_ context.Context, _ *session.Session, u *session.PeerSchemaUpdate) error {
			<-ready
			for _, e := range schemaEvents(time.Now(), u) {
				emit(e)
			}
			return nil
		}
	})
	dcancel()
	if err != nil {
		die(err)
	}
	defer c.close()
	facets := append([]schema.Facet(nil), c.schema().Facets...)
	sort.Slice(facets, func(i, j int) bool { return facets[i].Name < facets[j].Name })
	now := time.Now()
	for _, f := range facets {
		emit(schemaEvent{Time: now, Op: "facet", Facet: f.Name, Version: f.Version})
	}
	close(ready)
	select {
	case <-ctx.Done():
	case <-c.s.Done():
		emit(schemaEvent{Time: time.Now(), Op: "closed", Reason: fmt.Sprint(c.s.Err())})
		os.Exit(1)
	}
}
