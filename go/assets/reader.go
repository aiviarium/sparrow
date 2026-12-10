package assets

import (
	"bytes"
	"context"

	"github.com/aiviarium/sparrow/go/internal/lru"
	"github.com/aiviarium/sparrow/go/schema"
)

// manifestCacheMax bounds the decoded manifests a Reader keeps by hash.
const manifestCacheMax = 256

// Reader gets assets from a Source and checks them before anyone uses them
// (sparrow.assets.endpoint.check_before_serving), and keeps the manifests it
// decoded by hash.
type Reader struct {
	src       Source
	manifests *lru.Cache[manifestEntry]
}

// manifestEntry is a cached manifest. One that is obtainable but not valid
// is an entry like any other, with a nil manifest, and reaches nothing
// (sparrow.assets.endpoint.invalid_manifest_reaches_nothing). Bytes that
// cannot be got are never cached, so a later request can try again.
type manifestEntry struct{ m *Manifest }

// NewReader returns a Reader over src, which may be nil: it then holds no
// assets. A nil *Reader holds none either.
func NewReader(src Source) *Reader {
	return &Reader{src: src, manifests: lru.New(manifestCacheMax, func(manifestEntry) int { return 1 })}
}

// Open returns the bytes of an asset, and false when the source has none or
// they do not have the hash or are over MaxAsset
// (sparrow.assets.endpoint.large_assets).
func (r *Reader) Open(ctx context.Context, hash []byte) ([]byte, bool) {
	if r == nil || r.src == nil {
		return nil, false
	}
	b, ok := r.src.Open(ctx, hash)
	if !ok || len(b) > MaxAsset || !bytes.Equal(Hash(b), hash) {
		return nil, false
	}
	return b, true
}

// Manifest returns the decoded manifest with a hash. found is false when its
// bytes cannot be got; valid is false when they are not a valid manifest,
// which counts as one with no entries.
func (r *Reader) Manifest(ctx context.Context, hash []byte) (m *Manifest, valid, found bool) {
	if r == nil {
		return nil, false, false
	}
	if e, ok := r.manifests.Get(string(hash)); ok {
		return e.m, e.m != nil, true
	}
	b, ok := r.Open(ctx, hash)
	if !ok {
		return nil, false, false
	}
	m, err := Decode(b)
	if err != nil {
		m = nil
	}
	r.manifests.Put(string(hash), manifestEntry{m})
	return m, m != nil, true
}

// Reaching is what facets say about a hash (sparrow.assets.endpoint): the media
// types and sizes of the entries that reach it, whether it is a facet's manifest
// itself, whether any facet reaches it, and whether a manifest needed to decide
// could not be obtained.
type Reaching struct {
	MediaTypes  []string
	Sizes       []uint64
	IsManifest  bool
	Found       bool
	Unavailable bool
}

// Reach says what facets say about a hash, from the manifests they name.
func (r *Reader) Reach(ctx context.Context, facets []schema.Facet, hash []byte) (out Reaching) {
	for i := range facets {
		mh, ok, err := ManifestHash(&facets[i])
		if err != nil || !ok {
			// A malformed reference reaches nothing: the hub refuses such a
			// facet, so a schema a host serves lists none.
			continue
		}
		if bytes.Equal(mh, hash) {
			// The manifest itself is reachable whatever its entries say:
			// its own bytes may still be served by its hash.
			out.IsManifest = true
			out.Found = true
		}
		m, valid, have := r.Manifest(ctx, mh)
		if !have {
			// A manifest the facets need to decide whose bytes the host
			// cannot get (sparrow.assets.endpoint.unavailable_asset).
			out.Unavailable = true
			continue
		}
		if !valid {
			// An invalid manifest counts as no entries.
			continue
		}
		for j := range m.Assets {
			if e := &m.Assets[j]; bytes.Equal(e.Hash, hash) {
				out.MediaTypes = append(out.MediaTypes, e.MediaType)
				out.Sizes = append(out.Sizes, e.Size)
				out.Found = true
			}
		}
	}
	out.Unavailable = out.Unavailable && !out.Found
	return out
}
