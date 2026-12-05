package hub

import (
	"errors"
	"fmt"
	"os"
	"sort"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/nodesiface"
	"github.com/aiviarium/sparrow/go/schema"
)

// fileInterfaces holds the gained interface documents in the data
// directory: a CBOR array of their canonical encodings.
const fileInterfaces = "interfaces.cbor"

// document is an interface document with its canonical encoding.
type document struct {
	i   *schema.Interface
	enc []byte
}

// docStore holds the interface documents the hub verifies `implements`
// claims against (Hub Profile, interface documents): its own, the ones its
// configuration gives it, and the gained ones, which nodes and peers brought
// on their links and which stay only while a listed facet claims them. It
// has no lock: the hub's mutex guards it.
type docStore struct {
	builtin map[string]document // the interfaces of the hub's own facets
	static  map[string]document // Options.Interfaces
	config  map[string]document // Config.interfaces of the documents, until it goes (admin 1.3.0)
	gained  map[string]document
	dirty   bool // gained changed since it was last persisted
}

func newDocStore() *docStore {
	d := &docStore{builtin: map[string]document{}, static: map[string]document{}, config: map[string]document{}, gained: map[string]document{}}
	for _, i := range []*schema.Interface{adminiface.Interface(), interfacesiface.Interface(), nodesiface.Interface()} {
		if doc, h, err := newDocument(i); err == nil {
			d.builtin[string(h)] = doc
		}
	}
	return d
}

func newDocument(i *schema.Interface) (document, []byte, error) {
	enc, err := i.CanonicalBytes()
	if err != nil {
		return document{}, nil, err
	}
	return document{i: i, enc: enc}, schema.Hash(enc), nil
}

// decodeDocument decodes and checks an encoded interface document and
// returns it with its interface hash.
func decodeDocument(raw []byte) (document, []byte, bool) {
	i, err := schema.DecodeInterface(raw)
	if err != nil || i.Validate() != nil {
		return document{}, nil, false
	}
	doc, h, err := newDocument(i)
	if err != nil {
		return document{}, nil, false
	}
	return doc, h, true
}

// lookup returns the held document with an interface hash, or nil.
func (d *docStore) lookup(hash []byte) *schema.Interface {
	if doc, ok := d.find(hash); ok {
		return doc.i
	}
	return nil
}

func (d *docStore) find(hash []byte) (document, bool) {
	for _, m := range []map[string]document{d.builtin, d.static, d.config, d.gained} {
		if doc, ok := m[string(hash)]; ok {
			return doc, true
		}
	}
	return document{}, false
}

// gain takes an encoded interface document: it must decode and validate. It
// is kept as a gained document unless the hub holds the document already. It
// returns the interface hash and whether the entry was a valid document.
func (d *docStore) gain(raw []byte) (hash []byte, ok bool) {
	doc, h, ok := decodeDocument(raw)
	if !ok {
		return nil, false
	}
	if _, held := d.find(h); !held {
		d.gained[string(h)] = doc
		d.dirty = true
	}
	return h, true
}

// prune drops the gained documents that no listed facet claims, and reports
// whether it dropped any.
func (d *docStore) prune(claimed map[string]bool) bool {
	dropped := false
	for k := range d.gained {
		if !claimed[k] {
			delete(d.gained, k)
			dropped = true
		}
	}
	if dropped {
		d.dirty = true
	}
	return dropped
}

// gainFrom gains every entry of sc's sparrow.interfaceDocuments whose hash
// one of the facets claims, ignoring the rest, and reports whether the hub
// holds a document it did not hold before.
func (d *docStore) gainFrom(sc *schema.Schema, facets []*schema.Facet) bool {
	if sc == nil {
		return false
	}
	entries := schema.DecodeInterfaceDocuments(sc.Annotations[schema.InterfaceDocumentsAnnotation])
	if len(entries) == 0 {
		return false
	}
	claimed := map[string]bool{}
	for _, f := range facets {
		if f.Implements != nil {
			claimed[string(f.Implements)] = true
		}
	}
	added := false
	for _, raw := range entries {
		doc, h, ok := decodeDocument(raw)
		if !ok || !claimed[string(h)] {
			continue
		}
		if _, held := d.find(h); !held {
			d.gained[string(h)] = doc
			d.dirty = true
			added = true
		}
	}
	return added
}

// setConfig replaces the documents the hub's configuration gives it.
func (d *docStore) setConfig(raws [][]byte) {
	d.config = map[string]document{}
	for _, raw := range raws {
		if doc, h, ok := decodeDocument(raw); ok {
			d.config[string(h)] = doc
		}
	}
}

// verifyClaim checks a facet's `implements` claim against the held
// documents. It returns "" when the facet may be admitted: it claims
// nothing, or conforms to the document it claims.
func (d *docStore) verifyClaim(f *schema.Facet) string {
	if f.Implements == nil {
		return ""
	}
	iface := d.lookup(f.Implements)
	if iface == nil {
		return fmt.Sprintf("claims interface %x, for which neither this hub nor the node has an interface document", f.Implements)
	}
	if err := schema.VerifyImplements(f, iface); err != nil {
		return err.Error()
	}
	return ""
}

// encode returns the gained documents as a CBOR array of their canonical
// encodings, ordered by interface hash.
func (d *docStore) encode() []byte {
	keys := make([]string, 0, len(d.gained))
	for k := range d.gained {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b := cbor.AppendArrayHead(nil, len(keys))
	for _, k := range keys {
		b = cbor.AppendBytes(b, d.gained[k].enc)
	}
	return b
}

// load reads the gained documents of the data directory. An entry that
// isn't a valid document is skipped.
func (d *docStore) load(store *admin.Store) error {
	if store == nil {
		return nil
	}
	b, err := store.Read(fileInterfaces)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, raw := range schema.DecodeInterfaceDocuments(b) {
		if doc, h, ok := decodeDocument(raw); ok {
			d.gained[string(h)] = doc
		}
	}
	return nil
}

// claimedLocked returns the interface hashes that the listed facets of
// every configured node claim, the last known facets of offline and
// disabled nodes included.
func (h *Hub) claimedLocked() map[string]bool {
	claimed := map[string]bool{}
	for _, n := range h.nodes {
		for _, id := range n.listed {
			if f := h.tab.history[id]; f != nil && f.Implements != nil {
				claimed[string(f.Implements)] = true
			}
		}
	}
	return claimed
}

// pruneDocsLocked drops the gained documents no listed facet claims and
// persists the gained set when it changed. Call it after the facet table
// changed, and after a check that may have gained a document the facets did
// not end up claiming.
func (h *Hub) pruneDocsLocked() {
	h.docs.prune(h.claimedLocked())
	h.saveDocsLocked()
}

func (h *Hub) saveDocsLocked() {
	if !h.docs.dirty {
		return
	}
	h.docs.dirty = false
	if h.o.Store == nil {
		return
	}
	if err := h.o.Store.Write(fileInterfaces, h.docs.encode()); err != nil {
		h.log.Error("cannot persist the interface documents", "err", err)
	}
}

// CheckInterfaceClaims applies the gaining rules of the Hub Profile to one
// schema, for the conformance vectors: held are the encoded documents the
// hub holds as gained documents before, and sc the schema a node publishes.
// It returns the reason for every facet the hub would quarantine, by facet
// name, and the interface hashes of the documents held afterwards.
func CheckInterfaceClaims(held [][]byte, sc *schema.Schema) (quarantined map[string]string, heldAfter [][]byte) {
	d := newDocStore()
	for _, raw := range held {
		d.gain(raw)
	}
	facets := make([]*schema.Facet, len(sc.Facets))
	for i := range sc.Facets {
		facets[i] = &sc.Facets[i]
	}
	d.gainFrom(sc, facets)
	quarantined = map[string]string{}
	claimed := map[string]bool{}
	for _, f := range facets {
		if reason := d.verifyClaim(f); reason != "" {
			quarantined[f.Name] = reason
		} else if f.Implements != nil {
			claimed[string(f.Implements)] = true
		}
	}
	d.prune(claimed)
	keys := make([]string, 0, len(d.gained))
	for k := range d.gained {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		heldAfter = append(heldAfter, []byte(k))
	}
	return quarantined, heldAfter
}
