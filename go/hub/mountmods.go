package hub

import (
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
	"github.com/aiviarium/sparrow/go/websign"
)

// Limits of the modules of mounted facets (mounted_modules).
const (
	mountModTimeout  = 15 * time.Second
	mountModMaxFile  = 16 << 20
	mountModCacheMax = 64 << 20
)

// modCache is an in-memory LRU of verified files by hash.
type modCache struct {
	mu    sync.Mutex
	size  int
	order *list.List // of *modEntry, front is the most recent
	byKey map[string]*list.Element
}

type modEntry struct {
	hash string
	data []byte
}

func (c *modCache) get(hash []byte) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.byKey[string(hash)]
	if e == nil {
		return nil, false
	}
	c.order.MoveToFront(e)
	return e.Value.(*modEntry).data, true
}

func (c *modCache) put(hash, data []byte) {
	if len(data) > mountModCacheMax {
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
	c.byKey[string(hash)] = c.order.PushFront(&modEntry{hash: string(hash), data: data})
	c.size += len(data)
	for c.size > mountModCacheMax {
		last := c.order.Back()
		me := last.Value.(*modEntry)
		c.order.Remove(last)
		delete(c.byKey, me.hash)
		c.size -= len(me.data)
	}
}

// modSource is a web.ModuleSource that serves the module and asset files of
// mounted facets, and passes every other hash on.
type modSource struct {
	h     *Hub
	next  web.ModuleSource
	cache modCache
}

// ModuleSource returns a web.ModuleSource that serves the modules and assets
// that the web.modules of listed mounted facets name, which the hub does not
// hold: it fetches the file by its hash from the upstream's
// /sparrow/mods resource, with a bearer token of the credential source for a
// login mount and with no credential for a key mount, and serves it only
// when its bytes have that hash (mounted_modules). Any failure makes the
// file not found, and is logged. Every other hash goes to next, which may be
// nil.
func (h *Hub) ModuleSource(next web.ModuleSource) web.ModuleSource {
	return &modSource{h: h, next: next}
}

// modOrigin is where one mount's files are fetched.
type modOrigin struct {
	node  string
	base  string
	mount *admin.Mount
	ext   string
}

// origins lists the mounts whose listed facets name the hash.
func (s *modSource) origins(hash []byte) []modOrigin {
	h := s.h
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []modOrigin
	for _, n := range h.nodes {
		m := n.mount()
		if m == nil {
			continue
		}
		var ext string
		for _, lf := range h.nodeFacetsLocked(n) {
			es, err := web.FacetEntries(lf.def)
			if err != nil {
				continue
			}
			if f, ok := web.FindFile(es, hash); ok {
				ext = f.Ext
				break
			}
		}
		if ext == "" {
			continue
		}
		base := ""
		switch {
		case m.Login != nil:
			base = m.Login.Origin
		case m.Key != nil:
			base = keyMountOrigin(m.Key.URL)
		}
		if base != "" {
			out = append(out, modOrigin{node: n.id, base: base, mount: m, ext: ext})
		}
	}
	return out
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

// Open implements web.ModuleSource.
func (s *modSource) Open(hash []byte) ([]byte, bool) {
	cands := s.origins(hash)
	if len(cands) == 0 {
		if s.next != nil {
			return s.next.Open(hash)
		}
		return nil, false
	}
	if b, ok := s.cache.get(hash); ok {
		return b, true
	}
	for _, o := range cands {
		b, err := s.fetch(o, hash)
		if err != nil {
			s.h.log.Warn("cannot get a module file from the upstream of a mount", "node", o.node, "hash", web.EncodeHash(hash), "err", err)
			continue
		}
		s.cache.put(hash, b)
		return b, true
	}
	return nil, false
}

// fetch gets and checks one file.
func (s *modSource) fetch(o modOrigin, hash []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), mountModTimeout)
	defer cancel()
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
	target := o.base + web.FileName(hash, o.ext)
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
		b, rerr := io.ReadAll(io.LimitReader(resp.Body, mountModMaxFile+1))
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
		if len(b) > mountModMaxFile {
			return nil, errors.New("the file is over 16 MiB")
		}
		if string(websign.FileHash(b)) != string(hash) {
			return nil, errors.New("the file does not match its hash")
		}
		return b, nil
	}
}
