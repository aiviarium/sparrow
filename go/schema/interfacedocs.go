package schema

import (
	"bytes"
	"sort"

	"github.com/aiviarium/sparrow/go/cbor"
)

// InterfaceDocumentsAnnotation is the top-level schema annotation in which
// a node, or a hub that exports facets to a peer, lists the canonical
// encodings of the interface documents its facets claim (Hub Profile,
// interface documents).
const InterfaceDocumentsAnnotation = "sparrow.interfaceDocuments"

// EncodeInterfaceDocuments writes the value of InterfaceDocumentsAnnotation:
// a CBOR array of byte strings, each the canonical encoding of one
// interface, sorted by interface hash, without duplicates, so the schema hash is stable. A
// document that cannot be encoded is an error.
func EncodeInterfaceDocuments(ifaces []*Interface) (cbor.Raw, error) {
	type doc struct{ hash, enc []byte }
	docs := make([]doc, 0, len(ifaces))
	seen := map[string]bool{}
	for _, i := range ifaces {
		enc, err := i.CanonicalBytes()
		if err != nil {
			return nil, err
		}
		h := Hash(enc)
		if seen[string(h)] {
			continue
		}
		seen[string(h)] = true
		docs = append(docs, doc{hash: h, enc: enc})
	}
	sort.Slice(docs, func(a, b int) bool { return bytes.Compare(docs[a].hash, docs[b].hash) < 0 })
	b := cbor.AppendArrayHead(nil, len(docs))
	for _, d := range docs {
		b = cbor.AppendBytes(b, d.enc)
	}
	return b, nil
}

// DecodeInterfaceDocuments returns the byte-string entries of the value of
// InterfaceDocumentsAnnotation and skips everything else, including a value
// that is not an array.
func DecodeInterfaceDocuments(raw cbor.Raw) [][]byte {
	if len(raw) == 0 {
		return nil
	}
	d := cbor.NewDecoder(raw)
	n, err := d.ArrayHead()
	if err != nil {
		return nil
	}
	var out [][]byte
	for i := 0; i < n; i++ {
		if m, err := d.PeekMajor(); err == nil && m == cbor.MajorBytes {
			b, err := d.Bytes()
			if err != nil {
				return out
			}
			out = append(out, b)
			continue
		}
		if d.Skip() != nil {
			return out
		}
	}
	return out
}
