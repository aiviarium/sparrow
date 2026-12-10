package hub

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/internal/lru"
	"github.com/aiviarium/sparrow/go/session"
)

// Limits of the assets of mounted facets (hub.mounts.mounted_assets).
const (
	mountAssetTimeout  = 15 * time.Second
	mountAssetCacheMax = 64 << 20

	// mountManifestCacheMax bounds the decoded manifests kept by hash.
	mountManifestCacheMax = 256
)

// Assets returns the hub's reader of assets: the assets reachable from the
// listed facets of mounts and peer links, fetched from the upstream or over
// the link, and every other hash from Options.Assets. It checks every asset
// against its hash (sparrow.assets.endpoint.check_before_serving). The web
// server serves from it, and the hub's views facet reads view assets from it.
func (h *Hub) Assets() *assets.Reader { return h.assets }

// mountAssets is an assets.Source that serves the assets of imported facets,
// which the hub does not hold. For a mounted facet it fetches an asset by its
// hash from the upstream's asset endpoint, with a bearer token of the
// credential source for a login mount and with no credential for a key mount
// (hub.mounts.mounted_assets). For a facet of a peer it calls get_asset of
// the peer's sparrow.web.assets over the link (sparrow.assets.links.peer_assets).
// It serves an asset only when its bytes have that hash and the size its entry
// names. Any failure makes the asset not found, and is logged. Every other
// hash goes to next, which may be nil.
type mountAssets struct {
	h         *Hub
	next      assets.Source
	cache     *lru.Cache[[]byte]
	manifests *lru.Cache[*assets.Manifest] // nil for a manifest that is not valid
}

func newMountAssets(h *Hub, next assets.Source) *mountAssets {
	return &mountAssets{h: h, next: next,
		cache:     lru.New(mountAssetCacheMax, func(b []byte) int { return len(b) }),
		manifests: lru.New(mountManifestCacheMax, func(*assets.Manifest) int { return 1 })}
}

// mountedFacets is one mount or peer and the manifest hashes its listed facets name.
type mountedFacets struct {
	assetOrigin
	manifests [][]byte
}

// assetOrigin is one mount or peer an asset could come from, with what the
// facets it lists say about it. A mount has a base, a peer a link, which is
// nil while the peer has no ready session.
type assetOrigin struct {
	node  string
	base  string
	mount *admin.Mount
	peer  bool
	link  *link
	// size is the size the reaching entry names; known is false when the
	// hash is a facet's manifest itself.
	size  uint64
	known bool
}

// origins lists the mounts and peers whose listed facets reach the hash: a facet
// reaches its own manifest, and an entry of it when the manifest is a valid
// one, which the hub fetches from the same upstream as any other asset and
// keeps decoded by hash.
func (s *mountAssets) origins(ctx context.Context, hash []byte) []assetOrigin {
	h := s.h
	h.mu.Lock()
	var mfs []mountedFacets
	for _, n := range h.nodes {
		m := n.mount()
		var base string
		switch {
		case m != nil && m.Login != nil:
			base = m.Login.Origin
		case m != nil && m.Key != nil:
			base = keyMountOrigin(m.Key.URL)
		}
		if base == "" && !n.cfg.IsPeer() {
			continue
		}
		mf := mountedFacets{assetOrigin: assetOrigin{node: n.id, base: base, mount: m, peer: n.cfg.IsPeer(), link: n.link}}
		for _, lf := range h.nodeFacetsLocked(n) {
			if mh, ok, err := assets.ManifestHash(lf.def); err == nil && ok {
				mf.manifests = append(mf.manifests, append([]byte(nil), mh...))
			}
		}
		if len(mf.manifests) > 0 {
			mfs = append(mfs, mf)
		}
	}
	h.mu.Unlock()
	var out []assetOrigin
	for _, mf := range mfs {
		o := mf.assetOrigin
		reaches := false
		for _, mh := range mf.manifests {
			if bytes.Equal(mh, hash) {
				// The facet's manifest itself.
				reaches = true
				break
			}
			if m := s.manifestOf(ctx, o, mh); m != nil {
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

// manifestOf returns the decoded manifest a mount's facet names, fetched from
// that mount's upstream once and kept by hash. It returns nil for a manifest
// that is not a valid one, which reaches nothing, and for one the upstream
// will not serve, which is asked for again.
func (s *mountAssets) manifestOf(ctx context.Context, o assetOrigin, hash []byte) *assets.Manifest {
	if m, ok := s.manifests.Get(string(hash)); ok {
		return m
	}
	b, err := s.fetch(ctx, o, hash, 0, false)
	if err != nil {
		return nil
	}
	m, err := assets.Decode(b)
	if err != nil {
		m = nil
	}
	s.manifests.Put(string(hash), m)
	return m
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

// Open implements assets.Source.
func (s *mountAssets) Open(ctx context.Context, hash []byte) ([]byte, bool) {
	cands := s.origins(ctx, hash)
	if len(cands) == 0 {
		if s.next != nil {
			return s.next.Open(ctx, hash)
		}
		return nil, false
	}
	if b, ok := s.cache.Get(string(hash)); ok {
		return b, true
	}
	for _, o := range cands {
		b, err := s.fetch(ctx, o, hash, o.size, o.known)
		if err != nil {
			s.h.log.Warn("cannot get an asset from the upstream of a mount or over a peer link", "node", o.node, "hash", assets.URL(hash), "err", err)
			continue
		}
		s.cache.Put(string(hash), b)
		return b, true
	}
	return nil, false
}

// fetch gets and checks one asset: its bytes must have the hash, and the size
// a reaching entry names when one is known.
func (s *mountAssets) fetch(ctx context.Context, o assetOrigin, hash []byte, size uint64, sizeKnown bool) ([]byte, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, mountAssetTimeout)
		defer cancel()
	}
	var b []byte
	var err error
	if o.peer {
		b, err = fetchOverLink(ctx, o.link, hash)
	} else {
		b, err = s.fetchHTTP(ctx, o, hash)
	}
	if err != nil {
		return nil, err
	}
	if len(b) > assets.MaxAsset {
		return nil, errors.New("the asset is over 16 MiB")
	}
	if !bytes.Equal(assets.Hash(b), hash) {
		return nil, errors.New("the asset does not match its hash")
	}
	if sizeKnown && uint64(len(b)) != size {
		return nil, fmt.Errorf("the asset is %d bytes, its entry says %d", len(b), size)
	}
	return b, nil
}

// fetchOverLink calls get_asset of the sparrow.web.assets of the hub at the
// other end of a peer link (sparrow.assets.links.peer_assets).
func fetchOverLink(ctx context.Context, l *link, hash []byte) ([]byte, error) {
	if l == nil {
		return nil, errors.New("the peer has no ready session")
	}
	var id uint64
	found := false
	if st := l.sess.PeerSchema(); st != nil {
		for _, f := range st.Schema().Facets {
			if f.Name == assets.FacetName {
				id, found = f.ID, true
				break
			}
		}
	}
	if !found {
		return nil, errors.New("the peer lists no " + assets.FacetName)
	}
	cc, err := l.sess.OpenRaw(ctx, session.RawRequest{FacetID: id, MethodID: assets.MethodGetAsset, Input: assets.EncodeGetAsset(hash)}, nil)
	if err != nil {
		return nil, err
	}
	raw, err := cc.ResponseRaw(ctx)
	if err != nil {
		return nil, err
	}
	return cbor.NewDecoder(raw).Bytes()
}

// fetchHTTP gets an asset from the asset endpoint of a mount's upstream.
func (s *mountAssets) fetchHTTP(ctx context.Context, o assetOrigin, hash []byte) ([]byte, error) {
	var src client.TokenSource
	var pin []byte
	switch {
	case o.mount.Login != nil:
		pin = o.mount.Login.Pin
		if cs := s.h.o.CredentialSources; cs != nil {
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
	target := o.base + assets.URL(hash)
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
		b, rerr := io.ReadAll(io.LimitReader(resp.Body, assets.MaxAsset+1))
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
		return b, nil
	}
}
