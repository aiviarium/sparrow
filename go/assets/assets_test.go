package assets

import (
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
)

func entry(b []byte, kind, mediaType, name string) Entry {
	return Entry{Hash: Hash(b), Kind: kind, MediaType: mediaType, Size: uint64(len(b)), Name: name}
}

func TestManifestRoundTrip(t *testing.T) {
	icon := []byte("<svg/>")
	m := &Manifest{Assets: []Entry{
		entry(icon, "acme.icons", "image/svg+xml", ""),
		func() Entry {
			e := entry([]byte("more"), "acme.icons", "text/plain", "logo")
			e.Meta = cbor.AppendUint(cbor.AppendText(cbor.AppendMapHead(nil, 1), "width"), 16)
			return e
		}(),
	}}
	b := Encode(m)
	got, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(Encode(got), b) || len(got.Assets) != 2 || got.Assets[1].Name != "logo" || got.Assets[0].Name != "" {
		t.Fatalf("round trip: %+v", got)
	}
	// Two builds of the same assets give the same bytes.
	if !bytes.Equal(Encode(m), b) {
		t.Fatal("encoding is not deterministic")
	}
}

func TestDecodeIgnoresUnknownKeys(t *testing.T) {
	e := entry([]byte("x"), "acme.icons", "text/plain", "")
	// {"assets": [{..., "acme": 1}], "future": true}, keys in canonical order.
	entryBytes := appendEntry(nil, e)
	entryBytes[0]++ // one more pair
	entryBytes = cbor.AppendUint(cbor.AppendText(entryBytes, "acme"), 1)
	b := cbor.AppendMapHead(nil, 2)
	b = cbor.AppendText(b, "assets")
	b = append(cbor.AppendArrayHead(b, 1), entryBytes...)
	b = cbor.AppendBool(cbor.AppendText(b, "future"), true)
	// canonical order of the entry's keys: "acme" sorts before "hash"
	c, err := cbor.Canonical(b, cbor.Options{NoFloats: true})
	if err != nil {
		t.Fatal(err)
	}
	m, err := Decode(c)
	if err != nil || len(m.Assets) != 1 || m.Assets[0].Kind != "acme.icons" {
		t.Fatalf("%+v %v", m, err)
	}
}

func TestDecodeRefuses(t *testing.T) {
	good := entry([]byte("x"), "acme.icons", "text/plain", "")
	with := func(f func(*Entry)) []byte { e := good; f(&e); return Encode(&Manifest{Assets: []Entry{e}}) }
	for name, b := range map[string][]byte{
		"a hash of 32 bytes":  with(func(e *Entry) { e.Hash = e.Hash[1:] }),
		"another hash format": with(func(e *Entry) { e.Hash = append([]byte{2}, e.Hash[1:]...) }),
		"an uppercase kind":   with(func(e *Entry) { e.Kind = "Acme.Icons" }),
		"an empty kind":       with(func(e *Entry) { e.Kind = "" }),
		"no assets key":       cbor.AppendMapHead(nil, 0),
		"not a map":           cbor.AppendArrayHead(nil, 0),
		"over 1 MiB":          append([]byte{0xa1, 0x66, 'a', 's', 's', 'e', 't', 's', 0x80}, make([]byte, MaxManifest)...),
	} {
		if _, err := Decode(b); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// Not in Core Deterministic Encoding: "kind" before "hash".
	var e []byte
	e = cbor.AppendMapHead(e, 4)
	e = cbor.AppendText(cbor.AppendText(e, "kind"), good.Kind)
	e = cbor.AppendBytes(cbor.AppendText(e, "hash"), good.Hash)
	e = cbor.AppendText(cbor.AppendText(e, "mediaType"), good.MediaType)
	e = cbor.AppendUint(cbor.AppendText(e, "size"), good.Size)
	b := append(cbor.AppendText(cbor.AppendMapHead(nil, 1), "assets"), cbor.AppendArrayHead(nil, 1)...)
	if _, err := Decode(append(b, e...)); err == nil {
		t.Error("a manifest out of canonical order accepted")
	}
	// A size that is a text string.
	e = cbor.AppendMapHead(nil, 4)
	e = cbor.AppendBytes(cbor.AppendText(e, "hash"), good.Hash)
	e = cbor.AppendText(cbor.AppendText(e, "kind"), good.Kind)
	e = cbor.AppendText(cbor.AppendText(e, "mediaType"), good.MediaType)
	e = cbor.AppendText(cbor.AppendText(e, "size"), "1")
	if _, err := Decode(append(b, e...)); err == nil {
		t.Error("a size that is text accepted")
	}
}

func TestFacetReference(t *testing.T) {
	m := Encode(&Manifest{})
	facet := func(ann ...[]byte) *schema.Facet {
		f := &schema.Facet{Name: "acme.notes", Annotations: schema.Annotations{}}
		if len(ann) > 0 {
			f.Annotations[Annotation] = ann[0]
		}
		return f
	}
	if h, ok, err := ManifestHash(facet(cbor.AppendBytes(nil, Hash(m)))); err != nil || !ok || !bytes.Equal(h, Hash(m)) {
		t.Fatalf("%x %v %v", h, ok, err)
	}
	if _, ok, err := ManifestHash(facet()); ok || err != nil {
		t.Fatalf("a facet with no assets: %v %v", ok, err)
	}
	for name, raw := range map[string][]byte{
		"text":            cbor.AppendText(nil, "hash"),
		"32 bytes":        cbor.AppendBytes(nil, make([]byte, 32)),
		"another format":  cbor.AppendBytes(nil, append([]byte{2}, make([]byte, 32)...)),
		"trailing bytes":  append(cbor.AppendBytes(nil, Hash(m)), 0),
		"not a hash type": cbor.AppendUint(nil, 1),
	} {
		if CheckFacet(facet(raw)) == nil {
			t.Errorf("%s: a malformed reference accepted", name)
		}
	}
}

func TestDirFindsFilesByContent(t *testing.T) {
	dir := t.TempDir()
	a, b := []byte("first file"), []byte("second file")
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	// The names do not matter: a file is found by the hash of its bytes.
	for p, content := range map[string][]byte{"x.bin": a, "nested/whatever": b} {
		if err := os.WriteFile(filepath.Join(dir, p), content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	d := &Dir{Path: dir}
	ctx := context.Background()
	for _, want := range [][]byte{a, b} {
		if got, ok := d.Open(ctx, Hash(want)); !ok || !bytes.Equal(got, want) {
			t.Fatalf("%q: %q %v", want, got, ok)
		}
	}
	if _, ok := d.Open(ctx, Hash([]byte("absent"))); ok {
		t.Fatal("found a file that is not there")
	}
	// A file that appears later is found at the next lookup after the
	// index is a second old.
	late := []byte("late file")
	if err := os.WriteFile(filepath.Join(dir, "late"), late, 0o644); err != nil {
		t.Fatal(err)
	}
	d.scanned = time.Now().Add(-2 * time.Second)
	if got, ok := d.Open(ctx, Hash(late)); !ok || !bytes.Equal(got, late) {
		t.Fatal("a new file is not found")
	}
}

// countingSource is a Source that counts its lookups and may serve wrong bytes.
type countingSource struct {
	files map[string][]byte
	opens int
}

func (s *countingSource) Open(_ context.Context, hash []byte) ([]byte, bool) {
	s.opens++
	b, ok := s.files[string(hash)]
	return b, ok
}

func TestReaderChecksWhatTheSourceGives(t *testing.T) {
	good := []byte("good")
	big := bytes.Repeat([]byte{1}, MaxAsset+1)
	src := &countingSource{files: map[string][]byte{
		string(Hash(good)):      good,
		string(Hash([]byte{9})): []byte("not the bytes of this hash"),
		string(Hash(big)):       big,
	}}
	r := NewReader(src)
	ctx := context.Background()
	if b, ok := r.Open(ctx, Hash(good)); !ok || !bytes.Equal(b, good) {
		t.Fatal("good bytes refused")
	}
	if _, ok := r.Open(ctx, Hash([]byte{9})); ok {
		t.Fatal("bytes that do not have the hash served")
	}
	if _, ok := r.Open(ctx, Hash(big)); ok {
		t.Fatal("an asset over 16 MiB served")
	}
	if _, ok := (*Reader)(nil).Open(ctx, Hash(good)); ok {
		t.Fatal("a nil Reader holds an asset")
	}
	if _, _, found := NewReader(nil).Manifest(ctx, Hash(good)); found {
		t.Fatal("a Reader with no source holds a manifest")
	}
}

func TestReaderManifests(t *testing.T) {
	m := Encode(&Manifest{Assets: []Entry{entry([]byte("f"), "acme.icons", "text/plain", "f")}})
	notManifest := []byte("not a manifest")
	src := &countingSource{files: map[string][]byte{string(Hash(m)): m, string(Hash(notManifest)): notManifest}}
	r := NewReader(src)
	ctx := context.Background()

	got, valid, found := r.Manifest(ctx, Hash(m))
	if !found || !valid || len(got.Assets) != 1 {
		t.Fatalf("%+v %v %v", got, valid, found)
	}
	r.Manifest(ctx, Hash(m))
	if src.opens != 1 {
		t.Fatalf("a manifest is read once, the source was opened %d times", src.opens)
	}

	// Obtainable but not valid: found, and cached like any other.
	if _, valid, found := r.Manifest(ctx, Hash(notManifest)); !found || valid {
		t.Fatalf("an invalid manifest: valid %v found %v", valid, found)
	}

	// Unobtainable: not found, and not remembered, so a later request tries again.
	late := Encode(&Manifest{})
	if _, _, found := r.Manifest(ctx, Hash(late)); found {
		t.Fatal("found a manifest the source does not hold")
	}
	src.files[string(Hash(late))] = late
	if _, valid, found := r.Manifest(ctx, Hash(late)); !found || !valid {
		t.Fatal("not found once the source holds it")
	}
}

// FuzzManifest feeds Decode arbitrary bytes and manifests built from them.
// Whatever it accepts is what Encode writes back, up to keys it ignores, and
// decodes again to the same entries.
func FuzzManifest(f *testing.F) {
	f.Add(Encode(&Manifest{}))
	f.Add(Encode(&Manifest{Assets: []Entry{entry([]byte("x"), "acme.icons", "text/plain", "n")}}))
	f.Add([]byte{0xa1, 0x66, 'a', 's', 's', 'e', 't', 's', 0x80})
	f.Add([]byte{0xa0})
	f.Fuzz(func(t *testing.T, b []byte) {
		m, err := Decode(b)
		if err != nil {
			return
		}
		again, err := Decode(Encode(m))
		if err != nil {
			t.Fatalf("a decoded manifest does not encode to a valid one: %v", err)
		}
		if len(again.Assets) != len(m.Assets) {
			t.Fatal("entries lost in the round trip")
		}
		for i := range m.Assets {
			a, b := m.Assets[i], again.Assets[i]
			if !bytes.Equal(a.Hash, b.Hash) || a.Kind != b.Kind || a.MediaType != b.MediaType || a.Size != b.Size || a.Name != b.Name {
				t.Fatalf("entry %d changed: %+v, %+v", i, a, b)
			}
		}
	})
}

// get_asset's input is what the facet's own codec makes of a struct holding the
// hash as text, and anything else is refused.
func TestGetAssetInput(t *testing.T) {
	f := Facet(schema.FirstFreeFacetID)
	if err := f.Seal(); err != nil {
		t.Fatal(err)
	}
	m := &f.Services[0].Methods[0]
	if f.Name != FacetName || m.ID != MethodGetAsset || m.Name != "get_asset" || m.Output != schema.Named(schema.TypeBytes) {
		t.Fatalf("the facet is %s with %+v", f.Name, m)
	}
	c, err := value.New(f)
	if err != nil {
		t.Fatal(err)
	}
	hash := Hash([]byte("an asset"))
	want, err := c.Encode(m.Input, value.Struct{0: base64.RawURLEncoding.EncodeToString(hash)})
	if err != nil || !bytes.Equal(EncodeGetAsset(hash), want) {
		t.Fatalf("encoded %x, the codec makes %x (%v)", EncodeGetAsset(hash), want, err)
	}
	if got, err := DecodeGetAsset(want); err != nil || !bytes.Equal(got, hash) {
		t.Fatalf("decoded %x, %v", got, err)
	}
	for _, bad := range [][]byte{nil, cbor.AppendText(nil, "x"), cbor.AppendArrayHead(nil, 0),
		cbor.AppendText(cbor.AppendArrayHead(nil, 1), "not a hash"),
		cbor.AppendText(cbor.AppendArrayHead(nil, 1), base64.RawURLEncoding.EncodeToString([]byte("short")))} {
		if _, err := DecodeGetAsset(bad); err == nil {
			t.Errorf("accepted %x", bad)
		}
	}
}
