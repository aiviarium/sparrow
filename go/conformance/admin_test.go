package conformance

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/directoryiface"
	"github.com/aiviarium/sparrow/go/filesiface"
	"github.com/aiviarium/sparrow/go/internal/vectors"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/wire"
)

func TestAdmin(t *testing.T) {
	each(t, "admin.json", func(t *testing.T, v vectors.Vector) {
		i := decodeInterfaceField(t, v, "input")
		if err := i.Validate(); err != nil {
			t.Fatal(err)
		}
		cb, _ := i.CanonicalBytes()
		if !bytes.Equal(cb, v.Hex("canonical_cbor")) || !bytes.Equal(cb, v.CBOR("canonical")) {
			t.Fatalf("canonical differs")
		}
		// The library's constructor builds exactly this interface.
		lb, err := adminiface.Interface().CanonicalBytes()
		if err != nil || !bytes.Equal(lb, cb) {
			t.Fatalf("adminiface.Interface() differs from the vector\n got %x\nwant %x", lb, cb)
		}
		if h := adminiface.InterfaceHash(); !bytes.Equal(h, v.Hex("hash")) {
			t.Fatalf("interface hash %x, want %x", h, v.Hex("hash"))
		}
	}, "interface")

	each(t, "admin.json", func(t *testing.T, v vectors.Vector) {
		f := decodeFacetField(t, v, "input")
		if err := f.Validate(); err != nil {
			t.Fatal(err)
		}
		cb, _ := f.CanonicalBytes()
		lb, _ := adminiface.Facet(f.ID).CanonicalBytes()
		if !bytes.Equal(cb, v.Hex("canonical_cbor")) || !bytes.Equal(lb, cb) {
			t.Fatalf("adminiface.Facet differs from the vector")
		}
		if h, _ := f.Hash(); !bytes.Equal(h, v.Hex("facet_hash")) {
			t.Fatalf("facet hash %x", h)
		}
		if hi, _ := f.HashInput(); !bytes.Equal(hi, v.Hex("hash_input_cbor")) {
			t.Fatalf("hash input")
		}
		iface := decodeInterfaceField(t, vector(t, v.String("interface")), "input")
		if err := schema.VerifyImplements(f, iface); err != nil || !v.Bool("expected_conforms") {
			t.Fatalf("implements: %v", err)
		}
	}, "facet")

	codec := codecFor(t, adminiface.Facet(20))
	each(t, "admin.json", func(t *testing.T, v vectors.Vector) {
		cb := v.Hex("cbor")
		if !bytes.Equal(cb, v.CBOR("value")) {
			t.Fatalf("cbor differs from typed JSON value")
		}
		typ := schema.Named(uint64(v.Int("type_id")))
		val, err := codec.Decode(typ, cb)
		if err != nil {
			t.Fatalf("decode with the admin types: %v", err)
		}
		got, err := codec.Encode(typ, val)
		if err != nil || !bytes.Equal(got, cb) {
			t.Fatalf("re-encoded %x, %v\nwant %x", got, err, cb)
		}
		if td := adminiface.Facet(20).Type(typ.ID); td == nil || td.Name != v.String("type_name") {
			t.Fatalf("type name")
		}
	}, "admin_value")

	each(t, "admin.json", func(t *testing.T, v vectors.Vector) {
		m := checkMessageVector(t, v)
		e, ok := m.(*wire.Error)
		if !ok || e.Status != uint64(status.FailedPrecondition) {
			t.Fatalf("want Error(failed_precondition), got %+v", m)
		}
		d, err := codec.Decode(schema.Named(schema.TypeDynamic), e.Details)
		if err != nil {
			t.Fatalf("details: %v", err)
		}
		if dy, ok := d.(value.Dynamic); !ok || dy.Type != adminiface.TypeProblems {
			t.Fatalf("details %+v are not dynamic Problems", d)
		}
	}, "message")
}

func TestSliceValidation(t *testing.T) {
	each(t, "admin.json", func(t *testing.T, v vectors.Vector) {
		if got := hex.EncodeToString(adminiface.InterfaceHash()); got != v.String("admin_interface_hash") {
			t.Fatalf("admin_interface_hash %s, want %s", v.String("admin_interface_hash"), got)
		}
		var hubSlices map[string]*admin.Slice
		v.Into("hub_slices", &hubSlices)
		if len(hubSlices) == 0 {
			t.Fatal("no hub_slices")
		}
		var es []struct {
			Document string          `json:"document"`
			Change   string          `json:"change"`
			Config   json.RawMessage `json:"config"`
			Problems [][]string      `json:"problems"`
		}
		v.Into("entries", &es)
		if len(es) == 0 {
			t.Fatal("no entries")
		}
		for _, e := range es {
			var cfg admin.Config
			if err := json.Unmarshal(e.Config, &cfg); err != nil {
				t.Fatalf("%s: %v", e.Change, err)
			}
			env := admin.ValidateEnv{SecretExists: func(string) bool { return true }}
			if id, ok := strings.CutPrefix(e.Document, "slice:"); ok {
				sl := hubSlices[id]
				if sl == nil {
					t.Fatalf("%s: no slice %q", e.Change, id)
				}
				env.Slice = &admin.SliceEnv{ID: id, Scopes: [][]string{sl.Scope}}
			} else if e.Document != "hub" {
				t.Fatalf("%s: document %q", e.Change, e.Document)
			}
			var got, want []string
			for _, p := range admin.Validate(&cfg, env) {
				got = append(got, strings.Join(p.Path, "/"))
			}
			for _, p := range e.Problems {
				want = append(want, strings.Join(p, "/"))
			}
			sort.Strings(got)
			sort.Strings(want)
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Errorf("%s: %s: problems %v, want %v", e.Document, e.Change, got, want)
			}
		}
	}, "slice_validation_table")
}

func TestMountValidation(t *testing.T) {
	each(t, "admin.json", func(t *testing.T, v vectors.Vector) {
		var secrets map[string]string
		v.Into("secrets", &secrets)
		var sources []string
		v.Into("credential_sources", &sources)
		var es []struct {
			Change   string          `json:"change"`
			Config   json.RawMessage `json:"config"`
			Problems [][]string      `json:"problems"`
		}
		v.Into("entries", &es)
		if len(es) < 8 {
			t.Fatalf("%d entries", len(es))
		}
		env := admin.ValidateEnv{
			SecretExists: func(n string) bool { _, ok := secrets[n]; return ok },
			SecretValue: func(n string) ([]byte, bool) {
				s, ok := secrets[n]
				b, _ := hex.DecodeString(s)
				return b, ok
			},
			CredentialSource: func(n string) bool { return slices.Contains(sources, n) },
		}
		for _, e := range es {
			var cfg admin.Config
			if err := json.Unmarshal(e.Config, &cfg); err != nil {
				t.Fatalf("%s: %v", e.Change, err)
			}
			if again, err := json.Marshal(&cfg); err != nil {
				t.Fatalf("%s: %v", e.Change, err)
			} else {
				var back admin.Config
				if err := json.Unmarshal(again, &back); err != nil || !back.Equal(&cfg) {
					t.Errorf("%s: the JSON form does not round-trip: %v", e.Change, err)
				}
			}
			var got, want []string
			for _, p := range admin.Validate(&cfg, env) {
				got = append(got, strings.Join(p.Path, "/"))
			}
			for _, p := range e.Problems {
				want = append(want, strings.Join(p, "/"))
			}
			sort.Strings(got)
			sort.Strings(want)
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Errorf("%s: problems %v, want %v", e.Change, got, want)
			}
		}
	}, "mount_validation_table")
}

func TestDirectory(t *testing.T) {
	each(t, "directory.json", func(t *testing.T, v vectors.Vector) {
		i := decodeInterfaceField(t, v, "input")
		if err := i.Validate(); err != nil {
			t.Fatal(err)
		}
		cb, _ := i.CanonicalBytes()
		if !bytes.Equal(cb, v.Hex("canonical_cbor")) || !bytes.Equal(cb, v.CBOR("canonical")) {
			t.Fatalf("canonical differs")
		}
		lb, err := directoryiface.Interface().CanonicalBytes()
		if err != nil || !bytes.Equal(lb, cb) {
			t.Fatalf("directoryiface.Interface() differs from the vector\n got %x\nwant %x", lb, cb)
		}
		if h := directoryiface.InterfaceHash(); !bytes.Equal(h, v.Hex("hash")) {
			t.Fatalf("interface hash %x, want %x", h, v.Hex("hash"))
		}
	}, "interface")
}

func TestFiles(t *testing.T) {
	each(t, "files.json", func(t *testing.T, v vectors.Vector) {
		i := decodeInterfaceField(t, v, "input")
		if err := i.Validate(); err != nil {
			t.Fatal(err)
		}
		cb, _ := i.CanonicalBytes()
		if !bytes.Equal(cb, v.Hex("canonical_cbor")) || !bytes.Equal(cb, v.CBOR("canonical")) {
			t.Fatalf("canonical differs")
		}
		lb, err := filesiface.Interface().CanonicalBytes()
		if err != nil || !bytes.Equal(lb, cb) {
			t.Fatalf("filesiface.Interface() differs from the vector\n got %x\nwant %x", lb, cb)
		}
		if h := filesiface.InterfaceHash(); !bytes.Equal(h, v.Hex("hash")) {
			t.Fatalf("interface hash %x, want %x", h, v.Hex("hash"))
		}
	}, "interface")
}
