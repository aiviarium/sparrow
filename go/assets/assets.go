// Package assets holds what Sparrow's assets (sparrow.assets) are made of: a
// facet brings files its clients use, each named by the hash of its bytes
// and all listed in one manifest that the facet's sparrow.assets annotation
// names by its hash. This file holds the hash, the annotation, the manifest
// format (sparrow.assets.valid_manifest) and the source of an asset's bytes;
// Reader checks what a source gives, the web package serves the asset
// endpoint and the hub gets the assets of mounted facets.
package assets

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
)

// Annotation is the facet annotation that names a facet's manifest by its
// hash, as a byte string (sparrow.assets.reference.manifest_reference).
const Annotation = "sparrow.assets"

// Path is where a host serves assets by their hash (sparrow_assets_http).
const Path = "/sparrow/assets/"

// Limits (sparrow.assets.manifests.manifest_size and
// sparrow.assets.manifests.asset_size).
const (
	// MaxManifest is the largest manifest a facet may bring.
	MaxManifest = 1 << 20
	// MaxAsset is the largest asset a facet may bring.
	MaxAsset = 16 << 20
)

// Hash is the hash of an asset's bytes in schema-hash format: 0x01 ||
// SHA-256 (schema.canonical_form.hash_format).
func Hash(b []byte) []byte {
	s := sha256.Sum256(b)
	return append([]byte{0x01}, s[:]...)
}

// URL is the URL path of an asset: Path and the hash, base64url without
// padding (web.connect.base64url_hashes).
func URL(hash []byte) string { return Path + base64.RawURLEncoding.EncodeToString(hash) }

// IsHash reports whether h is a hash in schema-hash format.
func IsHash(h []byte) bool { return len(h) == 33 && h[0] == 0x01 }

// Manifest lists a facet's assets (the asset_manifest format).
type Manifest struct {
	Assets []Entry
}

// Entry is one entry of a manifest: an asset's hash, kind, the media type of
// its bytes and their size, and, as its kind defines them, a name and meta.
type Entry struct {
	Hash      []byte
	Kind      string
	MediaType string
	Size      uint64
	Name      string
	Meta      []byte // the raw CBOR map, or nil when the entry has none
}

// Decode decodes and checks a manifest (sparrow.assets.valid_manifest): at
// most MaxManifest bytes, in Core Deterministic Encoding, every key the
// asset_manifest format names present where the format requires it and with
// the type the format gives, every hash in the hash format and every kind
// following the grammar of kinds. Keys the format does not name are ignored
// (sparrow.assets.manifests.unknown_keys).
func Decode(b []byte) (*Manifest, error) {
	if len(b) > MaxManifest {
		return nil, errors.New("assets: the manifest is over 1 MiB (sparrow.assets.manifests.manifest_size)")
	}
	// A manifest is canonical data: Core Deterministic Encoding, no floats
	// (sparrow.encoding.canonical).
	opt := cbor.Options{NoFloats: true}
	if err := cbor.Validate(b, opt); err != nil {
		return nil, err
	}
	if c, err := cbor.Canonical(b, opt); err != nil {
		return nil, err
	} else if !bytes.Equal(c, b) {
		return nil, errors.New("assets: the manifest is not in Core Deterministic Encoding (sparrow.encoding.canonical)")
	}
	d := cbor.NewDecoder(b)
	n, err := d.MapHead()
	if err != nil {
		return nil, errors.New("assets: a manifest is a map with the key \"assets\"")
	}
	m := &Manifest{}
	seenAssets := false
	for i := 0; i < n; i++ {
		k, err := d.Text()
		if err != nil {
			return nil, errors.New("assets: manifest keys are text")
		}
		switch k {
		case "assets":
			var length int
			if length, err = d.ArrayHead(); err != nil {
				return nil, errors.New("assets: assets must be a list of entries")
			}
			m.Assets = make([]Entry, 0, length)
			for j := 0; j < length; j++ {
				var e Entry
				if e, err = decodeEntry(d); err != nil {
					return nil, fmt.Errorf("assets: manifest entry %d: %v", j, err)
				}
				m.Assets = append(m.Assets, e)
			}
			seenAssets = true
		default:
			err = d.Skip()
		}
		if err != nil {
			return nil, err
		}
	}
	if !seenAssets {
		return nil, errors.New("assets: the manifest lists no \"assets\"")
	}
	return m, nil
}

// decodeEntry decodes one entry of a manifest. The decoder is at the entry's
// map head.
func decodeEntry(d *cbor.Decoder) (Entry, error) {
	var e Entry
	n, err := d.MapHead()
	if err != nil {
		return e, errors.New("an entry is a map")
	}
	seen := map[string]bool{}
	for i := 0; i < n; i++ {
		k, err := d.Text()
		if err != nil {
			return e, errors.New("entry keys are text")
		}
		seen[k] = true
		switch k {
		case "hash":
			e.Hash, err = d.Bytes()
			if err == nil && !IsHash(e.Hash) {
				return e, errors.New("hash must be 0x01 || SHA-256")
			}
		case "kind":
			e.Kind, err = d.Text()
			if err == nil && !names.IsNodeID(e.Kind) {
				return e, fmt.Errorf("kind %q does not follow the grammar of kinds (sparrow.assets.manifests.kind_names)", e.Kind)
			}
		case "mediaType":
			e.MediaType, err = d.Text()
		case "size":
			e.Size, err = d.Uint()
			if err != nil {
				return e, errors.New("size must be an unsigned integer (sparrow.assets.manifests.asset_size)")
			}
		case "name":
			e.Name, err = d.Text()
		case "meta":
			var raw cbor.Raw
			if raw, err = d.Raw(); err == nil {
				err = checkMeta(raw)
			}
			e.Meta = raw
		default:
			err = d.Skip()
		}
		if err != nil {
			return e, err
		}
	}
	for _, k := range []string{"hash", "kind", "mediaType", "size"} {
		if !seen[k] {
			return e, fmt.Errorf("%s is missing", k)
		}
	}
	return e, nil
}

// checkMeta checks the type the asset_manifest format gives meta,
// Map(String, Any): a CBOR map whose keys are text.
func checkMeta(raw cbor.Raw) error {
	d := cbor.NewDecoder(raw)
	n, err := d.MapHead()
	if err != nil {
		return errors.New("meta must be a map")
	}
	for i := 0; i < n; i++ {
		if _, err := d.Text(); err != nil {
			return errors.New("meta keys must be text")
		}
		if err := d.Skip(); err != nil {
			return err
		}
	}
	if !d.Done() {
		return errors.New("meta must be a map")
	}
	return nil
}

// Encode encodes a manifest in Core Deterministic Encoding
// (sparrow.assets.manifests.manifest_encoding): two builds of the same
// assets give the same bytes.
func Encode(m *Manifest) []byte {
	out := cbor.AppendMapHead(nil, 1)
	out = cbor.AppendText(out, "assets")
	out = cbor.AppendArrayHead(out, len(m.Assets))
	for _, e := range m.Assets {
		out = appendEntry(out, e)
	}
	return out
}

// appendEntry writes one entry: the keys the format names, in bytewise order
// of their encoded form, each only when present.
func appendEntry(dst []byte, e Entry) []byte {
	var pairs [][]byte
	add := func(k string, v []byte) {
		pairs = append(pairs, append(cbor.AppendText(nil, k), v...))
	}
	add("hash", cbor.AppendBytes(nil, e.Hash))
	add("kind", cbor.AppendText(nil, e.Kind))
	add("mediaType", cbor.AppendText(nil, e.MediaType))
	add("size", cbor.AppendUint(nil, e.Size))
	if e.Name != "" {
		add("name", cbor.AppendText(nil, e.Name))
	}
	if len(e.Meta) > 0 {
		// Meta is raw CBOR: canonicalised, so the encoding stays
		// deterministic whatever the caller passed.
		meta, err := cbor.Canonical(e.Meta, cbor.Options{NoFloats: true})
		if err != nil {
			meta = e.Meta
		}
		add("meta", meta)
	}
	slices.SortFunc(pairs, bytes.Compare)
	dst = cbor.AppendMapHead(dst, len(pairs))
	for _, p := range pairs {
		dst = append(dst, p...)
	}
	return dst
}

// ManifestHash returns the hash a facet's sparrow.assets annotation names:
// the manifest hash when the facet brings assets, and ok false when it
// brings none. err is non-nil when the annotation is malformed, as the hub
// refuses the facet for (sparrow.assets.reference.malformed_reference).
func ManifestHash(f *schema.Facet) (hash []byte, ok bool, err error) {
	raw, ok := f.Annotations[Annotation]
	if !ok {
		return nil, false, nil
	}
	d := cbor.NewDecoder(raw)
	h, derr := d.Bytes()
	if derr != nil || !d.Done() || !IsHash(h) {
		return nil, false, fmt.Errorf("assets: facet %s: sparrow.assets must be a byte string holding a hash in the hash format (sparrow.assets.reference.malformed_reference)", f.Name)
	}
	return h, true, nil
}

// CheckFacet is the hub's check of a node facet (sparrow.assets.reference): a
// sparrow.assets annotation, when present, names the facet's manifest by its
// hash. The hub never decodes the manifest to check the facet.
func CheckFacet(f *schema.Facet) error {
	_, _, err := ManifestHash(f)
	return err
}

// Source returns the bytes of an asset by their hash
// (sparrow.assets.endpoint.any_source): a host's own store, a cache, the
// upstream of a mount, anything. The caller checks what it gets against the
// hash and the reaching entries' sizes (sparrow.assets.endpoint.check_before_serving),
// so a source may skip verification.
type Source interface {
	Open(ctx context.Context, hash []byte) ([]byte, bool)
}

// Dir is a Source over a directory of asset files (any names; files are
// found by the hash of their contents). The directory is indexed at the first
// lookup and again when a hash is missing, at most once a second.
type Dir struct {
	Path string

	mu      sync.Mutex
	index   map[string]string // hash -> file path
	scanned time.Time
}

// Open implements Source. The caller checks the hash of what it gets.
func (d *Dir) Open(_ context.Context, hash []byte) ([]byte, bool) {
	d.mu.Lock()
	p, ok := d.index[string(hash)]
	if !ok && time.Since(d.scanned) > time.Second {
		d.scanLocked()
		p, ok = d.index[string(hash)]
	}
	d.mu.Unlock()
	if !ok {
		return nil, false
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	return b, true
}

func (d *Dir) scanLocked() {
	d.scanned = time.Now()
	idx := map[string]string{}
	_ = filepath.WalkDir(d.Path, func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		if b, err := os.ReadFile(p); err == nil {
			idx[string(Hash(b))] = p
		}
		return nil
	})
	d.index = idx
}
