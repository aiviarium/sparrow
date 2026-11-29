package schema

import (
	"bytes"
	"testing"

	"github.com/aiviarium/sparrow/go/cbor"
)

// copies returns n facets with base()'s definition under IDs 16, 17, ...
func copies(n int) []Facet {
	out := make([]Facet, n)
	for i := range out {
		f := base()
		f.ID = uint64(16 + i)
		f.Name = "node-" + string(rune('a'+i)) + ".notes"
		out[i] = *f
	}
	return out
}

func TestSealShares(t *testing.T) {
	a, b := base(), base()
	b.ID, b.Name = 17, "acme.copy"
	if err := a.Seal(); err != nil {
		t.Fatal(err)
	}
	if err := b.Seal(); err != nil {
		t.Fatal(err)
	}
	if !a.Sealed() || !b.Sealed() || &a.Types[0] != &b.Types[0] || !a.SameDefinition(b) {
		t.Fatal("equal definitions are not shared")
	}
	ha, _ := a.Hash()
	hb, _ := base().Hash()
	if !bytes.Equal(ha, hb) {
		t.Fatal("sealing changed the facet hash")
	}
	// A renamed copy stays sealed; a reassigned definition field does not.
	c := *a
	c.ID, c.Name = 30, "acme.third"
	if !c.Sealed() {
		t.Fatal("a renamed copy is not sealed")
	}
	c.Version = "1.1.0"
	if c.Sealed() {
		t.Fatal("a copy with another version still counts as sealed")
	}
	if h, _ := c.Hash(); bytes.Equal(h, ha) {
		t.Fatal("the hash of a changed copy is stale")
	}
	// Clone is modifiable and not sealed.
	d := a.Clone()
	d.Types[0].Name = "Other"
	if d.Sealed() || a.Types[0].Name == "Other" {
		t.Fatal("Clone shares the definition")
	}
	// Derived values are computed once per definition.
	n := 0
	mk := func(*Facet) (any, error) { n++; return n, nil }
	x, _ := a.Derived("k", mk)
	y, _ := b.Derived("k", mk)
	if x != y || n != 1 {
		t.Fatalf("Derived ran %d times", n)
	}
}

func TestFacetReferences(t *testing.T) {
	fs := copies(3)
	other := base()
	other.ID, other.Name, other.Version = 20, "acme.other", "2.0.0"
	s := &Schema{Format: Format, Name: "hub", Version: "1", Facets: append(fs, *other), Annotations: Annotations{}}
	b, err := s.CanonicalBytes()
	if err != nil {
		t.Fatal(err)
	}
	// Facets 17 and 18 are written as [id, name, 16].
	d := cbor.NewDecoder(b)
	_, _ = d.ArrayHead()
	_, _ = d.Uint()
	_, _ = d.Text()
	_, _ = d.Text()
	n, _ := d.ArrayHead()
	var lens []int
	for i := 0; i < n; i++ {
		m, _ := d.ArrayHead()
		lens = append(lens, m)
		for j := 0; j < m; j++ {
			_ = d.Skip()
		}
	}
	if len(lens) != 4 || lens[0] != 9 || lens[1] != 3 || lens[2] != 3 || lens[3] != 9 {
		t.Fatalf("facet arrays %v, want [9 3 3 9]", lens)
	}
	got, err := DecodeSchema(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Validate(); err != nil {
		t.Fatal(err)
	}
	h1, _ := s.Hash()
	h2, _ := got.Hash()
	if !bytes.Equal(h1, h2) {
		t.Fatal("the schema hash changed")
	}
	if &got.Facets[0].Types[0] != &got.Facets[2].Types[0] || got.Facets[2].Name != "node-c.notes" || got.Facets[2].ID != 18 {
		t.Fatal("a reference does not share the definition it names")
	}
	// A reference to a facet not listed before it is refused.
	bad := cbor.AppendArrayHead(nil, 5)
	bad = cbor.AppendUint(bad, Format)
	bad = cbor.AppendText(cbor.AppendText(bad, "x"), "1")
	bad = cbor.AppendArrayHead(bad, 1)
	bad = cbor.AppendUint(cbor.AppendText(cbor.AppendUint(cbor.AppendArrayHead(bad, 3), 17), "a.b"), 16)
	bad = cbor.AppendMapHead(bad, 0)
	if _, err := DecodeSchema(bad); code(err) != CodeUnknownFacet {
		t.Fatalf("dangling reference: %v", err)
	}
}

func TestDeltaReferences(t *testing.T) {
	st, err := NewState(&Schema{Format: Format, Name: "hub", Version: "1", Facets: copies(1), Annotations: Annotations{}})
	if err != nil {
		t.Fatal(err)
	}
	more := copies(3)
	nw := &Schema{Format: Format, Name: "hub", Version: "1", Facets: more, Annotations: Annotations{}}
	d, err := Diff(st.Schema(), nw)
	if err != nil {
		t.Fatal(err)
	}
	full, _ := d.Encode()
	raw, err := st.EncodeDelta(d)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) >= len(full)/2 {
		t.Fatalf("a delta of two copies is %d bytes (%d without references)", len(raw), len(full))
	}
	// Without the base, the references cannot be resolved.
	if _, err := DecodeDelta(raw); code(err) != CodeUnknownFacet {
		t.Fatalf("decoded without the base: %v", err)
	}
	got, err := st.DecodeDelta(raw)
	if err != nil {
		t.Fatal(err)
	}
	n, err := st.Apply(got)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := nw.Hash()
	if h, _ := n.Hash(); !bytes.Equal(h, want) {
		t.Fatal("hash after the delta")
	}
	sc := n.Schema()
	if &sc.Facets[0].Types[0] != &sc.Facets[2].Types[0] {
		t.Fatal("the state does not share the definition")
	}
}
