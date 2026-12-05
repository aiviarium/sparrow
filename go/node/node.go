package node

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"math/rand/v2"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/quic-go/quic-go"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport"
	"github.com/aiviarium/sparrow/go/transport/websocket"
	"github.com/aiviarium/sparrow/go/transport/webtransport"
	"github.com/aiviarium/sparrow/go/wire"
)

// Options configure a Node.
type Options struct {
	// ID is the node ID. When set, every facet name must equal it or start
	// with it and a dot (sparrow.hub.node_links).
	ID string
	// SchemaName and Version name the node's schema document.
	SchemaName, Version string
	// Auth is sent in Hello when the node dials (["link", credential] for a
	// hub, sparrow.hub.node_links); on stdio it is usually nil.
	Auth *wire.Auth
	// Params are the limits the node imposes on its peer.
	Params wire.Params
	// TrustPeer marks the link as an authenticated link to the node's hub,
	// so Principal and CallContext metadata are honoured (sparrow.hub.node_links).
	TrustPeer bool
	// Session lets callers adjust the session configuration (timeouts,
	// clock, hooks) before it is used.
	Session func(*session.Config)
	// OnQuarantine is called when the hub reports quarantined facets for
	// this node (at Welcome when non-empty, or when a SchemaUpdate changes
	// the quarantine report).
	OnQuarantine func(map[string]string)
	// Interfaces are interface documents for facets added with a raw
	// schema.Facet whose `implements` names one of them. The node lists the
	// documents that its facets claim in sparrow.interfaceDocuments.
	Interfaces []*schema.Interface
	Logger     *slog.Logger
}

// Node is a Sparrow peer that publishes facets and calls others.
type Node struct {
	opts Options
	mux  *session.Mux

	// pubMu orders SchemaUpdates, so the last one sent is the newest.
	pubMu  sync.Mutex
	mu     sync.Mutex
	facets map[uint64]*Facet
	nextID uint64
	// gen counts changes to facets, so a session that started on an older
	// schema learns of a change made while it was connecting.
	gen     uint64
	sess    *session.Session
	last    *session.Session // the latest session, also once it ended
	trusted bool
	connErr error
	lastGA  *wire.GoAway
	ready   chan struct{}
	warned  map[string]bool // claims without a document already logged
}

// New returns a node with no facets.
func New(o Options) *Node {
	if o.SchemaName == "" {
		o.SchemaName = o.ID
	}
	if o.Version == "" {
		o.Version = "1"
	}
	return &Node{opts: o, mux: session.NewMux(), facets: map[uint64]*Facet{}, nextID: schema.FirstFreeFacetID, ready: make(chan struct{}), warned: map[string]bool{}}
}

// Schema returns the node's current schema document.
func (n *Node) Schema() *schema.Schema {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.schemaLocked()
}

func (n *Node) schemaLocked() *schema.Schema {
	ids := make([]uint64, 0, len(n.facets))
	for id := range n.facets {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	s := &schema.Schema{Format: schema.Format, Name: n.opts.SchemaName, Version: n.opts.Version,
		Facets: []schema.Facet{}, Annotations: schema.Annotations{}}
	for _, id := range ids {
		s.Facets = append(s.Facets, n.facets[id].Def) // sealed: shares the definition
	}
	if docs := n.interfaceDocumentsLocked(ids); docs != nil {
		s.Annotations[schema.InterfaceDocumentsAnnotation] = docs
	}
	return s
}

// interfaceDocumentsLocked builds sparrow.interfaceDocuments: the document
// of every interface a published facet claims, from the facets' own
// documents and then Options.Interfaces; nil when there is none. A claim
// without a document is logged once: the hub will quarantine the facet,
// unless it holds the document itself.
func (n *Node) interfaceDocumentsLocked(ids []uint64) cbor.Raw {
	have := map[string]*schema.Interface{}
	add := func(i *schema.Interface) {
		if i == nil {
			return
		}
		if h, err := i.Hash(); err == nil && have[string(h)] == nil {
			have[string(h)] = i
		}
	}
	for _, id := range ids {
		add(n.facets[id].Interface)
	}
	for _, i := range n.opts.Interfaces {
		add(i)
	}
	var docs []*schema.Interface
	used := map[string]bool{}
	for _, id := range ids {
		f := n.facets[id]
		h := f.Def.Implements
		if h == nil || used[string(h)] {
			continue
		}
		used[string(h)] = true
		if i := have[string(h)]; i != nil {
			docs = append(docs, i)
		} else if !n.warned[string(h)] {
			n.warned[string(h)] = true
			if n.opts.Logger != nil {
				n.opts.Logger.Warn("facet claims an interface for which the node has no document", "facet", f.Def.Name, "implements", fmt.Sprintf("%x", h))
			}
		}
	}
	if len(docs) == 0 {
		return nil
	}
	raw, err := schema.EncodeInterfaceDocuments(docs)
	if err != nil {
		return nil
	}
	return raw
}

func (n *Node) checkName(name string) error {
	if n.opts.ID == "" {
		return nil
	}
	if !names.OwnedBy(n.opts.ID, name) {
		return fmt.Errorf("node: facet %q must be named after node %q (sparrow.hub.node_links)", name, n.opts.ID)
	}
	return nil
}

// Add publishes a facet and returns its facet ID. A facet with the same
// name replaces the existing one in place (a compatible change, sparrow.schema.evolution) and
// keeps its ID. While connected, the change is sent as a SchemaUpdate;
// Add returns once the peer acknowledged it.
func (n *Node) Add(ctx context.Context, f *Facet) (uint64, error) {
	if err := n.checkName(f.Def.Name); err != nil {
		return 0, err
	}
	n.mu.Lock()
	id := f.Def.ID
	for fid, cur := range n.facets {
		if cur.Def.Name == f.Def.Name {
			id = fid
		}
	}
	if id == 0 {
		id = n.nextID
	}
	if id >= n.nextID {
		n.nextID = id + 1
	}
	if _, taken := n.facets[id]; taken && n.facets[id].Def.Name != f.Def.Name {
		n.mu.Unlock()
		return 0, fmt.Errorf("node: facet ID %d is taken", id)
	}
	old := n.facets[id]
	nf := &Facet{Def: *f.Def.Canonical(), Interface: f.Interface, handlers: f.handlers}
	nf.Def.ID = id
	if err := nf.Def.Seal(); err != nil {
		n.mu.Unlock()
		return 0, err
	}
	n.facets[id] = nf
	n.gen++
	sess := n.sess
	n.mu.Unlock()
	n.installHandlers(id, nf)
	if sess != nil {
		if err := n.publish(ctx, sess); err != nil {
			n.mu.Lock()
			if old != nil {
				n.facets[id] = old
			} else {
				delete(n.facets, id)
			}
			n.gen++
			n.mu.Unlock()
			n.mux.RemoveFacet(id)
			if old != nil {
				n.installHandlers(id, old)
			}
			return 0, err
		}
	}
	return id, nil
}

// Remove unpublishes a facet by name.
func (n *Node) Remove(ctx context.Context, name string) error {
	n.mu.Lock()
	var id uint64
	for fid, f := range n.facets {
		if f.Def.Name == name {
			id = fid
		}
	}
	if id == 0 {
		n.mu.Unlock()
		return fmt.Errorf("node: no facet %q", name)
	}
	delete(n.facets, id)
	n.gen++
	sess := n.sess
	n.mu.Unlock()
	if sess != nil {
		if err := n.publish(ctx, sess); err != nil {
			return err
		}
	}
	// Calls already running keep their handlers; new ones are refused by
	// the session as unimplemented.
	n.mux.RemoveFacet(id)
	return nil
}

// publish sends the node's current schema on sess and waits for the ack.
func (n *Node) publish(ctx context.Context, sess *session.Session) error {
	n.pubMu.Lock()
	n.mu.Lock()
	sc := n.schemaLocked()
	n.mu.Unlock()
	u, err := sess.UpdateSchema(sc, session.SchemaUpdateOptions{})
	n.pubMu.Unlock()
	if err != nil {
		return err
	}
	return u.Wait(ctx)
}

func (n *Node) installHandlers(id uint64, f *Facet) {
	n.mux.RemoveFacet(id)
	for mid, h := range f.handlers {
		n.mux.Handle(id, mid, h)
	}
}

// FacetID returns the ID of one of the node's own facets.
func (n *Node) FacetID(name string) (uint64, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for id, f := range n.facets {
		if f.Def.Name == name {
			return id, true
		}
	}
	return 0, false
}

// Quarantined returns the facets the hub quarantined on the current
// session and why, or nil if none or disconnected (sparrow.hub.composition).
func (n *Node) Quarantined() map[string]string {
	s := n.Session()
	if s == nil {
		return nil
	}
	return s.Quarantined()
}

// Mux returns the node's call router, for raw handlers.
func (n *Node) Mux() *session.Mux { return n.mux }

func (n *Node) config() (session.Config, uint64) {
	n.mu.Lock()
	sc, gen := n.schemaLocked(), n.gen
	n.mu.Unlock()
	cfg := session.Config{
		Schema:  sc,
		Params:  n.opts.Params,
		Handler: n.mux,
		Auth:    n.opts.Auth,
		Logger:  n.opts.Logger,
		// A hub's schema can be large (sparrow.hub.node_links); the 64 KiB limit on client
		// schemas applies to clients, not to nodes.
		MaxClientSchemaSize: -1,
	}
	if n.opts.Session != nil {
		n.opts.Session(&cfg)
	}
	if cb := n.opts.OnQuarantine; cb != nil {
		prevWelcome := cfg.OnServerSchema
		cfg.OnServerSchema = func(hash []byte, s *schema.Schema, params wire.Params) {
			if prevWelcome != nil {
				prevWelcome(hash, s, params)
			}
			if q := session.QuarantinedFromSchema(s); len(q) > 0 {
				cb(q)
			}
		}
		prevUpd := cfg.OnPeerSchemaUpdate
		cfg.OnPeerSchemaUpdate = func(ctx context.Context, s *session.Session, u *session.PeerSchemaUpdate) error {
			if prevUpd != nil {
				if err := prevUpd(ctx, s, u); err != nil {
					return err
				}
			}
			oldQ := session.QuarantinedFromSchema(u.Old.Schema())
			newQ := session.QuarantinedFromSchema(u.New.Schema())
			if !maps.Equal(oldQ, newQ) {
				cb(newQ)
			}
			return nil
		}
	}
	if cfg.SchemaAckTimeout < MinHubAckTimeout {
		// A node gives its hub at least 10 s to ack, so the hub's limits
		// for its downstream sessions run out first (sparrow.hub.composition).
		cfg.SchemaAckTimeout = MinHubAckTimeout
	}
	return cfg, gen
}

// MinHubAckTimeout is the least time a node gives its hub to acknowledge a
// SchemaUpdate (sparrow.hub.composition).
const MinHubAckTimeout = 10 * time.Second

// Connect runs the client side of a session on conn (the node is the
// Sparrow client) and returns once it is ready. trusted marks the link as
// an authenticated hub link.
func (n *Node) Connect(ctx context.Context, conn transport.Conn, trusted bool) error {
	cfg, gen := n.config()
	s, err := session.NewClient(ctx, conn, cfg)
	if err != nil {
		return err
	}
	return n.attach(ctx, s, trusted, gen)
}

// Serve runs the server side of a session on conn, for a node that a hub
// dials (sparrow.hub.node_links); the node's facets travel in Welcome. authenticate, if set,
// checks the hub's Hello.auth.
func (n *Node) Serve(ctx context.Context, conn transport.Conn, authenticate func(*wire.Auth) error) error {
	cfg, gen := n.config()
	if authenticate != nil {
		cfg.Authenticate = func(ctx context.Context, h *wire.Hello) (string, error) {
			if err := authenticate(h.Auth); err != nil {
				return "", err
			}
			return "hub", nil
		}
	}
	s, err := session.NewServer(ctx, conn, cfg)
	if err != nil {
		return err
	}
	return n.attach(ctx, s, authenticate != nil || n.opts.TrustPeer, gen)
}

// attach makes s the node's session. gen is the facets' generation the
// session's handshake carried; a facet added or removed since then went
// to no session, so the current schema is sent now.
func (n *Node) attach(ctx context.Context, s *session.Session, trusted bool, gen uint64) error {
	n.mu.Lock()
	n.sess = s
	n.last = s
	n.trusted = trusted || n.opts.TrustPeer
	select {
	case <-n.ready:
	default:
		close(n.ready)
	}
	stale := n.gen != gen
	n.mu.Unlock()
	go func() {
		<-s.Done()
		n.mu.Lock()
		if n.sess == s {
			n.sess = nil
			n.connErr = s.Err()
			n.lastGA = s.GoAwayReceived()
		}
		n.mu.Unlock()
	}()
	if stale {
		return n.publish(ctx, s)
	}
	return nil
}

// DialOptions configure Dial.
type DialOptions struct {
	// WebSocketURL is tried when WebTransport does not connect within
	// FallbackAfter (sparrow.streams.pipe).
	WebSocketURL string
	// FallbackAfter defaults to 3 s.
	FallbackAfter time.Duration
	// Backoff is RunDial's first wait before reconnecting, doubling up to
	// BackoffMax, with jitter; defaults 500 ms and 30 s (sparrow.session.shutdown).
	Backoff, BackoffMax time.Duration
	// AttemptTimeout bounds each of RunDial's attempts, up to the end of
	// the handshake; default 10 s. A hub that went away in the middle of
	// a handshake otherwise holds the attempt until the transport's idle
	// timeout.
	AttemptTimeout time.Duration
	// TLSConfig and CertHashes configure WebTransport TLS (CertHashes pins
	// the certificate, for development).
	TLSConfig  *tls.Config
	CertHashes [][]byte
	// QUICConfig tunes WebTransport's QUIC connection (idle timeout,
	// keep-alive, handshake timeout); nil uses quic-go's defaults.
	QUICConfig *quic.Config
	// DialAddr opens WebTransport's QUIC connection instead of quic-go's
	// DialAddrEarly, for example over a user-space network stack
	// (webtransport.DialOptions.DialAddr).
	DialAddr func(ctx context.Context, addr string, tlsCfg *tls.Config, cfg *quic.Config) (*quic.Conn, error)
	Header   http.Header
	// HTTPClient carries WebSocket's HTTP request; set its transport's
	// DialContext to dial over another network stack.
	HTTPClient *http.Client
}

// Dial connects to a hub at url: https:// for WebTransport (falling back
// to WebSocketURL), ws:// or wss:// for WebSocket. The link is trusted when
// Options.Auth is set (the node authenticated with a link credential).
func (n *Node) Dial(ctx context.Context, url string, o DialOptions) error {
	conn, err := dialAny(ctx, url, o)
	if err != nil {
		return err
	}
	return n.Connect(ctx, conn, n.opts.Auth != nil)
}

func dialAny(ctx context.Context, url string, o DialOptions) (transport.Conn, error) {
	switch {
	case strings.HasPrefix(url, "ws://"), strings.HasPrefix(url, "wss://"):
		return websocket.Dial(ctx, url, &websocket.DialOptions{HTTPClient: o.HTTPClient, Header: o.Header})
	case strings.HasPrefix(url, "https://"):
		wait := o.FallbackAfter
		if wait <= 0 {
			wait = 3 * time.Second
		}
		wctx := ctx
		var cancel context.CancelFunc
		if o.WebSocketURL != "" {
			wctx, cancel = context.WithTimeout(ctx, wait)
			defer cancel()
		}
		c, err := webtransport.Dial(wctx, url, &webtransport.DialOptions{TLSConfig: o.TLSConfig, CertHashes: o.CertHashes, Header: o.Header, QUICConfig: o.QUICConfig, DialAddr: o.DialAddr})
		if err == nil {
			return c, nil
		}
		if o.WebSocketURL == "" {
			return nil, err
		}
		return websocket.Dial(ctx, o.WebSocketURL, &websocket.DialOptions{HTTPClient: o.HTTPClient, Header: o.Header})
	}
	return nil, fmt.Errorf("node: unsupported URL scheme in %q", url)
}

// Reconnection defaults of RunDial (sparrow.session.shutdown).
const (
	DefaultBackoff        = 500 * time.Millisecond
	DefaultBackoffMax     = 30 * time.Second
	DefaultAttemptTimeout = 10 * time.Second
)

// RunDial keeps the node connected to url until ctx ends: after the session
// ends it reconnects with exponential backoff and jitter, from about
// 500 ms up to about 30 s (sparrow.session.shutdown; DialOptions.Backoff). It returns ctx's
// error.
func (n *Node) RunDial(ctx context.Context, url string, o DialOptions) error {
	first, max := o.Backoff, o.BackoffMax
	if first <= 0 {
		first = DefaultBackoff
	}
	if max <= 0 {
		max = DefaultBackoffMax
	}
	if max < first {
		max = first
	}
	attempt := o.AttemptTimeout
	if attempt <= 0 {
		attempt = DefaultAttemptTimeout
	}
	backoff := first
	for {
		// The attempt's context bounds the dial and the handshake only.
		actx, cancel := context.WithTimeout(ctx, attempt)
		err := n.Dial(actx, url, o)
		cancel()
		if err == nil {
			backoff = first
			_ = n.Wait(ctx)
			if s := n.Session(); s != nil {
				if ctx.Err() != nil {
					s.Close(status.OK, "node shutting down")
				} else {
					s.Close(status.OK, "reconnecting")
				}
			}
			if g := n.lastGoAway(); g != nil && g.RetryAfterMs != nil {
				backoff = time.Duration(*g.RetryAfterMs) * time.Millisecond
			}
		} else if n.opts.Logger != nil {
			n.opts.Logger.Warn("dial failed", "url", url, "err", err)
		}
		jitter := time.Duration(rand.Int64N(int64(backoff/2) + 1))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff/2 + jitter):
		}
		if backoff *= 2; backoff > max {
			backoff = max
		}
	}
}

func (n *Node) lastGoAway() *wire.GoAway {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.lastGA
}

// Session returns the current session, or nil.
func (n *Node) Session() *session.Session {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.sess
}

// Wait blocks until the current session ends and returns why (nil for a
// clean GoAway(ok) or going_away).
func (n *Node) Wait(ctx context.Context) error {
	var err error
	if s := n.Session(); s == nil {
		// The session already ended (and was forgotten): the same rule
		// applies to how it ended.
		n.mu.Lock()
		err = n.connErr
		n.mu.Unlock()
		if err == nil {
			return nil
		}
	} else {
		select {
		case <-s.Done():
		case <-ctx.Done():
			return ctx.Err()
		}
		err = s.Err()
	}
	switch session.Code(err) {
	case status.OK, status.GoingAway:
		return nil
	}
	return err
}

// Close ends the session with GoAway(ok).
func (n *Node) Close() {
	if s := n.Session(); s != nil {
		s.Close(status.OK, "node closing")
	}
}

// Shutdown ends the session with GoAway(ok), like Close, and then waits
// until ctx ends for its transport connection to finish closing, so that a
// program exiting next does not cut off the GoAway (a WebTransport peer
// would otherwise notice only at its idle timeout).
func (n *Node) Shutdown(ctx context.Context) {
	n.mu.Lock()
	s := n.last
	n.mu.Unlock()
	if s == nil {
		return
	}
	s.Close(status.OK, "node shutting down")
	select {
	case <-s.Conn().Done():
	case <-ctx.Done():
	}
}

func (n *Node) session() (*session.Session, error) {
	s := n.Session()
	if s == nil {
		return nil, errNotConnected
	}
	return s, nil
}

// Resolve finds a facet of the peer's schema by name and a method in it.
// Names on a hub may carry a "<peer-id>/" prefix (sparrow.hub.federation).
func (n *Node) Resolve(facet, method string) (uint64, *schema.Method, error) {
	s, err := n.session()
	if err != nil {
		return 0, nil, err
	}
	f := s.PeerFacet(facet)
	if f == nil {
		return 0, nil, &session.Error{Code: status.Unimplemented, Message: fmt.Sprintf("the peer has no facet %q", facet)}
	}
	m, err := MethodByName(f, method)
	if err != nil {
		return 0, nil, err
	}
	return f.ID, m, nil
}

// Call makes a unary call by facet and method name.
func (n *Node) Call(ctx context.Context, facet, method string, input any) (any, error) {
	cc, err := n.Open(ctx, facet, method, input, nil)
	if err != nil {
		return nil, err
	}
	return cc.Response(ctx)
}

// Open starts any call by name; use the returned call's Send, Recv,
// Reader and Writer for streams.
func (n *Node) Open(ctx context.Context, facet, method string, input any, o *session.CallOptions) (*session.ClientCall, error) {
	s, err := n.session()
	if err != nil {
		return nil, err
	}
	fid, m, err := n.Resolve(facet, method)
	if err != nil {
		return nil, err
	}
	return s.Call(ctx, fid, m.ID, input, o)
}

// Notify sends a notification by name.
func (n *Node) Notify(ctx context.Context, facet, method string, input any) error {
	s, err := n.session()
	if err != nil {
		return err
	}
	fid, m, err := n.Resolve(facet, method)
	if err != nil {
		return err
	}
	return s.Notify(ctx, fid, m.ID, input)
}

// Principal returns the principal a call acts for, as named by the hub
// (sparrow.hub.context). It is honoured only on a trusted link.
func (n *Node) Principal(call *session.ServerCall) (string, bool) {
	n.mu.Lock()
	trusted := n.trusted
	n.mu.Unlock()
	if !trusted {
		return "", false
	}
	p, ok := call.Principal()
	if ok && !names.IsPrincipal(p) {
		return "", false
	}
	return p, ok
}

// Groups returns the groups of the principal a call acts for, as named
// by the hub (sparrow.hub.context). Like Principal it is honoured only on a trusted link,
// and only with a principal; each entry is a group principal.
func (n *Node) Groups(call *session.ServerCall) []string {
	if _, ok := n.Principal(call); !ok {
		return nil
	}
	gs, ok := call.Groups()
	if !ok {
		return nil
	}
	out := make([]string, 0, len(gs))
	for _, g := range gs {
		if names.IsPrincipal(g) && strings.HasPrefix(g, "group:") {
			out = append(out, g)
		}
	}
	return out
}

// CallFor makes a call on behalf of the principal of an incoming call: it
// carries the call's context (sparrow.hub.context), so the hub checks both that principal
// and the node.
func (n *Node) CallFor(ctx context.Context, in *session.ServerCall, facet, method string, input any) (any, error) {
	o := &session.CallOptions{Metadata: wire.Metadata{}}
	if c, ok := in.CallContext(); ok {
		o.Metadata.SetContext(c)
	}
	cc, err := n.Open(ctx, facet, method, input, o)
	if err != nil {
		return nil, err
	}
	return cc.Response(ctx)
}

var _ = errors.New
