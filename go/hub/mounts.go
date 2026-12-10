package hub

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/keyauth"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/web"
)

// Mounts (Hub Profile, hub.mounts). A mount is a configured node whose link
// the hub opens as an ordinary client of another hub, its upstream: with a
// key (a key mount) or through the upstream's /sparrow/connect with a token
// of a credential source (a login mount). The hub sends no client schema, so
// the upstream has nothing to call, and lists what the upstream shows the
// mount's principal as <id>/<name>.

// mountDocsInFlight is how many interface documents are fetched from an
// upstream at once.
const mountDocsInFlight = 4

// MountImportName returns the name under which a hub lists a facet its
// upstream lists on the mount with the ID link (mount_imports), and whether
// it lists it at all: facets whose names hold "/" and the upstream's own
// sparrow and sparrow.* facets are skipped. The conformance vectors use it.
func MountImportName(link, facet string) (string, bool) {
	if mountSkips(facet) != "" {
		return "", false
	}
	return names.Imported(link, facet), true
}

// mountSkips says why a mount does not list an upstream's facet, or "" when
// it does.
func mountSkips(facet string) string {
	switch {
	case strings.Contains(facet, "/"):
		return "its name holds /"
	case facet == "sparrow" || strings.HasPrefix(facet, "sparrow."):
		return "it is the upstream's own facet"
	case !names.IsNodeID(facet):
		return "its name is not valid on this hub"
	}
	return ""
}

// MountCallForwarded reports whether a hub that holds grants forwards a call
// over a mount to the facet listed as facet, which needs the level of m, for
// the acting principals actors: every one of them must be allowed, and no
// one may have arrived over a peer link (no_peer_chains). The upstream then
// decides by the mount's principal alone. The conformance vectors use it.
func MountCallForwarded(grants []admin.Grant, actors []Actor, facet string, m *schema.Method) bool {
	if viaPeer(actors) {
		return false
	}
	d := &decider{idx: newGrantIndex(grants)}
	ref := FacetRef{Name: facet, Node: facet, Imported: true}
	for _, a := range actors {
		if !d.Visible(a, ref) || !d.Allowed(a, ref, m) {
			return false
		}
	}
	return true
}

// Redial makes the dial loop of a dialed node or a mount try again now,
// unless an attempt is under way. It is how an application tells a mount
// that a credential source has a token again.
func (h *Hub) Redial(nodeID string) {
	h.mu.Lock()
	n := h.nodes[nodeID]
	h.mu.Unlock()
	if n != nil {
		n.kickDial()
	}
}

// LinkEndpoint returns the session endpoint the current session of a mount
// uses, or "" when the node is no mount or has no session.
func (h *Hub) LinkEndpoint(nodeID string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if n := h.nodes[nodeID]; n != nil && n.mount() != nil && n.link != nil {
		return n.link.endpoint
	}
	return ""
}

// mountTarget is where a mount dials, for the log.
func mountTarget(m *admin.Mount) string {
	switch {
	case m.Key != nil:
		return m.Key.URL
	case m.Login != nil:
		return m.Login.Origin
	}
	return ""
}

// trackedSource wraps a login mount's credential source to see how an
// attempt used it: whether a token was forced, and what the source
// answered with an error.
type trackedSource struct {
	src client.TokenSource

	mu        sync.Mutex
	forcedUse bool  // a forced token was asked for
	forceNext bool  // the next ask is forced
	srcErr    error // the source's last error
}

func (t *trackedSource) Token(ctx context.Context, force bool) (string, error) {
	t.mu.Lock()
	if t.forceNext {
		t.forceNext, force = false, true
	}
	if force {
		t.forcedUse = true
	}
	t.mu.Unlock()
	tok, err := t.src.Token(ctx, force)
	if err != nil {
		t.mu.Lock()
		t.srcErr = err
		t.mu.Unlock()
	}
	return tok, err
}

func (t *trackedSource) state() (forced bool, srcErr error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.forcedUse, t.srcErr
}

// bridgeTarget is where a client bridge calls, for the log.
func bridgeTarget(b *admin.Bridge) string {
	switch {
	case b.At.URL != nil:
		return *b.At.URL
	case b.At.Command != nil:
		return "command " + *b.At.Command
	}
	return ""
}

// bridgeOnce makes one attempt to keep a client bridge connected: the
// in-process server of its facet is the node's upstream, a session the hub
// opens as a client and keeps until it ends, as a mount's. The bridge opens
// its connection to the other server first where it keeps one, so that it
// fails while that can't be reached (sparrow.bridges.configuration.connected_bridges).
func (s *dialer) bridgeOnce(b *admin.Bridge) error {
	n := s.n
	h := n.h
	if h.o.Bridges == nil {
		return errors.New("this hub has no client bridges")
	}
	var secret []byte
	if b.Secret != "" {
		var ok bool
		if secret, ok = h.nodeSecret(n, b.Secret); !ok {
			return fmt.Errorf("secret %q is missing", b.Secret)
		}
	}
	dctx, cancel := context.WithTimeout(s.ctx, h.o.DialTimeout)
	conn, closeFn, err := h.o.Bridges.Connect(dctx, b, secret)
	cancel()
	if err != nil {
		return err
	}
	defer closeFn()
	cfg := session.Config{}
	h.sessionConfig(&cfg)
	sess, err := session.NewClient(s.ctx, conn, cfg)
	if err != nil {
		return err
	}
	s.setSession(sess)
	h.attach(n, &link{n: n, sess: sess, kind: linkMount, endpoint: bridgeTarget(b)})
	select {
	case <-sess.Done():
	case <-s.ctx.Done():
		sess.Close(endLinkCode(linkMount), "bridge link stopped by the hub")
		select {
		case <-sess.Done():
		case <-time.After(h.o.ShutdownSessionWait):
		}
	}
	return sess.Err()
}

// mountOnce makes one attempt to keep a mount connected, and returns when its
// session ends or the attempt fails. A login mount whose token the upstream
// refuses (401 at /sparrow/connect, or GoAway(unauthenticated)) is tried
// once more at once with a forced token; after that the dial loop backs off.
func (s *dialer) mountOnce(m *admin.Mount) error {
	n := s.n
	h := n.h
	var src *trackedSource
	if m.Login != nil {
		cs := h.o.CredentialSources
		if cs == nil {
			return fmt.Errorf("credential source %q is not available", m.Login.Source)
		}
		ts, ok := cs(m.Login.Source)
		if !ok || ts == nil {
			return fmt.Errorf("credential source %q is not available", m.Login.Source)
		}
		src = &trackedSource{src: ts}
	}
	for retry := 0; ; retry++ {
		err := s.mountSession(m, src)
		if src == nil || retry > 0 || err == nil || s.ctx.Err() != nil || !client.IsAuth(err) {
			return err
		}
		forced, srcErr := src.state()
		if srcErr != nil {
			return srcErr // the source's own answer, such as a signed-out user
		}
		if forced {
			return err // the upstream refused a forced token already
		}
		h.log.Debug("the upstream refused a mount's token; retrying once with a new one", "node", n.id)
		src.mu.Lock()
		src.forceNext = true
		src.mu.Unlock()
	}
}

// mountSession opens a session to the upstream and keeps the mount attached
// to it until it ends.
func (s *dialer) mountSession(m *admin.Mount, src *trackedSource) error {
	n := s.n
	h := n.h
	var lp *link // set before the session can be updated
	var lmu sync.Mutex
	onUpdate := func(ctx context.Context, ss *session.Session, u *session.PeerSchemaUpdate) error {
		// The session acks at once; the new facets are checked, and the
		// documents they need fetched, in the background, and the old ones
		// stay listed until then (mount_updates).
		lmu.Lock()
		l := lp
		lmu.Unlock()
		if l != nil {
			go h.mountRefresh(n, l)
		}
		return nil
	}
	cfg := session.Config{OnPeerSchemaUpdate: onUpdate}
	h.sessionConfig(&cfg)

	var (
		sess     *session.Session
		endpoint string
		closeFn  = func() {}
		err      error
	)
	switch {
	case m.Key != nil:
		sess, endpoint, err = s.openKeyMount(m.Key, cfg)
	case m.Login != nil:
		sess, endpoint, closeFn, err = s.openLoginMount(m.Login, src, cfg)
	default:
		return fmt.Errorf("unknown mount variant %d", m.UnknownTag)
	}
	if err != nil {
		return err
	}
	defer closeFn()
	s.setSession(sess)
	l := &link{n: n, sess: sess, kind: linkMount, endpoint: endpoint}
	lmu.Lock()
	lp = l
	lmu.Unlock()
	before := peerHash(sess)
	h.fetchMountDocs(s.ctx, l, peerSchema(sess))
	h.attach(n, l)
	if after := peerHash(sess); string(after) != string(before) {
		// The upstream changed its schema meanwhile.
		go h.mountRefresh(n, l)
	}
	select {
	case <-sess.Done():
	case <-s.ctx.Done():
		sess.Close(endLinkCode(linkMount), "mount link stopped by the hub")
		select {
		case <-sess.Done():
		case <-time.After(h.o.ShutdownSessionWait):
		}
	}
	return sess.Err()
}

func peerSchema(s *session.Session) *schema.Schema {
	if st := s.PeerSchema(); st != nil {
		return st.Schema()
	}
	return nil
}

func peerHash(s *session.Session) []byte {
	if sc := peerSchema(s); sc != nil {
		h, _ := sc.Hash()
		return h
	}
	return nil
}

// openKeyMount opens the session of a key mount: the Ed25519 key whose seed
// the mount's secret holds signs in at the session endpoint, as a client.
func (s *dialer) openKeyMount(k *admin.MountKey, cfg session.Config) (*session.Session, string, error) {
	n := s.n
	h := n.h
	seed, ok := h.nodeSecret(n, k.Secret)
	if !ok {
		return nil, "", fmt.Errorf("secret %q is missing", k.Secret)
	}
	key, err := keyauth.FromSeed(seed)
	if err != nil {
		return nil, "", fmt.Errorf("secret %q: %v", k.Secret, err)
	}
	var tc *tls.Config
	if len(k.Pin) > 0 {
		tc = client.PinnedTLS(k.Pin)
	}
	dctx, cancel := context.WithTimeout(s.ctx, h.o.DialTimeout)
	conn, err := dialSession(dctx, k.URL, tc, h.o.DialLinger, h.o.DialQUICConfig)
	cancel()
	if err != nil {
		return nil, "", err
	}
	h.logTLSGroup(conn, "mount", "url", k.URL)
	// Signed with the wall clock: the upstream checks the time against its own.
	cfg.Auth = key.Auth(keyauth.Audience(k.URL), time.Now())
	sess, err := session.NewClient(s.ctx, conn, cfg)
	if err != nil {
		return nil, "", err
	}
	return sess, k.URL, nil
}

// openLoginMount opens the session of a login mount as a web client does:
// /sparrow/connect with no client information and the source's token, the
// ticket in Hello, refreshed before the login session ends.
func (s *dialer) openLoginMount(l *admin.MountLogin, src *trackedSource, cfg session.Config) (*session.Session, string, func(), error) {
	h := s.n.h
	conn, err := client.Connect(s.ctx, client.Options{
		Base:        strings.TrimRight(l.Origin, "/"),
		Tokens:      src,
		Client:      web.ClientInfo{},
		Session:     cfg,
		Pin:         l.Pin,
		DialTimeout: h.o.DialTimeout,
		Logger:      h.log,
	})
	if err != nil {
		if _, srcErr := src.state(); srcErr != nil && errors.Is(err, srcErr) {
			// What the source said, such as that the user is signed out.
			return nil, "", nil, srcErr
		}
		return nil, "", nil, err
	}
	return conn.Session, conn.Endpoint, conn.Close, nil
}

// mountRefresh checks the facets of a mount's current schema again, after
// the upstream changed it, once the documents they claim are held, and lists
// them. Until then the old ones stay listed.
func (h *Hub) mountRefresh(n *node, l *link) {
	n.switching.Lock()
	defer n.switching.Unlock()
	st := l.sess.PeerSchema()
	if st == nil || ending(l.sess) {
		return
	}
	sc := st.Schema()
	h.fetchMountDocs(l.sess.Context(), l, sc)
	h.mu.Lock()
	if h.closed || h.nodes[n.id] != n || n.link != l {
		h.mu.Unlock()
		return
	}
	_ = h.commitSchemaUpdateLocked(n, l, sc)
}

// fetchMountDocs gets, from the upstream's sparrow.interfaces, the interface
// documents that the facets of its schema claim and the hub does not hold,
// before the facets are checked (interface documents). A document is kept
// only when its hash is the one asked for; one that cannot be had leaves the
// facets that claim it quarantined. Each hash is asked once per session.
func (h *Hub) fetchMountDocs(ctx context.Context, l *link, sc *schema.Schema) {
	if sc == nil {
		return
	}
	var ifacesID uint64
	var found bool
	for i := range sc.Facets {
		f := &sc.Facets[i]
		if f.Name == interfacesiface.FacetName && string(f.Implements) == string(interfacesiface.InterfaceHash()) {
			ifacesID, found = f.ID, true
			break
		}
	}
	var asks [][]byte
	h.mu.Lock()
	l.mu.Lock()
	for i := range sc.Facets {
		f := &sc.Facets[i]
		if f.Implements == nil || mountSkips(f.Name) != "" || h.docs.lookup(f.Implements) != nil || l.asked[string(f.Implements)] {
			continue
		}
		if l.asked == nil {
			l.asked = map[string]bool{}
		}
		l.asked[string(f.Implements)] = true
		asks = append(asks, f.Implements)
	}
	l.mu.Unlock()
	h.mu.Unlock()
	if len(asks) == 0 || !found {
		if len(asks) > 0 {
			h.log.Debug("the upstream of a mount lists no sparrow.interfaces", "node", l.n.id)
		}
		return
	}
	// The whole batch has the connect timeout, on the hub's clock.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	t := h.clock.AfterFunc(h.o.ConnectTimeout, cancel)
	defer t.Stop()
	sem := make(chan struct{}, mountDocsInFlight)
	var wg sync.WaitGroup
	for _, hash := range asks {
		sem <- struct{}{}
		wg.Add(1)
		go func(hash []byte) {
			defer func() { <-sem; wg.Done() }()
			raw, err := fetchDoc(ctx, l.sess, ifacesID, hash)
			if err != nil {
				h.log.Debug("cannot get an interface document from the upstream of a mount", "node", l.n.id, "hash", fmt.Sprintf("%x", hash), "err", err)
				return
			}
			doc, got, ok := decodeDocument(raw)
			if !ok || string(got) != string(hash) {
				h.log.Debug("the upstream of a mount answered a wrong interface document", "node", l.n.id, "hash", fmt.Sprintf("%x", hash))
				return
			}
			h.mu.Lock()
			if _, held := h.docs.find(hash); !held {
				h.docs.gained[string(hash)] = doc
				h.docs.dirty = true
				h.docsGained = true
			}
			h.mu.Unlock()
		}(hash)
	}
	wg.Wait()
}

// fetchDoc calls get of an upstream's sparrow.interfaces.
func fetchDoc(ctx context.Context, sess *session.Session, facetID uint64, hash []byte) ([]byte, error) {
	cc, err := sess.OpenRaw(ctx, session.RawRequest{FacetID: facetID, MethodID: interfacesiface.MethodGet, Input: cbor.AppendBytes(nil, hash)}, nil)
	if err != nil {
		return nil, err
	}
	raw, err := cc.ResponseRaw(ctx)
	if err != nil {
		return nil, err
	}
	return cbor.NewDecoder(raw).Bytes()
}
