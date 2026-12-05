package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
)

func TestSchemaEventsNameRemovedFacets(t *testing.T) {
	old, err := schema.NewState(&schema.Schema{Format: schema.Format, Name: "hub", Version: "1", Facets: []schema.Facet{{ID: 16, Name: "demo.gone", Version: "1.0.0"}}})
	if err != nil {
		t.Fatal(err)
	}
	at := time.Unix(0, 0)
	got := schemaEvents(at, &session.PeerSchemaUpdate{Epoch: 3, Old: old, Delta: schema.Delta{
		{Op: schema.OpPut, Facet: &schema.Facet{ID: 17, Name: "demo.new", Version: "1.2.0"}},
		{Op: schema.OpRemove, FacetID: 16},
		{Op: schema.OpAnnotations},
	}})
	want := []schemaEvent{
		{Time: at, Op: "put", Facet: "demo.new", Version: "1.2.0", Epoch: 3},
		{Time: at, Op: "remove", Facet: "demo.gone", Epoch: 3},
		{Time: at, Op: "annotations", Epoch: 3},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestWriteEvent(t *testing.T) {
	var b bytes.Buffer
	e := schemaEvent{Time: time.Unix(0, 0).UTC(), Op: "remove", Facet: "demo.gone"}
	writeEvent(&b, e, true)
	if !strings.Contains(b.String(), `"op":"remove","facet":"demo.gone"`) {
		t.Errorf("JSON: %s", b.String())
	}
	b.Reset()
	writeEvent(&b, e, false)
	if !strings.HasSuffix(b.String(), " - demo.gone\n") {
		t.Errorf("text: %q", b.String())
	}
}
