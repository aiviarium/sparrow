package hub

import (
	"bytes"
	"container/list"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/web"
)

// Limits of the assets of mounted facets (hub.mounts.mounted_assets).
const (
	mountAssetTimeout  = 15 * time.Second
	mountAssetMaxFile  = 16 << 20
	mountAssetCacheMax = 64 << 20

	// mountManifestCacheMax bounds the decoded manifests kept by hash.
	mountManifestCacheMax = 256
)

// assetCache is an in-memory LRU of verified assets by hash.
type assetCache struct {
	mu    sync.Mutex
	size  int
	order *list.List // of *assetEntry, front is the most recent
	byKey map[string]*list.Element
}

type assetEntry struct {
	hash string
	data []byte
}

func (c *assetCache) get(hash []byte) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.byKey[string(hash)]
	if e == nil {
		return nil, false
	}
	c.order.MoveToFront(e)
	return e.Value.(*assetEntry).data, true
}

func (c *assetCache) put(hash, data []byte) {
	if len(data) > mountAssetCacheMax {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.byKey == nil {
		c.byKey, c.order = map[string]*list.Element{}, list.New()
	}
	if e := c.byKey[string(hash)]; e != nil {
		c.order.MoveToFront(e)
		return
	}
	c.byKey[string(hash)] = c.order.PushFront(&assetEntry{hash: string(hash), data: data})
	c.size += len(data)
	for c.size > mountAssetCacheMax {
		last := c.order.Back()
		me := last.Value.(*assetEntry)
		c.order.Remove(last)
		delete(c.byKey, me.hash)
		c.size -= len(me.data)
	}
}

// decodedManifest is a manifest the proxy fetched and decoded by hash, or
// one that is not valid, which reaches nothing
// (sparrow.assets.valid_manifest). Only obtainable bytes are cached: a
// manifest the upstream will not serve is asked for again.
type decodedManifest struct {
	hash    string
	decoded *web.Manifest // nil when the manifest is not a valid one
	valid   bool
}

// manifestLRU holds decoded manifests by hash, least recently used first out.
type manifestLRU struct {
	mu    sync.Mutex
	order []*decodedManifest // front is the most recent
	byKey map[string]*decodedManifest
}

func (c *manifestLRU) get(hash []byte) *decodedManifest {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.byKey[string(hash)]
	if e == nil {
		return nil
	}
	c.touch(e)
	return e
}

func (c *manifestLRU) put(m *decodedManifest) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.byKey == nil {
		c.byKey = map[string]*decodedManifest{}
	}
	if c.byKey[m.hash] != nil {
		return
	}
	c.byKey[m.hash] = m
	c.order = append([]*decodedManifest{m}, c.order...)
	if len(c.order) > mountManifestCacheMax {
		last := c.order[len(c.order)-1]
		c.order = c.order[:len(c.order)-1]
		delete(c.byKey, last.hash)
	}
}

func (c *manifestLRU) touch(m *decodedManifest) {
	for i, x := range c.order {
		if x == m {
			c.order = append(c.order[:i], c.order[i+1:]...)
			break
		}
	}
	c.order = append([]*decodedManifest{m}, c.order...)
}

// assetSource is a web.AssetSource that serves the assets of mounted
// facets, and passes every other hash on.
type assetSource struct {
	h         *Hub
	next      web.AssetSource
	cache     assetCache
	manifests manifestLRU
}

// AssetSource returns a web.AssetSource that serves the assets reachable
// from the listed facets of mounts, which the hub does not hold: it
// fetches an asset by its hash from the upstream's asset endpoint, with a
// bearer token of the credential source for a login mount and with no
// credential for a key mount, and serves it only when its bytes have that
// hash and the size its entry names (mounted_assets). Any failure makes
// the asset not found, and is logged. Every other hash goes to next,
// which may be nil.
func (h *Hub) AssetSource(next web.AssetSource) web.AssetSource {
	return &assetSource{h: h, next: next}
}

// mountedFacets is one mount and the manifest hashes its listed facets name.
type mountedFacets struct {
	node      string
	mount     *admin.Mount
	base      string
	manifests [][]byte
}

// assetOrigin is one mount an asset could come from, with what the facets
// the mount lists say about it.
type assetOrigin struct {
	node  string
	base  string
	mount *admin.Mount
	// size is the size the reaching entry names; known is false when the
	// hash is a facet's manifest itself.
	size  uint64
	known bool
}

// origins lists the mounts whose listed facets reach the hash: a facet
// reaches its own manifest, and an entry of it when the manifest is a
// valid one, which the proxy fetches from the same upstream as any other
// asset and keeps decoded by hash.
func (s *assetSource) origins(ctx context.Context, hash []byte) []assetOrigin {
	h := s.h
	h.mu.Lock()
	var mfs []mountedFacets
	for _, n := range h.nodes {
		m := n.mount()
		if m == nil {
			continue
		}
		var base string
		switch {
		case m.Login != nil:
			base = m.Login.Origin
		case m.Key != nil:
			base = keyMountOrigin(m.Key.URL)
		}
		if base == "" {
			continue
		}
		var mfs1 mountedFacets
		for _, lf := range h.nodeFacetsLocked(n) {
			if mh, ok, err := web.ManifestHash(lf.def); err == nil && ok {
				mh1 := append([]byte(nil), mh...)
				mfs1.manifests = append(mfs1.manifests, mh1)
			}
		}
		if len(mfs1.manifests) > 0 {
			mfs1.node, mfs1.mount, mfs1.base = n.id, m, base
			mfs = append(mfs, mfs1)
		}
	}
	h.mu.Unlock()
	var out []assetOrigin
	for _, mf := range mfs {
		o := assetOrigin{node: mf.node, base: mf.base, mount: mf.mount}
		reaches := false
		for _, mh := range mf.manifests {
			if bytes.Equal(mh, hash) {
				// The facet's manifest itself.
				reaches = true
				break
			}
			if m := s.manifestOf(ctx, mf, mh); m != nil {
				for i := range m.Assets {
					if bytes.Equal(m.Assets[i].Hash, hash) {
						o.size, o.known = m.Assets[i].Size, true
						reaches = true
						break
					}
				}
			}
			if reaches {
				break
			}
		}
		if reaches {
			out = append(out, o)
		}
	}
	return out
}

// manifestOf returns the decoded manifest a mount's facet names, fetched
// from that mount's upstream once and kept by hash. It returns nil for a
// manifest that is not a valid one, which reaches nothing, and for one the
// upstream will not serve.
func (s *assetSource) manifestOf(ctx context.Context, mf mountedFacets, hash []byte) *web.Manifest {
	if e := s.manifests.get(hash); e != nil {
		return e.decoded
	}
	e := &decodedManifest{hash: string(hash)}
	o := assetOrigin{node: mf.node, base: mf.base, mount: mf.mount}
	if b, err := s.fetch(ctx, o, hash, 0, false); err == nil {
		if m, err := web.DecodeManifest(b); err == nil {
			e.decoded, e.valid = m, true
		}
		s.manifests.put(e)
	}
	return e.decoded
}

// keyMountOrigin is the web origin of a key mount's session URL.
func keyMountOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	switch u.Scheme {
	case "wss", "https":
		return "https://" + u.Host
	case "ws", "http":
		return "http://" + u.Host
	}
	return ""
}

// Open implements web.AssetSource.
func (s *assetSource) Open(ctx context.Context, hash []byte) ([]byte, bool) {
	cands := s.origins(ctx, hash)
	if len(cands) == 0 {
		if s.next != nil {
			return s.next.Open(ctx, hash)
		}
		return nil, false
	}
	if b, ok := s.cache.get(hash); ok {
		return b, true
	}
	for _, o := range cands {
		b, err := s.fetch(ctx, o, hash, o.size, o.known)
		if err != nil {
			s.h.log.Warn("cannot get an asset from the upstream of a mount", "node", o.node, "hash", web.EncodeHash(hash), "err", err)
			continue
		}
		s.cache.put(hash, b)
		return b, true
	}
	return nil, false
}

// fetch gets and checks one asset: its bytes must have the hash, and the
// size a reaching entry names when one is known.
func (s *assetSource) fetch(ctx context.Context, o assetOrigin, hash []byte, size uint64, sizeKnown bool) ([]byte, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, mountAssetTimeout)
		defer cancel()
	}
	var src client.TokenSource
	var pin []byte
	switch {
	case o.mount.Login != nil:
		pin = o.mount.Login.Pin
		cs := s.h.o.CredentialSources
		if cs != nil {
			src, _ = cs(o.mount.Login.Source)
		}
		if src == nil {
			return nil, fmt.Errorf("credential source %q is not available", o.mount.Login.Source)
		}
	case o.mount.Key != nil:
		pin = o.mount.Key.Pin
	}
	tr := &http.Transport{DisableKeepAlives: true}
	if len(pin) > 0 {
		tr.TLSClientConfig = client.PinnedTLS(pin)
	} else {
		tr.TLSClientConfig = &tls.Config{}
	}
	defer tr.CloseIdleConnections()
	hc := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	target := o.base + web.AssetURL(hash)
	for force := false; ; force = true {
		auth, err := client.AuthHeader(ctx, src, force)
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return nil, err
		}
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		resp, err := hc.Do(req)
		if err != nil {
			return nil, err
		}
		b, rerr := io.ReadAll(io.LimitReader(resp.Body, mountAssetMaxFile+1))
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized && src != nil && !force {
			continue // one more try with a new token
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("the upstream answered HTTP %d", resp.StatusCode)
		}
		if rerr != nil {
			return nil, rerr
		}
		if len(b) > mountAssetMaxFile {
			return nil, errors.New("the asset is over 16 MiB")
		}
		if string(web.AssetHash(b)) != string(hash) {
			return nil, errors.New("the asset does not match its hash")
		}
		if sizeKnown && uint64(len(b)) != size {
			return nil, fmt.Errorf("the asset is %d bytes, its entry says %d", len(b), size)
		}
		return b, nil
	}
}
