package schema

import (
	"bytes"
	"testing"

	"github.com/aiviarium/sparrow/go/cbor"
)

func docIface(name string) *Interface {
	return &Interface{Name: name, Version: "1.0.0", Types: []TypeDef{}, Sigils: []Sigil{},
		Services: []Service{{ID: 0, Name: "S", Annotations: Annotations{}, Methods: []Method{
			{ID: 0, Name: "m", Input: Named(TypeUnit), Output: Named(TypeString), Errors: []uint64{}, Annotations: Annotations{}},
		}}}}
}

func TestInterfaceDocumentsRoundTrip(t *testing.T) {
	a, b := docIface("acme.a"), docIface("acme.b")
	raw, err := EncodeInterfaceDocuments([]*Interface{a, b, a})
	if err != nil {
		t.Fatal(err)
	}
	got := DecodeInterfaceDocuments(raw)
	if len(got) != 2 {
		t.Fatalf("%d entries, want 2 (no duplicates)", len(got))
	}
	ha, hb := Hash(got[0]), Hash(got[1])
	if bytes.Compare(ha, hb) >= 0 {
		t.Fatal("entries are not sorted by interface hash")
	}
	// The order of the input doesn't matter.
	again, _ := EncodeInterfaceDocuments([]*Interface{b, a})
	if !bytes.Equal(raw, again) {
		t.Fatal("the encoding depends on the order")
	}
	for _, e := range got {
		i, err := DecodeInterface(e)
		if err != nil {
			t.Fatal(err)
		}
		if cb, _ := i.CanonicalBytes(); !bytes.Equal(cb, e) {
			t.Fatal("an entry is not canonical")
		}
	}
	if empty, _ := EncodeInterfaceDocuments(nil); !bytes.Equal(empty, cbor.AppendArrayHead(nil, 0)) {
		t.Fatalf("%x", empty)
	}
}

func TestDecodeInterfaceDocumentsSkips(t *testing.T) {
	b := cbor.AppendArrayHead(nil, 4)
	b = cbor.AppendBytes(b, []byte{1, 2})
	b = cbor.AppendText(b, "not bytes")
	b = cbor.AppendArrayHead(b, 1)
	b = cbor.AppendUint(b, 7)
	b = cbor.AppendBytes(b, []byte{3})
	got := DecodeInterfaceDocuments(b)
	if len(got) != 2 || !bytes.Equal(got[0], []byte{1, 2}) || !bytes.Equal(got[1], []byte{3}) {
		t.Fatalf("%x", got)
	}
	for _, bad := range [][]byte{nil, {}, cbor.AppendText(nil, "x"), {0x82, 0x41}} {
		_ = DecodeInterfaceDocuments(bad) // never panics
	}
}
