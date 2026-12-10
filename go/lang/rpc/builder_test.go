package rpc

import (
	"bytes"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
)

func TestBuilderAssignsInOrderWritten(t *testing.T) {
	b := newBuilder("acme.notes", "1.0.0")
	svc := b.Service("Notes")
	note := b.Type(schema.KindStruct, "Note")
	b.Remove(schema.SpaceType) // a removed type keeps its slot
	color := b.Enum("Color", "red", "green")
	notFound := b.ErrorCode("NoteNotFound")
	files := b.Type(schema.KindStruct, "Files")
	files.Flags = schema.StructSparse
	addField(files, 0, "data", schema.ByteStream(), 0)
	addField(note, 0, "id", schema.Named(schema.TypeString), 0)
	addField(note, 1, "pinned", schema.Named(schema.TypeBool), schema.FieldOptional|schema.FieldRemoved)
	addField(note, 2, "color", schema.Named(color.ID), schema.FieldOptional|schema.FieldDeprecated)
	get := svc.Method("getNote", schema.Named(schema.TypeString), schema.Named(note.ID), schema.MethodIdempotent)
	get.Errors = []uint64{5, notFound.ID}
	svc.RemoveMethod()
	upload := svc.Method("upload", schema.Named(files.ID), schema.Named(schema.TypeUnit), 0)
	watch := svc.Method("watch", schema.Named(schema.TypeUnit), schema.Stream(schema.Named(note.ID)), schema.MethodShared)
	other := b.Service("Other")
	fixed := other.MethodAt(10, "fixed", schema.Named(schema.TypeUnit), schema.Named(schema.TypeUnit), 0)
	after := other.Method("after", schema.Named(schema.TypeString), schema.Named(schema.TypeUnit), schema.MethodNotification)

	f, err := b.Build()
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		what      string
		got, want uint64
	}{
		{"service Notes", svc.ID(), 0},
		{"service Other", other.ID(), 1},
		{"type Note", note.ID, 64},
		{"type Color, after the removed slot", color.ID, 66},
		{"type Files", files.ID, 67},
		{"sigil Color.red", color.Values[0], 64},
		{"sigil Color.green", color.Values[1], 65},
		{"sigil NoteNotFound", notFound.ID, 66},
		{"method getNote", get.ID, 0},
		{"method upload, after the removed slot", upload.ID, 2},
		{"method watch", watch.ID, 3},
		{"method fixed", fixed.ID, 10},
		{"method after, after the fixed id", after.ID, 11},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s: id %d, want %d", c.what, c.got, c.want)
		}
	}
	if want := []schema.Retired{{Space: schema.SpaceType, ID: 65}, {Space: schema.SpaceMethod, ID: 1}}; len(f.Retired) != 2 || f.Retired[0] != want[0] || f.Retired[1] != want[1] {
		t.Errorf("retired %v, want %v", f.Retired, want)
	}
	flags := map[string]uint64{}
	for _, s := range f.Services {
		for _, m := range s.Methods {
			flags[m.Name] = m.Flags
		}
	}
	for name, want := range map[string]uint64{
		"getNote": schema.MethodIdempotent,
		"upload":  schema.MethodInputEnd, // Files reaches [4]
		"watch":   schema.MethodShared | schema.MethodOutputEnd,
		"after":   schema.MethodNotification,
	} {
		if flags[name] != want {
			t.Errorf("%s: flags %#x, want %#x", name, flags[name], want)
		}
	}
}

func TestBuilderRejectsTakenIDs(t *testing.T) {
	b := newBuilder("acme.x", "1.0.0")
	b.TypeAt(64, schema.KindStruct, "A")
	b.TypeAt(64, schema.KindStruct, "B")
	b.TypeAt(3, schema.KindStruct, "C")
	if _, err := b.Build(); err == nil {
		t.Fatal("Build: want an error for a type id taken twice and a reserved one")
	}
}

func TestBuilderImplementKeepsShapes(t *testing.T) {
	ib := newBuilder("acme.files", "1.0.0")
	upload := ib.TypeAt(64, schema.KindStruct, "Upload")
	addField(upload, 0, "name", schema.Named(schema.TypeString), 0)
	ib.ServiceAt(0, "Files").MethodAt(0, "put", schema.Named(upload.ID), schema.Named(schema.TypeUnit), 0)
	iface, err := ib.BuildInterface()
	if err != nil {
		t.Fatal(err)
	}

	b := newBuilder("acme.files", "1.0.0")
	if err := b.Implement(iface); err != nil {
		t.Fatal(err)
	}
	// The facet's own definitions come after the interface's.
	if extra := b.Type(schema.KindStruct, "Extra"); extra.ID != 65 {
		t.Errorf("first own type: id %d, want 65", extra.ID)
	}
	if m := b.LookupService("Files").Method("ping", schema.Named(schema.TypeUnit), schema.Named(schema.TypeUnit), 0); m.ID != 1 {
		t.Errorf("first own method: id %d, want 1", m.ID)
	}
	f, err := b.Build()
	if err != nil {
		t.Fatal(err)
	}
	h, _ := iface.Hash()
	if !bytes.Equal(f.Implements, h) {
		t.Error("implements doesn't name the interface hash")
	}
	// Changing a shape the interface fixes is reported.
	b.LookupService("Files").Methods()[0].Output = schema.Named(schema.TypeString)
	if _, err := b.Build(); err == nil {
		t.Error("Build: want a conformance error")
	}
}
