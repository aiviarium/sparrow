// Package hub implements the Sparrow Hub Profile (sparrow.hub):
// node links (nodes that dial in and nodes the hub dials; the hub never
// starts nodes), composition of per-session schemas with stable facet IDs,
// authorization by grants, forwarding by rewriting envelopes, controller
// slices, call contexts, offline nodes, federation with peer hubs, and the
// sparrow.hub.admin facet (package admin) that configures all of it.
//
// A Hub serves any transport connection (ServeConn); package
// cmd/sparrow-hub puts it behind WebTransport and WebSocket listeners.
package hub

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/quic-go/quic-go"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/keyauth"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/nodesiface"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport"
	"github.com/aiviarium/sparrow/go/transport/websocket"
	"github.com/aiviarium/sparrow/go/transport/webtransport"
	"github.com/aiviarium/sparrow/go/viewsiface"
	"github.com/aiviarium/sparrow/go/wire"
)

// Timing defaults. Every one can be changed in Options; the protocol
// values come from the spec, the rest are this hub's choices
// (sparrow.reference_server).
const (
	// DefaultConnectTimeout is how long a call waits for a node that is
	// not connected (sparrow.hub.offline: RECOMMENDED 10 s).
	DefaultConnectTimeout = 10 * time.Second
	// DefaultContextGrace is how long a call context stays valid after its
	// call ends (sparrow.hub.context).
	DefaultContextGrace = 2 * time.Second
	// DefaultExpiryWarning is how long before a session's authentication
	// expires the hub sends AuthStatus (sparrow.session.control: at least 60 s).
	DefaultExpiryWarning = 60 * time.Second
	// DefaultDialTimeout bounds one attempt to dial a node.
	DefaultDialTimeout = 10 * time.Second
	// DefaultRedialBackoff and DefaultRedialBackoffMax bound the wait
	// before redialing a dialed node, doubling with jitter as a client
	// reconnects (sparrow.session.shutdown).
	DefaultRedialBackoff    = 500 * time.Millisecond
	DefaultRedialBackoffMax = 30 * time.Second
	// DefaultWaitingRedial is the longest wait between redial attempts
	// while calls wait for a dialed node (sparrow.hub.offline).
	DefaultWaitingRedial = 250 * time.Millisecond
	// DefaultShutdownSessionWait is how long a dialed node's session gets
	// to end after the hub's GoAway at shutdown before it is closed.
	DefaultShutdownSessionWait = 6 * time.Second
	// DefaultTransportLinger is how long the hub waits, after a session
	// ended, for its transport to finish closing (the WebTransport binding
	// lingers so that a final GoAway is delivered).
	DefaultTransportLinger = webtransport.DefaultLinger + time.Second
)

// Credential maps a bearer token to a principal and its groups.
type Credential struct {
	Token     string
	Principal string
	Groups    []string
}

// BridgeOpener opens client bridges.
type BridgeOpener interface {
	// Command reports whether the static configuration names a bridge
	// command.
	Command(name string) bool
	// Connect returns the hub's end of a session whose server is the
	// bridge's facet, with secret as the credential the bridge presents,
	// and what ends the bridge.
	Connect(ctx context.Context, b *admin.Bridge, secret []byte) (transport.Conn, func(), error)
}

// Options configure a Hub. Everything not here arrives through
// sparrow.hub.admin.
type Options struct {
	// SchemaName and SchemaVersion name the schema documents the hub sends
	// (default "sparrow-hub", "1").
	SchemaName, SchemaVersion string
	// Store is the data directory (sparrow.hub_admin.configuration.persistence). Required.
	Store *admin.Store
	// Bootstrap administrators are always allowed every method of
	// sparrow.hub.admin (sparrow.hub_admin.facet). At least one is required;
	// each authenticates with ["bearer", Token].
	Bootstrap []Credential
	// Tokens are further bearer credentials for clients.
	Tokens []Credential
	// Keys accepts the "key" scheme (package keyauth): a program signs in
	// as key:<fingerprint>. Audiences are the hub's identities a credential
	// may name, such as "https://hub.example.com:7443"; empty accepts any.
	// A bootstrap administrator may be a key principal with no Token.
	Keys         bool
	KeyAudiences []string
	// ClassicalKeys is "accept" (the default, also when empty) or "refuse":
	// whether Ed25519 keys may still sign in, besides mldsa65-ed25519 ones
	// (sparrow.hub.identity.classical_keys). Accepting, the hub logs at info,
	// at most once a day for each principal, when one does.
	ClassicalKeys string
	// TrustedIssuers are the issuer IDs of the identity providers the hub
	// trusts (sparrow.hub.authorization). A peer hub's call that names a person of
	// one of them acts as that person; anyone else it names is a guest.
	// New refuses a bootstrap administrator or a static token whose
	// principal's "@" suffix is one of them.
	TrustedIssuers []string
	// Web says the hub's listeners serve the Web Profile, so its document
	// may turn on hosted protocols
	// (sparrow.bridges.configuration.valid_hosting).
	Web bool
	// Anonymous accepts sessions without a credential as the principal
	// AnonymousPrincipal. Grants to "*" then include them.
	Anonymous bool
	// Enroll publishes sparrow.hub.enroll, through which a program signed
	// in with a key asks to become a node.
	Enroll *EnrollOptions
	// Authenticate, if set, handles every Hello (and AuthRefresh) whose
	// scheme is not "link" and not a static token, for example a Web
	// Profile ticket. An Actor with Expires set ends the session at that
	// time unless AuthRefresh extends it (sparrow.session.control).
	Authenticate func(ctx context.Context, h *wire.Hello) (Actor, error)
	// ExpiryWarning is how long before a session's authentication expires
	// the hub sends AuthStatus (sparrow.session.control: at least 60 s); default 60 s. Expiry
	// runs on Clock.
	ExpiryWarning time.Duration
	// ConnectTimeout bounds how long a call waits for a node that is not
	// connected (sparrow.hub.offline); default 10 s. It runs on Clock.
	ConnectTimeout time.Duration
	// Interfaces are interface documents the hub's static configuration
	// gives it, held beside the ones nodes and peers bring on their links.
	Interfaces []*schema.Interface
	// Assets is the hub's own store of asset bytes, by hash, such as an
	// assets.Dir (sparrow.assets.endpoint.any_source). The hub serves the
	// assets of facets from it, those of mounted facets from their upstreams
	// first, and reads the view assets of facets from it.
	Assets assets.Source
	// CredentialSources looks up the credential source a login mount names
	// (hub.mounts.login_mount), the sources of the hub's static
	// configuration: the source of the bearer token the mount presents at
	// its upstream's /sparrow/connect. A document that names a source this
	// returns false for is invalid. Nil means the hub has none.
	CredentialSources func(name string) (client.TokenSource, bool)
	// Bridges opens the client bridges of nodes whose link is `bridge`
	// (sparrow.bridges.configuration.client_bridge), and knows the bridge
	// commands of the hub's static configuration. Nil means the hub has
	// none: a bridge node stays offline.
	Bridges BridgeOpener
	// AdminFacetID fixes the facet ID of sparrow.hub.admin (0 allocates
	// one from the facet-ID table, normally 16).
	AdminFacetID uint64
	// Clock drives confirmation deadlines, call-context expiry, the
	// connect timeout and authentication expiry; nil is the wall clock.
	// Sessions have their own clock (session.Config.Clock, set it with
	// Session).
	Clock session.Clock
	// Session adjusts the configuration of every session the hub runs.
	Session func(*session.Config)
	Logger  *slog.Logger
	// ContextGrace is how long a call context stays valid after its call
	// ends (sparrow.hub.context); default 2 s. It runs on Clock.
	ContextGrace time.Duration
	// DialTimeout bounds one attempt to dial a node; default 10 s.
	DialTimeout time.Duration
	// RedialBackoff is the first wait before redialing a dialed node after
	// a failed attempt or the end of its session, doubling up to
	// RedialBackoffMax, with jitter; defaults 500 ms and 30 s.
	RedialBackoff, RedialBackoffMax time.Duration
	// WaitingRedial is the longest wait between redial attempts while
	// calls wait for a dialed node; default 250 ms.
	WaitingRedial time.Duration
	// ShutdownSessionWait is how long a dialed node's session gets to end
	// after GoAway when the hub shuts down or stops its link; default 6 s.
	ShutdownSessionWait time.Duration
	// TransportLinger is how long the hub waits, once a session has
	// ended, for its transport to finish closing; default 3 s (the
	// WebTransport linger plus 1 s).
	TransportLinger time.Duration
	// DialLinger is the WebTransport linger of connections to nodes the
	// hub dials (webtransport.DefaultLinger, 2 s).
	DialLinger time.Duration
	// DialQUICConfig tunes the QUIC connections to nodes the hub dials
	// over WebTransport (idle timeout, keep-alive, handshake timeout); nil
	// uses quic-go's defaults.
	DialQUICConfig *quic.Config

	// Tests only. The scenario vectors fix the schema a session sees, so
	// the scenario test hides the own facets every session sees by the
	// fixed grants, and gives sparrow.interfaces a facet ID that leaves 16
	// to the first node.
	hideOwn           map[string]bool
	interfacesFacetID uint64
	nodesFacetID      uint64
	viewsFacetID      uint64
	assetsFacetID     uint64
}

// AnonymousPrincipal is the principal of a session without a credential
// (Options.Anonymous) and of anonymous hosted calls.
const AnonymousPrincipal = "anon:public"

// Hub is a running hub.
type Hub struct {
	o       Options
	trusted map[string]struct{} // o.TrustedIssuers, set once by New
	assets  *assets.Reader      // the hub's assets: those of mounts, then Options.Assets

	log   *slog.Logger
	clock session.Clock
	adm   *admin.Manager
	admH  session.Handler
	// commitMu is the lock all the managers share: one change of the hub's
	// state at a time (hub-admin slices, one_commit_at_a_time).
	commitMu sync.Mutex
	ctx      context.Context
	stop     context.CancelFunc

	mu         sync.Mutex
	tab        *table
	cfg        *admin.Config
	rev        uint64
	nodes      map[string]*node
	viewers    map[*viewer]struct{}
	decide     *decider
	docs       *docStore // the interface documents claims are verified against
	docsGained bool      // a check gained a document since the last settleDocs
	ifacesH    session.Handler
	ifacesID   uint64
	nodesID    uint64
	viewsID    uint64
	assetsID   uint64
	// statusCh is closed, and replaced, whenever the offline state of any
	// facet, or what a session may call, may have changed: the watches of
	// sparrow.nodes and the views of sparrow.views wait on it.
	statusCh  chan struct{}
	calls     map[*activeCall]struct{}
	contexts  map[string]*callContext
	ctxHeap   ctxHeap
	ctxTimer  session.Timer
	ctxNext   time.Time
	ctxGen    uint64
	adminID   uint64
	enrollID  uint64
	enr       *enroller
	enrH      session.Handler
	replays   keyauth.Replays
	classical classicalLog
	dropped   int // notifications to offline nodes (sparrow.hub.offline)
	closed    bool
	conns     map[transport.Conn]struct{} // connections ServeConn runs
	wg        sync.WaitGroup
	reconcile sync.Mutex        // serializes Apply
	slices    map[string]*slice // the slices of the applied document, by ID
	retained  map[string]*slice // removed slices a rollback of the hub's document would bring back
	views     map[string]*view  // composed views by viewer key
	ownFacets []listedFacet     // the hub's own facets, sealed

	// Counters for tests and benchmarks: views composed, and schema
	// updates sent to sessions.
	nComposed, nUpdated atomic.Int64
	nApplying           atomic.Int64 // documents whose sessions are being refreshed
}

// counters returns the number of views composed and of schema updates
// sent so far.
func (h *Hub) counters() (composed, updated int64) {
	return h.nComposed.Load(), h.nUpdated.Load()
}

// New opens the hub's state from the store and applies the persisted
// document. Close stops it.
func New(o Options) (*Hub, error) {
	if o.Store == nil {
		return nil, errors.New("hub: Options.Store is required")
	}
	if len(o.Bootstrap) == 0 {
		return nil, errors.New("hub: at least one bootstrap administrator is required")
	}
	trusted := map[string]struct{}{}
	for _, id := range o.TrustedIssuers {
		if !names.IsNodeID(id) {
			return nil, fmt.Errorf("hub: bad issuer ID %q", id)
		}
		if _, dup := trusted[id]; dup {
			return nil, fmt.Errorf("hub: issuer ID %q is used twice", id)
		}
		trusted[id] = struct{}{}
	}
	for _, list := range [][]Credential{o.Bootstrap, o.Tokens} {
		for _, c := range list {
			for _, p := range append([]string{c.Principal}, c.Groups...) {
				if issuer, refused := staticPrincipalRefused(trusted, p); refused {
					return nil, fmt.Errorf("hub: %q is named by the configuration, but only the issuer %q vouches for its people", p, issuer)
				}
			}
		}
	}
	for _, b := range o.Bootstrap {
		if !names.IsPrincipal(b.Principal) || (b.Token == "" && (!o.Keys || keyauth.FingerprintOf(b.Principal) == "")) {
			return nil, fmt.Errorf("hub: bad bootstrap administrator %q", b.Principal)
		}
	}
	switch o.ClassicalKeys {
	case "", ClassicalKeysAccept, ClassicalKeysRefuse:
	default:
		return nil, fmt.Errorf("hub: ClassicalKeys is %q or %q, not %q", ClassicalKeysAccept, ClassicalKeysRefuse, o.ClassicalKeys)
	}
	if o.SchemaName == "" {
		o.SchemaName = "sparrow-hub"
	}
	if o.SchemaVersion == "" {
		o.SchemaVersion = "1"
	}
	for _, d := range []struct {
		v   *time.Duration
		def time.Duration
	}{
		{&o.ConnectTimeout, DefaultConnectTimeout},
		{&o.ExpiryWarning, DefaultExpiryWarning},
		{&o.ContextGrace, DefaultContextGrace},
		{&o.DialTimeout, DefaultDialTimeout},
		{&o.RedialBackoff, DefaultRedialBackoff},
		{&o.RedialBackoffMax, DefaultRedialBackoffMax},
		{&o.WaitingRedial, DefaultWaitingRedial},
		{&o.ShutdownSessionWait, DefaultShutdownSessionWait},
		{&o.TransportLinger, DefaultTransportLinger},
	} {
		if *d.v <= 0 {
			*d.v = d.def
		}
	}
	if o.RedialBackoffMax < o.RedialBackoff {
		o.RedialBackoffMax = o.RedialBackoff
	}
	h := &Hub{o: o, log: o.Logger, clock: o.Clock, nodes: map[string]*node{}, viewers: map[*viewer]struct{}{}, views: map[string]*view{}, conns: map[transport.Conn]struct{}{},
		trusted: trusted, docs: newDocStore(), statusCh: make(chan struct{}), calls: map[*activeCall]struct{}{},
		contexts: map[string]*callContext{}}
	if h.log == nil {
		h.log = slog.New(slog.DiscardHandler)
	}
	if h.clock == nil {
		h.clock = session.RealClock{}
	}
	h.assets = assets.NewReader(newMountAssets(h, o.Assets))
	h.ctx, h.stop = context.WithCancel(context.Background())
	boot := map[string]bool{}
	for _, b := range o.Bootstrap {
		boot[b.Principal] = true
	}
	h.slices, h.retained = map[string]*slice{}, map[string]*slice{}
	h.decide = &decider{idx: newGrantIndex(nil), bootstrap: boot, enroll: o.Enroll != nil}
	tab, err := newTable(o.Store)
	if err != nil {
		return nil, err
	}
	h.tab = tab
	ak := facetKey{node: "", name: adminiface.Name, major: schema.Major(adminiface.Version)}
	if o.AdminFacetID != 0 {
		if o.AdminFacetID < schema.FirstFreeFacetID {
			return nil, errors.New("hub: AdminFacetID must be 16 or more")
		}
		for k, id := range tab.ids {
			if id == o.AdminFacetID && k != ak {
				return nil, fmt.Errorf("hub: facet ID %d is taken by %s/%s", id, k.node, k.name)
			}
		}
		tab.fix(ak, o.AdminFacetID)
	}
	h.adminID = tab.allocate(ak)
	if o.Enroll != nil {
		h.enrollID = tab.allocate(facetKey{node: "", name: EnrollFacetName, major: schema.Major(EnrollVersion)})
	}
	ik := facetKey{node: "", name: interfacesiface.FacetName, major: schema.Major(interfacesiface.Version)}
	if o.interfacesFacetID != 0 {
		tab.fix(ik, o.interfacesFacetID)
	}
	h.ifacesID = tab.allocate(ik)
	h.ifacesH = interfacesHandler(h)
	nk := facetKey{node: "", name: nodesiface.FacetName, major: schema.Major(nodesiface.Version)}
	if o.nodesFacetID != 0 {
		tab.fix(nk, o.nodesFacetID)
	}
	h.nodesID = tab.allocate(nk)
	vk := facetKey{node: "", name: viewsiface.FacetName, major: schema.Major(viewsiface.Version)}
	if o.viewsFacetID != 0 {
		tab.fix(vk, o.viewsFacetID)
	}
	h.viewsID = tab.allocate(vk)
	wk := facetKey{node: "", name: assets.FacetName, major: schema.Major(assets.Facet(0).Version)}
	if o.assetsFacetID != 0 {
		tab.fix(wk, o.assetsFacetID)
	}
	h.assetsID = tab.allocate(wk)
	for _, i := range o.Interfaces {
		if err := i.Validate(); err != nil {
			return nil, fmt.Errorf("hub: Options.Interfaces: %q: %w", i.Name, err)
		}
		doc, hash, err := newDocument(i)
		if err != nil {
			return nil, fmt.Errorf("hub: Options.Interfaces: %q: %w", i.Name, err)
		}
		h.docs.static[string(hash)] = doc
	}
	if err := h.docs.load(o.Store); err != nil {
		return nil, fmt.Errorf("hub: %s: %w", fileInterfaces, err)
	}
	if err := tab.save(); err != nil {
		return nil, err
	}
	h.adm, err = admin.NewManager(admin.Options{Store: o.Store, Clock: o.Clock, Logger: h.log,
		Lock: &h.commitMu, Env: h.hubEnv, OnConfirm: h.onHubConfirm})
	if err != nil {
		return nil, err
	}
	// A slice the confirmed document doesn't name keeps only its highest
	// revision (hub-admin slices, removed_slice_discarded).
	h.discardStaleSlices()
	if err := h.prepareSlices(); err != nil {
		return nil, err
	}
	h.admH = h.adm.Handler()
	if o.Enroll != nil {
		if h.enr, err = newEnroller(h, *o.Enroll); err != nil {
			return nil, err
		}
		h.enrH = h.enr.handler()
	}
	h.adm.Start(h)
	return h, nil
}

// SchemaFor returns the schema a client session of this principal gets
// (for the Web Profile's /connect and schema resources, package web). An
// empty principal is the anonymous viewer: only what everyone may see.
func (h *Hub) SchemaFor(principal string, groups []string) (*schema.Schema, error) {
	return h.viewFor(&viewer{h: h, kind: viewClient, actor: Actor{Principal: principal, Groups: groups}}).Canonical(), nil
}

// Admin returns the administration manager.
func (h *Hub) Admin() *admin.Manager { return h.adm }

// AdminFacetID returns the facet ID of sparrow.hub.admin.
func (h *Hub) AdminFacetID() uint64 { return h.adminID }

// Close shuts the hub down: GoAway(going_away) to every session, the dial
// loops of dialed nodes stopped, and every session closed within timeout.
func (h *Hub) Close(timeout time.Duration) {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	h.stopContextsLocked()
	vs := h.viewerListLocked()
	conns := make([]transport.Conn, 0, len(h.conns))
	for c := range h.conns {
		conns = append(conns, c)
	}
	nodes := make([]*node, 0, len(h.nodes))
	for _, n := range h.nodes {
		nodes = append(nodes, n)
	}
	h.mu.Unlock()
	for _, v := range vs {
		if s := v.session(); s != nil {
			s.GoAway(status.GoingAway, "hub shutting down", nil)
		}
	}
	var dls []*dialer
	for _, n := range nodes {
		if d := n.stopDial(); d != nil {
			dls = append(dls, d)
		}
	}
	deadline := time.Now().Add(timeout)
	for _, v := range vs {
		s := v.session()
		if s == nil && v.hsDone != nil {
			// A client whose handshake is still running (its Ready not yet
			// processed) may already consider the session open: wait for
			// the handshake, then send it GoAway too (sparrow.session.shutdown).
			select {
			case <-v.hsDone:
			case <-time.After(time.Until(deadline)):
			}
			if s = v.session(); s != nil {
				s.GoAway(status.GoingAway, "hub shutting down", nil)
			}
		}
		if s != nil {
			select {
			case <-s.Done():
			case <-time.After(time.Until(deadline)):
				s.Close(status.GoingAway, "hub shut down")
			}
		}
	}
	// A session is done before its transport has finished closing: the
	// WebTransport binding still finishes the shared lane and waits for the
	// peer's finish (up to its linger time) so that GoAway, written just
	// before, reaches the peer. Returning earlier lets the program exit
	// with GoAway unsent and the peer left waiting for its idle timeout.
	connWait := time.Until(deadline)
	if connWait < 0 {
		connWait = 0
	}
	connWait += h.o.TransportLinger
	connDeadline := time.After(connWait)
	for _, c := range conns {
		select {
		case <-c.Done():
		case <-connDeadline:
		}
	}
	for _, d := range dls {
		d.wait(time.Until(deadline) + h.o.ShutdownSessionWait) // a dialed session gets its time after its GoAway
	}
	h.mu.Lock()
	var ms []*admin.Manager
	for _, m := range []map[string]*slice{h.slices, h.retained} {
		for _, s := range m {
			ms = append(ms, s.mgr)
		}
	}
	h.mu.Unlock()
	for _, m := range ms {
		m.Stop()
	}
	h.stop()
	h.wg.Wait()
}

func (h *Hub) closing() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.closed
}

func (h *Hub) sessionConfig(cfg *session.Config) {
	cfg.Logger = h.log
	if h.o.Session != nil {
		h.o.Session(cfg)
	}
}

// ---------------------------------------------------------------------------
// Accepting connections: clients and dial-in nodes (sparrow.hub.node_links)
// ---------------------------------------------------------------------------

// ServeConn runs one accepted connection (WebTransport, WebSocket or any
// binding) until its session ends: a client, or a node or peer hub that
// dials in with ["link", credential].
func (h *Hub) ServeConn(ctx context.Context, conn transport.Conn) {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		_ = conn.Close(status.GoingAway, "hub shutting down")
		return
	}
	h.conns[conn] = struct{}{}
	h.mu.Unlock()
	defer func() {
		// Until the transport has closed (Close waits for it).
		t := time.NewTimer(h.o.TransportLinger)
		select {
		case <-conn.Done():
		case <-t.C:
		}
		t.Stop()
		h.mu.Lock()
		delete(h.conns, conn)
		h.mu.Unlock()
	}()
	v := &viewer{h: h, hsDone: make(chan struct{}), synced: make(chan struct{})}
	var dialIn *node
	var dialCred []byte
	cfg := session.Config{
		Handler: &sessHandler{h: h, v: v},
		Authenticate: func(ctx context.Context, hello *wire.Hello) (string, error) {
			a, n, cred, err := h.authenticate(ctx, hello)
			if err != nil {
				return "", err
			}
			if n != nil {
				v.node = n
				v.kind = kindFor(n)
				dialIn, dialCred = n, cred
				return names.NodePrincipal(n.id), nil
			}
			v.kind = viewClient
			v.smu.Lock()
			v.actor = a
			v.smu.Unlock()
			return a.Principal, nil
		},
		PropsFor: func(principal string) wire.TextMap {
			if v.node != nil {
				return nil
			}
			// A person learns who the hub took them to be.
			return wire.TextMap{"principal": cbor.AppendText(nil, principal)}
		},
		ClientSchemaLimit: func(principal string) int {
			if v.node != nil {
				return -1 // no 64 KiB limit between a hub and its nodes (sparrow.hub.node_links)
			}
			return 0
		},
		SchemaFor: func(ctx context.Context, principal string, hello *wire.Hello) (*schema.Schema, error) {
			if !h.addOpenViewer(v) {
				return nil, &session.Error{Code: status.GoingAway, Message: "hub shutting down"}
			}
			return h.viewFor(v), nil
		},
		AcceptClientSchema: func(ctx context.Context, principal string, s *schema.Schema) error {
			if v.node == nil {
				return nil // client facets are scoped to the session (sparrow.hub.composition)
			}
			_, q, err := h.checkNodeFacets(v.node, s)
			if err != nil {
				return err
			}
			v.setInitQuarantined(q)
			return nil
		},
		OnPeerSchemaUpdate: func(ctx context.Context, s *session.Session, u *session.PeerSchemaUpdate) error {
			if v.node == nil {
				return nil
			}
			return h.nodeSchemaUpdate(v, u)
		},
		OnAuthRefresh: func(ctx context.Context, s *session.Session, a *wire.Auth) (*wire.AuthStatus, error) {
			return h.authRefresh(ctx, v, s, a)
		},
	}
	h.sessionConfig(&cfg)
	src := sourceOf(ctx)
	s, err := session.NewServer(ctx, conn, cfg)
	if err != nil {
		close(v.hsDone)
		close(v.synced)
		h.removeViewer(v)
		if src != "" {
			h.log.Debug("handshake failed", "err", err, "remote", src)
		} else {
			h.log.Debug("handshake failed", "err", err)
		}
		return
	}
	v.setSession(s)
	args := []any{"principal", s.Principal()}
	if src != "" {
		args = append(args, "remote", src)
	}
	h.logTLSGroup(conn, "session", args...)
	close(v.hsDone)
	v.refresh()
	close(v.synced)
	if h.closing() {
		// Close began while the handshake ran (it waits for this session).
		s.GoAway(status.GoingAway, "hub shutting down", nil)
	}
	if dialIn != nil {
		l := &link{n: dialIn, sess: s, v: v, kind: linkDialIn, cred: dialCred, credName: dialIn.credentialName()}
		h.attach(dialIn, l)
	} else {
		h.armExpiry(v, s)
	}
	<-s.Done()
	v.stopExpiry()
	h.removeViewer(v)
}

// authRefresh handles AuthRefresh (sparrow.session.control): the new credential must be for the
// same principal and login session as the original one, and then extends
// the session's expiry; anything else closes the session with
// GoAway(unauthenticated).
func (h *Hub) authRefresh(ctx context.Context, v *viewer, s *session.Session, a *wire.Auth) (*wire.AuthStatus, error) {
	if v.kind != viewClient {
		return nil, &session.Error{Code: status.Unauthenticated, Message: "a node link does not refresh its credential"}
	}
	hello := wire.Hello{}
	if old := s.Hello(); old != nil {
		hello = *old
	}
	hello.Auth = a
	na, n, _, err := h.authenticate(ctx, &hello)
	if err != nil {
		return nil, err
	}
	v.smu.Lock()
	old := v.actor
	v.smu.Unlock()
	if n != nil || na.Principal != old.Principal || na.LoginSession != old.LoginSession {
		return nil, &session.Error{Code: status.Unauthenticated, Message: "AuthRefresh must present a credential for the same principal and login session"}
	}
	v.smu.Lock()
	groupsChanged := strings.Join(v.actor.Groups, "\x00") != strings.Join(na.Groups, "\x00")
	v.actor.Expires = na.Expires
	v.actor.Groups = na.Groups
	v.smu.Unlock()
	h.armExpiry(v, s)
	if groupsChanged {
		go func() { // permissions changed (sparrow.session.control)
			h.mu.Lock()
			h.statusChangedLocked() // the views derived for the session
			h.mu.Unlock()
			v.refresh()
			h.recheckCalls()
		}()
	}
	st := &wire.AuthStatus{Status: uint64(status.OK)}
	if !na.Expires.IsZero() {
		t := cbor.Unix(na.Expires.Unix())
		st.ExpiresAt = &t
	}
	return st, nil
}

// armExpiry schedules the AuthStatus warning and the end of a client
// session whose authentication expires (sparrow.session.control).
func (h *Hub) armExpiry(v *viewer, s *session.Session) {
	v.smu.Lock()
	defer v.smu.Unlock()
	for _, t := range v.expiry {
		t.Stop()
	}
	v.expiry = nil
	exp := v.actor.Expires
	if exp.IsZero() {
		return
	}
	left := exp.Sub(h.clock.Now())
	if left <= 0 {
		go s.GoAway(status.Unauthenticated, "the login session has ended", nil)
		return
	}
	at := cbor.Unix(exp.Unix())
	warn := left - h.o.ExpiryWarning
	if warn < 0 {
		warn = 0
	}
	v.expiry = append(v.expiry,
		h.clock.AfterFunc(warn, func() {
			_ = s.SendAuthStatus(&wire.AuthStatus{Status: uint64(status.OK), ExpiresAt: &at})
		}),
		h.clock.AfterFunc(left, func() {
			s.GoAway(status.Unauthenticated, "the login session has ended", nil)
		}))
}

// EndLoginSession closes every client session of a login session with
// GoAway(unauthenticated), for a host that revokes a sid at logout (sparrow.web.tickets).
func (h *Hub) EndLoginSession(sid string) int {
	if sid == "" {
		return 0
	}
	h.mu.Lock()
	var ss []*session.Session
	var pending []*viewer
	for v := range h.viewers {
		v.smu.Lock()
		match := v.kind == viewClient && v.actor.LoginSession == sid
		v.smu.Unlock()
		if !match {
			continue
		}
		switch s := v.session(); {
		case s != nil:
			select {
			case <-s.Done(): // already ended
			default:
				ss = append(ss, s)
			}
		case v.hsDone != nil:
			// Still in the handshake: the client may already consider
			// the session open, so it is ended as soon as it is set up.
			pending = append(pending, v)
		}
	}
	h.mu.Unlock()
	for _, s := range ss {
		s.GoAway(status.Unauthenticated, "logged out", nil)
	}
	for _, v := range pending {
		go func(v *viewer) {
			<-v.hsDone
			if s := v.session(); s != nil {
				s.GoAway(status.Unauthenticated, "logged out", nil)
			}
		}(v)
	}
	return len(ss) + len(pending)
}

// authenticate maps Hello.auth to a client actor or a dial-in node.
func (h *Hub) authenticate(ctx context.Context, hello *wire.Hello) (Actor, *node, []byte, error) {
	if hello.Auth == nil && h.o.Anonymous && !SignInRequired(ctx) {
		return Actor{Principal: AnonymousPrincipal}, nil, nil, nil
	}
	if hello.Auth == nil {
		if h.o.Authenticate != nil {
			return h.customAuth(ctx, hello)
		}
		return Actor{}, nil, nil, &session.Error{Code: status.Unauthenticated, Message: "a credential is required"}
	}
	switch hello.Auth.Scheme {
	case "link":
		cred, ok := credentialBytes(hello.Auth.Credentials)
		if !ok {
			return Actor{}, nil, nil, &session.Error{Code: status.Unauthenticated, Message: "a link credential is a string or bytes"}
		}
		n, err := h.nodeForCredential(cred)
		return Actor{}, n, cred, err
	case keyauth.Scheme:
		if h.o.Keys {
			now := h.clock.Now()
			c, err := keyauth.Verify(hello.Auth, h.o.KeyAudiences, now)
			if err != nil {
				return Actor{}, nil, nil, &session.Error{Code: status.Unauthenticated, Message: err.Error()}
			}
			if c.Type == keyauth.Ed25519 && h.o.ClassicalKeys == ClassicalKeysRefuse {
				return Actor{}, nil, nil, &session.Error{Code: status.Unauthenticated, Message: RefusedClassicalKey}
			}
			if !h.replays.Use(c, now) {
				return Actor{}, nil, nil, &session.Error{Code: status.Unauthenticated, Message: "this key credential was already used; sign a new one"}
			}
			p := keyauth.Principal(c.Fingerprint)
			if c.Type == keyauth.Ed25519 {
				h.classical.note(h, p, now)
			}
			return Actor{Principal: p}, nil, nil, nil
		}
	case "bearer":
		tok, ok := credentialBytes(hello.Auth.Credentials)
		if ok {
			for _, list := range [][]Credential{h.o.Bootstrap, h.o.Tokens} {
				for _, c := range list {
					if c.Token != "" && subtle.ConstantTimeCompare([]byte(c.Token), tok) == 1 {
						return Actor{Principal: c.Principal, Groups: c.Groups}, nil, nil, nil
					}
				}
			}
		}
	}
	if h.o.Authenticate != nil {
		return h.customAuth(ctx, hello)
	}
	return Actor{}, nil, nil, &session.Error{Code: status.Unauthenticated, Message: "credential rejected"}
}

func (h *Hub) customAuth(ctx context.Context, hello *wire.Hello) (Actor, *node, []byte, error) {
	a, err := h.o.Authenticate(ctx, hello)
	if err != nil {
		return Actor{}, nil, nil, err
	}
	if !names.IsPrincipal(a.Principal) || hasPrefix(a.Principal, "peer:") || hasPrefix(a.Principal, "node:") {
		return Actor{}, nil, nil, &session.Error{Code: status.Unauthenticated, Message: "the authenticator returned a principal a client cannot have"}
	}
	return a, nil, nil, nil
}

// staticPrincipalRefused reports whether a principal the configuration
// names, such as a bootstrap administrator or a static token, has the issuer
// ID of a trusted issuer as its "@" suffix (sparrow.hub.authorization,
// static_principals), and that ID.
func staticPrincipalRefused(trusted map[string]struct{}, p string) (string, bool) {
	issuer, ok := names.IssuerOf(p)
	if !ok {
		return "", false
	}
	_, t := trusted[issuer]
	return issuer, t
}

// StaticPrincipalRefused reports whether a hub that trusts the issuers with
// these issuer IDs refuses p as a principal its configuration names. The
// conformance vectors use it.
func StaticPrincipalRefused(trustedIssuers []string, p string) bool {
	t := map[string]struct{}{}
	for _, id := range trustedIssuers {
		t[id] = struct{}{}
	}
	_, refused := staticPrincipalRefused(t, p)
	return refused
}

func hasPrefix(s, p string) bool { return len(s) >= len(p) && s[:len(p)] == p }

func credentialBytes(raw cbor.Raw) ([]byte, bool) {
	d := cbor.NewDecoder(raw)
	if m, err := d.PeekMajor(); err == nil {
		switch m {
		case cbor.MajorText:
			s, err := d.Text()
			return []byte(s), err == nil
		case cbor.MajorBytes:
			b, err := d.Bytes()
			return b, err == nil
		}
	}
	return nil, false
}

// nodeForCredential finds the dial-in node a link credential belongs to.
func (h *Hub) nodeForCredential(cred []byte) (*node, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range sortedNodeIDs(h.nodes) {
		n := h.nodes[id]
		name := n.credentialName()
		if name == "" {
			continue
		}
		v, ok := h.nodeSecretLocked(n, name)
		if ok && subtle.ConstantTimeCompare(v, cred) == 1 {
			if !n.cfg.IsEnabled() {
				// A disabled node's credential is refused like any unknown
				// one (sparrow.hub.node_links).
				return nil, &session.Error{Code: status.Unauthenticated, Message: "node " + id + " is disabled"}
			}
			return n, nil
		}
	}
	// Only a node configured to dial in has a dial-in credential (sparrow.hub.node_links).
	return nil, &session.Error{Code: status.Unauthenticated, Message: "unknown link credential"}
}

func sortedNodeIDs(m map[string]*node) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// ---------------------------------------------------------------------------
// HTTP endpoints
// ---------------------------------------------------------------------------

// WebSocketHandler returns an http.Handler that accepts Sparrow WebSocket
// connections (sparrow.streams.websocket). checkOrigin may be nil for the default same-origin
// check.
func (h *Hub) WebSocketHandler(checkOrigin func(*http.Request) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, &websocket.AcceptOptions{CheckOrigin: checkOrigin})
		if err != nil {
			return
		}
		h.ServeConn(h.connContext(r), c)
	})
}

// signInKey marks the context of a connection whose session must sign in
// (SignInOnly).
type signInKey struct{}

// SignInOnly marks the requests next serves, so that the sessions
// WebSocketHandler or WebTransportHandler accepts from them must bring a
// credential although Options.Anonymous is set: a public listener's, while
// private ones may stay anonymous.
func SignInOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), signInKey{}, true)))
	})
}

// SignInRequired says whether SignInOnly marked ctx, a request's.
func SignInRequired(ctx context.Context) bool { return ctx.Value(signInKey{}) != nil }

// proxySourceKey marks a request whose address a PROXY protocol header
// named, so that X-Forwarded-For does not replace it.
type proxySourceKey struct{}

// WithProxySource marks ctx as a request whose source address came from a
// PROXY protocol header.
func WithProxySource(ctx context.Context) context.Context {
	return context.WithValue(ctx, proxySourceKey{}, true)
}

// ProxySource says whether WithProxySource marked ctx.
func ProxySource(ctx context.Context) bool { return ctx.Value(proxySourceKey{}) != nil }

// sourceKey marks a connection's context with the source address its logs
// name (sparrow.reference_server.session_source).
type sourceKey struct{}

// WithSource returns ctx carrying addr as the source of the connection
// serving it: its socket peer, or the address a PROXY protocol header named.
func WithSource(ctx context.Context, addr string) context.Context {
	return context.WithValue(ctx, sourceKey{}, addr)
}

// sourceOf returns the source WithSource stored in ctx, or "" without one.
func sourceOf(ctx context.Context) string {
	s, _ := ctx.Value(sourceKey{}).(string)
	return s
}

func (h *Hub) connContext(r *http.Request) context.Context {
	ctx := WithSource(h.ctx, r.RemoteAddr)
	if SignInRequired(r.Context()) {
		return context.WithValue(ctx, signInKey{}, true)
	}
	return ctx
}

// WebTransportHandler returns the handler to mount on a WebTransport
// server's HTTP/3 handler at the session path.
func (h *Hub) WebTransportHandler(s *webtransport.Server) http.Handler {
	return s.Handler(func(c *webtransport.Conn, r *http.Request) { h.ServeConn(h.connContext(r), c) })
}
