package assets

import (
	"bytes"
	"context"

	"github.com/aiviarium/sparrow/go/internal/lru"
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
