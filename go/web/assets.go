// Content-addressed assets (sparrow.assets): a facet brings files its
// clients use, named by the hash of their bytes, listed in one manifest the
// facet's sparrow.assets annotation names by its hash. This file holds the
// annotation, the manifest format (assets.valid_manifest) and the asset
// source interface; the asset endpoint is in server.go and the web-module
// kind in webmodule.go.

package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
)

// AnnAssets is the facet annotation that names a facet's manifest by its
// hash, as a byte string (sparrow.assets.reference.manifest_reference).
const AnnAssets = "sparrow.assets"

// AssetsPath is where a host serves assets by their hash
// (sparrow_assets_http).
const AssetsPath = "/sparrow/assets/"

// Limits (sparrow.assets.manifests.manifest_size and
// sparrow.assets.manifests.asset_size).
const (
	// MaxManifest is the largest manifest a facet may bring.
	MaxManifest = 1 << 20
	// MaxAsset is the largest asset a facet may bring.
	MaxAsset = 16 << 20
)

// AssetHash is the hash of an asset's bytes in schema-hash format:
// 0x01 || SHA-256 (schema.canonical_form.hash_format).
func AssetHash(b []byte) []byte {
	s := sha256.Sum256(b)
	return append([]byte{0x01}, s[:]...)
}

// AssetURL is the URL path of an asset: AssetsPath and the hash, base64url
// without padding (web.connect.base64url_hashes).
func AssetURL(hash []byte) string { return AssetsPath + b64.EncodeToString(hash) }

// isAssetHash reports whether h is a hash in schema-hash format.
func isAssetHash(h []byte) bool { return len(h) == 33 && h[0] == 0x01 }

// Manifest lists a facet's assets (the asset_manifest format).
type Manifest struct {
	Assets []AssetEntry
}

// AssetEntry is one entry of a manifest: an asset's hash, kind, the media
// type of its bytes and their size, and, as its kind defines them, a name
// and meta.
type AssetEntry struct {
	Hash      []byte
	Kind      string
	MediaType string
	Size      uint64
	Name      string
	Meta      []byte // the raw CBOR map, or nil when the entry has none
}

// DecodeManifest decodes and checks a manifest (sparrow.assets.valid_manifest):
// at most MaxManifest bytes, in Core Deterministic Encoding, every key the
// asset_manifest format names present where the format requires it and with
// the type the format gives, every hash in the hash format and every kind
// following the grammar of kinds. Keys the format does not name are ignored
// (sparrow.assets.manifests.unknown_keys).
func DecodeManifest(b []byte) (*Manifest, error) {
	if len(b) > MaxManifest {
		return nil, errors.New("web: the manifest is over 1 MiB (sparrow.assets.manifests.manifest_size)")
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
		return nil, errors.New("web: the manifest is not in Core Deterministic Encoding (sparrow.encoding.canonical)")
	}
	d := cbor.NewDecoder(b)
	n, err := d.MapHead()
	if err != nil {
		return nil, errors.New("web: a manifest is a map with the key \"assets\"")
	}
	m := &Manifest{}
	seenAssets := false
	for i := 0; i < n; i++ {
		k, err := d.Text()
		if err != nil {
			return nil, errors.New("web: manifest keys are text")
		}
		switch k {
		case "assets":
			var length int
			if length, err = d.ArrayHead(); err != nil {
				return nil, errors.New("web: assets must be a list of entries")
			}
			m.Assets = make([]AssetEntry, 0, length)
			for j := 0; j < length; j++ {
				var e AssetEntry
				if e, err = decodeAssetEntry(d); err != nil {
					return nil, fmt.Errorf("web: manifest entry %d: %v", j, err)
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
		return nil, errors.New("web: the manifest lists no \"assets\"")
	}
	return m, nil
}

// decodeAssetEntry decodes one entry of a manifest. The decoder is at the
// entry's map head.
func decodeAssetEntry(d *cbor.Decoder) (AssetEntry, error) {
	var e AssetEntry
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
			if err == nil && !isAssetHash(e.Hash) {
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
			var u uint64
			u, err = d.Uint()
			e.Size = u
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

// EncodeManifest encodes a manifest in Core Deterministic Encoding
// (sparrow.assets.manifests.manifest_encoding): two builds of the same
// assets give the same bytes.
func EncodeManifest(m *Manifest) []byte {
	out := cbor.AppendMapHead(nil, 1)
	out = cbor.AppendText(out, "assets")
	out = cbor.AppendArrayHead(out, len(m.Assets))
	for _, e := range m.Assets {
		out = appendEntry(out, e)
	}
	return out
}

// appendEntry writes one entry: the keys the format names, in bytewise
// order of their encoded form, each only when present.
func appendEntry(dst []byte, e AssetEntry) []byte {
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
		if err == nil {
			add("meta", meta)
		} else {
			add("meta", e.Meta)
		}
	}
	sortByBytes(pairs)
	dst = cbor.AppendMapHead(dst, len(pairs))
	for _, p := range pairs {
		dst = append(dst, p...)
	}
	return dst
}

// sortByBytes sorts encoded map keys bytewise, as Core Deterministic
// Encoding requires.
func sortByBytes(pairs [][]byte) {
	for i := 1; i < len(pairs); i++ {
		for j := i; j > 0 && bytes.Compare(pairs[j-1], pairs[j]) > 0; j-- {
			pairs[j-1], pairs[j] = pairs[j], pairs[j-1]
		}
	}
}

// ManifestHash returns the hash a facet's sparrow.assets annotation names:
// the manifest hash when the facet brings assets, and ok false when it
// brings none. err is non-nil when the annotation is malformed, as the hub
// refuses the facet for (sparrow.assets.reference.malformed_reference).
func ManifestHash(f *schema.Facet) (hash []byte, ok bool, err error) {
	raw, ok := f.Annotations[AnnAssets]
	if !ok {
		return nil, false, nil
	}
	d := cbor.NewDecoder(raw)
	h, derr := d.Bytes()
	if derr != nil || !d.Done() || !isAssetHash(h) {
		return nil, false, fmt.Errorf("web: facet %s: sparrow.assets must be a byte string holding a hash in the hash format (sparrow.assets.reference.malformed_reference)", f.Name)
	}
	return h, true, nil
}

// CheckFacet is the hub's check of a node facet (sparrow.assets.reference):
// a sparrow.assets annotation, when present, names the facet's manifest by
// its hash. The hub never decodes the manifest itself.
func CheckFacet(f *schema.Facet) error {
	_, _, err := ManifestHash(f)
	return err
}

// AssetSource returns the bytes of an asset by their hash
// (sparrow.assets.endpoint.any_source): a host's own store, a cache, the
// upstream of a mount, anything. The caller checks what it gets against the
// hash and the reaching entries' sizes (sparrow.assets.endpoint.check_before_serving),
// so a source may skip verification.
type AssetSource interface {
	Open(ctx context.Context, hash []byte) ([]byte, bool)
}

// AssetDir is an AssetSource over a directory of asset files (any names;
// files are found by the hash of their contents). The directory is indexed
// at the first lookup and again when a hash is missing, at most once a
// second.
type AssetDir struct {
	Dir string

	mu      sync.Mutex
	index   map[string]string // hash -> path
	scanned time.Time
}

// Open implements AssetSource. The caller checks the hash of what it gets.
func (m *AssetDir) Open(ctx context.Context, hash []byte) ([]byte, bool) {
	_ = ctx
	m.mu.Lock()
	p, ok := m.index[string(hash)]
	if !ok && time.Since(m.scanned) > time.Second {
		m.scanLocked()
		p, ok = m.index[string(hash)]
	}
	m.mu.Unlock()
	if !ok {
		return nil, false
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	return b, true
}

func (m *AssetDir) scanLocked() {
	m.scanned = time.Now()
	idx := map[string]string{}
	_ = filepath.WalkDir(m.Dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err == nil {
			idx[string(AssetHash(b))] = p
		}
		return nil
	})
	m.index = idx
}
