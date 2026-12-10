package conformance

import (
	"bytes"
	"testing"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/internal/vectors"
	"github.com/aiviarium/sparrow/go/nodesiface"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// hubFacet is how the library builds the interface and the facet of one of
// the hub's own facets.
type hubFacet struct {
	iface func() *schema.Interface
	hash  func() []byte
	facet func(id uint64) *schema.Facet
}

func hubFacetLib(t *testing.T, name string) hubFacet {
	switch name {
	case interfacesiface.FacetName:
		return hubFacet{interfacesiface.Interface, interfacesiface.InterfaceHash, interfacesiface.Facet}
	case nodesiface.FacetName:
		return hubFacet{nodesiface.Interface, nodesiface.InterfaceHash, nodesiface.Facet}
	case viewsiface.FacetName:
		return hubFacet{viewsiface.Interface, viewsiface.InterfaceHash, viewsiface.Facet}
	}
	t.Fatalf("no library definition of %q", name)
	return hubFacet{}
}

// eachHubFacet runs fn on the vectors of the hub's own facets: those of
// hubfacets.json and of views.json.
func eachHubFacet(t *testing.T, fn func(*testing.T, vectors.Vector), ty string) {
	for _, file := range []string{"hubfacets.json", "views.json"} {
		each(t, file, fn, ty)
	}
}

// The interfaces of the hub's own facets, as the library builds them.
func TestHubFacets(t *testing.T) {
	eachHubFacet(t, func(t *testing.T, v vectors.Vector) {
		i := decodeInterfaceField(t, v, "input")
		if err := i.Validate(); err != nil {
			t.Fatal(err)
		}
		cb, _ := i.CanonicalBytes()
		if !bytes.Equal(cb, v.Hex("canonical_cbor")) || !bytes.Equal(cb, v.CBOR("canonical")) {
			t.Fatalf("canonical differs")
		}
		lib := hubFacetLib(t, i.Name)
		lb, err := lib.iface().CanonicalBytes()
		if err != nil || !bytes.Equal(lb, cb) {
			t.Fatalf("the library's interface document differs from the vector\n got %x\nwant %x", lb, cb)
		}
		if h := lib.hash(); !bytes.Equal(h, v.Hex("hash")) {
			t.Fatalf("interface hash %x, want %x", h, v.Hex("hash"))
		}
	}, "interface")

	eachHubFacet(t, func(t *testing.T, v vectors.Vector) {
		f := decodeFacetField(t, v, "input")
		if err := f.Validate(); err != nil {
			t.Fatal(err)
		}
		cb, _ := f.CanonicalBytes()
		lb, _ := hubFacetLib(t, f.Name).facet(f.ID).CanonicalBytes()
		if !bytes.Equal(cb, v.Hex("canonical_cbor")) || !bytes.Equal(lb, cb) {
			t.Fatalf("the library's facet differs from the vector")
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
}

// hub.interface_documents.cases: the documents a hub gains from a node's
// schema and the facets it admits.
func TestInterfaceDocuments(t *testing.T) {
	each(t, "hub.json", func(t *testing.T, v vectors.Vector) {
		var ifaces []struct {
			Name string `json:"name"`
			CBOR string `json:"canonical_cbor"`
			Hash string `json:"hash"`
		}
		var facets []struct {
			Name       string  `json:"name"`
			CBOR       string  `json:"canonical_cbor"`
			Implements *string `json:"implements"`
		}
		var entries []struct {
			Claims     string   `json:"claims"`
			Annotation *string  `json:"annotation_cbor"`
			Before     []string `json:"held_before"`
			Result     string   `json:"acme_charts"`
			Implements *string  `json:"implements"`
			After      []string `json:"held_after"`
			Note       string   `json:"note"`
		}
		v.Into("interfaces", &ifaces)
		v.Into("facets", &facets)
		v.Into("entries", &entries)
		if len(ifaces) == 0 || len(facets) == 0 || len(entries) == 0 {
			t.Fatal("no entries")
		}
		docs := map[string][]byte{}
		hashOf := map[string]string{}
		for _, i := range ifaces {
			b := vectors.MustHex(i.CBOR)
			di, err := schema.DecodeInterface(b)
			if err != nil || di.Validate() != nil {
				t.Fatalf("interface %s: %v", i.Name, err)
			}
			if h, _ := di.Hash(); !bytes.Equal(h, vectors.MustHex(i.Hash)) {
				t.Fatalf("interface %s: hash", i.Name)
			}
			docs[i.Name], hashOf[string(vectors.MustHex(i.Hash))] = b, i.Name
		}
		facet := map[string]*schema.Facet{}
		for _, f := range facets {
			df, err := schema.DecodeFacet(vectors.MustHex(f.CBOR))
			if err != nil {
				t.Fatalf("facet %s: %v", f.Name, err)
			}
			facet[f.Name] = df
		}
		for _, e := range entries {
			var held [][]byte
			for _, n := range e.Before {
				held = append(held, docs[n])
			}
			sc := &schema.Schema{Format: schema.Format, Name: "acme", Version: "1", Annotations: schema.Annotations{},
				Facets: []schema.Facet{*facet[e.Claims]}}
			if e.Annotation != nil {
				sc.Annotations[schema.InterfaceDocumentsAnnotation] = cbor.Raw(vectors.MustHex(*e.Annotation))
			}
			quarantined, after := hub.CheckInterfaceClaims(held, sc)
			_, got := quarantined["acme.charts"]
			if got != (e.Result == "quarantined") {
				t.Errorf("%s (%s): acme.charts is %v, want %s", e.Claims, e.Note, quarantined, e.Result)
			}
			if got && e.Implements != nil && !bytes.Equal(sc.Facets[0].Implements, vectors.MustHex(*e.Implements)) {
				t.Errorf("%s (%s): implements %x", e.Claims, e.Note, sc.Facets[0].Implements)
			}
			var names []string
			for _, h := range after {
				names = append(names, hashOf[string(h)])
			}
			if !equalStrings(names, e.After) {
				t.Errorf("%s (%s): held after %v, want %v", e.Claims, e.Note, names, e.After)
			}
		}
	}, "interface_documents_table")
}

// hub.offline.cases: which listed facets are offline.
func TestOfflineFacets(t *testing.T) {
	each(t, "hub.json", func(t *testing.T, v vectors.Vector) {
		var entries []struct {
			Facet     string `json:"facet"`
			Situation string `json:"situation"`
			Kind      string `json:"kind"`
			LinkReady bool   `json:"link_ready"`
			Upstream  string `json:"upstream"`
			Offline   bool   `json:"offline"`
		}
		v.Into("entries", &entries)
		if len(entries) < 9 {
			t.Fatal("the canonical cases")
		}
		for _, e := range entries {
			imported := e.Kind == "peer" || e.Kind == "mount"
			got := hub.OfflineFacet(e.Kind == "own", e.LinkReady, imported, e.Upstream == "reports_offline")
			if got != e.Offline {
				t.Errorf("%s (%s): offline %v, want %v", e.Facet, e.Situation, got, e.Offline)
			}
		}
	}, "offline_table")
}

// hub.mounts.cases: the facets a mount lists, and the outcomes of calls
// through it.
func TestMounts(t *testing.T) {
	each(t, "hub.json", func(t *testing.T, v vectors.Vector) {
		link := v.String("link_id")
		var entries []struct {
			Upstream string  `json:"upstream"`
			Listed   *string `json:"listed"`
		}
		v.Into("entries", &entries)
		if len(entries) < 6 {
			t.Fatal("the canonical cases")
		}
		for _, e := range entries {
			got, ok := hub.MountImportName(link, e.Upstream)
			if ok != (e.Listed != nil) || (ok && got != *e.Listed) {
				t.Errorf("%s: listed as %q (%v), want %v", e.Upstream, got, ok, e.Listed)
			}
		}
	}, "mount_imports_table")

	each(t, "hub.json", func(t *testing.T, v vectors.Vector) {
		type grant struct{ Principal, Target, Level string }
		var mounting, upstream []grant
		v.Into("grants", &mounting)
		v.Into("upstream_grants", &upstream)
		toGrants := func(gs []grant) []admin.Grant {
			var out []admin.Grant
			for _, g := range gs {
				lv, err := admin.ParseLevel(g.Level)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, admin.Grant{Principal: g.Principal, Target: g.Target, Level: lv})
			}
			return out
		}
		var entries []struct {
			Caller string `json:"caller"`
			Acting []struct {
				Principal string `json:"principal"`
				ViaPeer   bool   `json:"via_peer"`
			} `json:"acting"`
			Needs   string `json:"needs"`
			Outcome string `json:"outcome"`
		}
		v.Into("entries", &entries)
		if len(entries) < 6 {
			t.Fatal("the canonical cases")
		}
		for _, e := range entries {
			m := &schema.Method{Name: "m", Annotations: schema.Annotations{}}
			if e.Needs == "manage" {
				m.Annotations[adminiface.LevelAnnotation] = cbor.AppendText(nil, "manage")
			}
			var actors []hub.Actor
			for _, a := range e.Acting {
				actors = append(actors, hub.Actor{Principal: a.Principal, ViaPeer: a.ViaPeer})
			}
			got := "mounting_hub_denies"
			if hub.MountCallForwarded(toGrants(mounting), actors, v.String("facet"), m) {
				_, _, allowed := hub.DecideByGrants(toGrants(upstream), hub.Actor{Principal: v.String("mount_principal")}, v.String("upstream_facet"), m)
				got = map[bool]string{true: "upstream_answers", false: "upstream_denies"}[allowed]
			}
			if got != e.Outcome {
				t.Errorf("%s needing %s (%+v): %s, want %s", e.Caller, e.Needs, e.Acting, got, e.Outcome)
			}
		}
	}, "mount_calls_table")
}
