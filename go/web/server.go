// Package web implements the hub side of the Sparrow Web Profile (
// sparrow.web): POST /sparrow/connect with pluggable HTTP authentication and
// single-use HMAC tickets (sparrow.web.connect and sparrow.web.tickets), the schema
// resource and the asset endpoint (sparrow.web.resources, sparrow.assets.endpoint) with
// their caching rules and hash checks, the web.* annotations a hub publishes
// (sparrow.web.modules), and a client (Client, Accept) that follows the browser rules:
// hostApi ranges and asset hashes checked before any module runs.
package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
)

// Paths of the Web Profile resources.
const (
	AuthPath    = "/sparrow/auth"
	ConnectPath = "/sparrow/connect"
	SchemaPath  = "/sparrow/schema/"
)

// Host is what the Web Profile server needs from the hub.
type Host interface {
	// SchemaFor returns the schema a session of this principal would get.
	// An empty principal is the anonymous viewer: what every user may see.
	SchemaFor(principal string, groups []string) (*schema.Schema, error)
}

// Endpoints are the session endpoints /connect returns, WebTransport
// first, WebSocket as the fallback (sparrow.web.connect).
type Endpoints struct {
	WebTransport string `json:"webtransport,omitempty"`
	WebSocket    string `json:"websocket,omitempty"`
}

// ServerOptions configure a Server.
type ServerOptions struct {
	Tickets   *Tickets
	Auth      Authenticator
	Host      Host
	Endpoints Endpoints
	// CertHashes are the SHA-256 hashes of the certificate, returned as
	// serverCertificateHashes for a self-signed WebTransport endpoint.
	CertHashes [][]byte
	// AllowedOrigins are origins allowed besides the endpoint's own; "*"
	// allows every origin. Requests from them get CORS headers.
	AllowedOrigins []string
	// MinHostAPI is the lowest client hostApi this host serves; an older
	// client gets 426 (sparrow.web.connect).
	MinHostAPI string
	// Assets is where the bytes of assets come from, the hub's own store
	// and the upstreams of its mounts first (sparrow.assets.endpoint.any_source).
	Assets AssetSource
	// AuthInfo is optional public auth discovery metadata served at GET /sparrow/auth.
	AuthInfo *AuthDiscovery
	Logger   *slog.Logger
}

// Server serves /sparrow/connect, /sparrow/schema/{hash} and
// /sparrow/assets/{hash}.
type Server struct {
	o   ServerOptions
	log *slog.Logger

	mu        sync.Mutex
	schemas   map[string]*cachedSchema // schema hash -> bytes and who saw it
	order     []string
	manifests *manifestCache // decoded manifests by hash
}

type cachedSchema struct {
	bytes      []byte
	principals map[string]bool
}

// NewServer returns a Server.
func NewServer(o ServerOptions) (*Server, error) {
	if o.Tickets == nil || o.Auth == nil || o.Host == nil {
		return nil, errors.New("web: Tickets, Auth and Host are required")
	}
	if o.Tickets.Audience == "" {
		return nil, errors.New("web: the ticket audience (this edge instance) is required")
	}
	if o.MinHostAPI != "" {
		if _, err := ParseVersion(o.MinHostAPI); err != nil {
			return nil, fmt.Errorf("web: MinHostAPI: %v", err)
		}
	}
	s := &Server{o: o, log: o.Logger, schemas: map[string]*cachedSchema{}, manifests: newManifestCache()}
	if s.log == nil {
		s.log = slog.New(slog.DiscardHandler)
	}
	return s, nil
}

// Tickets returns the ticket issuer and verifier.
func (s *Server) Tickets() *Tickets { return s.o.Tickets }

// ServeHTTP routes the four resources.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !s.cors(w, r) {
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	switch {
	case r.URL.Path == AuthPath:
		s.authInfo(w, r)
	case r.URL.Path == ConnectPath:
		s.connect(w, r)
	case strings.HasPrefix(r.URL.Path, SchemaPath):
		s.schema(w, r)
	case strings.HasPrefix(r.URL.Path, AssetsPath):
		s.assets(w, r)
	default:
		http.NotFound(w, r)
	}
}

// Mount registers the server's paths on a mux.
func (s *Server) Mount(mux *http.ServeMux) {
	mux.Handle(AuthPath, s)
	mux.Handle(ConnectPath, s)
	mux.Handle(SchemaPath, s)
	mux.Handle(AssetsPath, s)
}

func (s *Server) authInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	info := s.o.AuthInfo
	if info == nil {
		info = &AuthDiscovery{Modes: []string{"bearer"}}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(info)
}

func (s *Server) originAllowed(r *http.Request, origin string) bool {
	for _, a := range s.o.AllowedOrigins {
		if a == "*" || a == origin {
			return true
		}
	}
	u, err := url.Parse(origin)
	return err == nil && u.Host == r.Host
}

// cors answers for a cross-origin request from an allowed origin and
// reports false for a disallowed one.
func (s *Server) cors(w http.ResponseWriter, r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	if !s.originAllowed(r, o) {
		return false
	}
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", o)
	h.Set("Access-Control-Allow-Credentials", "true")
	h.Add("Vary", "Origin")
	if r.Method == http.MethodOptions {
		h.Set("Access-Control-Allow-Methods", "GET, POST")
		h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		h.Set("Access-Control-Max-Age", "600")
	}
	return true
}

// ---------------------------------------------------------------------------
// /sparrow/connect (sparrow.web.connect and sparrow.web.tickets)
// ---------------------------------------------------------------------------

// ClientInfo describes the client in a connect request.
type ClientInfo struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
	HostAPI string `json:"hostApi,omitempty"`
}

// ConnectRequest is the JSON body of POST /sparrow/connect: a connect, or
// the refresh form.
type ConnectRequest struct {
	Client          *ClientInfo `json:"client,omitempty"`
	KnownSchemaHash string      `json:"knownSchemaHash,omitempty"`
	Refresh         *struct {
		Endpoint string `json:"endpoint"`
	} `json:"refresh,omitempty"`
}

// ConnectResponse is the 200 answer to a connect request (sparrow.web.connect).
type ConnectResponse struct {
	Ticket                  string    `json:"ticket"`
	TicketExpiresAt         string    `json:"ticketExpiresAt"`
	SessionExpiresAt        string    `json:"sessionExpiresAt"`
	Endpoints               Endpoints `json:"endpoints"`
	ProtocolVersions        []uint64  `json:"protocolVersions"`
	SchemaHash              string    `json:"schemaHash"`
	SchemaURL               string    `json:"schemaUrl"`
	ServerCertificateHashes []string  `json:"serverCertificateHashes"`
}

// RefreshResponse is the answer to the refresh form: only a new ticket
// (sparrow.web.tickets).
type RefreshResponse struct {
	Ticket string `json:"ticket"`
}

func (s *Server) connect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	// CSRF-safe requests only: a JSON body with Content-Type
	// application/json (sparrow.web.connect).
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	login, err := s.o.Auth.Authenticate(r)
	if err != nil || login == nil {
		http.Error(w, "log in again", http.StatusUnauthorized)
		return
	}
	if login.Cookie {
		// A cookie login also needs an allowed Origin (sparrow.web.connect).
		if o := r.Header.Get("Origin"); o == "" || !s.originAllowed(r, o) {
			http.Error(w, "a cookie-authenticated request needs an allowed Origin", http.StatusForbidden)
			return
		}
	}
	if !login.Expires.After(s.o.Tickets.now()) {
		http.Error(w, "the login session has ended", http.StatusUnauthorized)
		return
	}
	var req ConnectRequest
	dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "bad JSON body", http.StatusBadRequest)
		return
	}
	if req.Refresh != nil {
		s.refresh(w, login, req.Refresh.Endpoint)
		return
	}
	// A request without client comes from a program that loads no modules,
	// such as a hub opening a mount: the minimum hostApi is for clients that
	// do (no_client_info).
	if s.o.MinHostAPI != "" && req.Client != nil {
		api := req.Client.HostAPI
		v, err := ParseVersion(api)
		if err != nil {
			http.Error(w, "client.hostApi must be a semver version", http.StatusBadRequest)
			return
		}
		min, _ := ParseVersion(s.o.MinHostAPI)
		if v.Compare(min) < 0 {
			http.Error(w, "hostApi "+api+" is too old for this host (needs "+s.o.MinHostAPI+")", http.StatusUpgradeRequired)
			return
		}
	}
	sc, hash, err := s.schemaFor(login)
	if err != nil {
		s.log.Error("web: cannot compose the schema", "principal", login.Principal, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	_ = sc
	ticket, c, err := s.o.Tickets.Issue(login)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	resp := ConnectResponse{Ticket: ticket, TicketExpiresAt: c.ExpiresAt().UTC().Format(time.RFC3339),
		SessionExpiresAt: login.Expires.UTC().Format(time.RFC3339), Endpoints: s.o.Endpoints,
		ProtocolVersions: []uint64{session.ProtocolVersion}, SchemaHash: b64.EncodeToString(hash), SchemaURL: SchemaPath + b64.EncodeToString(hash)}
	for _, h := range s.o.CertHashes {
		resp.ServerCertificateHashes = append(resp.ServerCertificateHashes, b64.EncodeToString(h))
	}
	writeJSON(w, resp)
}

func (s *Server) refresh(w http.ResponseWriter, login *Login, endpoint string) {
	if endpoint == "" || (endpoint != s.o.Endpoints.WebTransport && endpoint != s.o.Endpoints.WebSocket) {
		http.Error(w, "refresh.endpoint is not an endpoint of this edge", http.StatusBadRequest)
		return
	}
	ticket, _, err := s.o.Tickets.Issue(login)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, RefreshResponse{Ticket: ticket})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func (t *Tickets) now() time.Time {
	t.init()
	return t.Now()
}

// schemaFor composes the principal's schema and remembers its bytes for
// GET /sparrow/schema/{hash}.
func (s *Server) schemaFor(l *Login) (*schema.Schema, []byte, error) {
	sc, err := s.o.Host.SchemaFor(l.Principal, l.Groups)
	if err != nil {
		return nil, nil, err
	}
	h, err := sc.Hash()
	if err != nil {
		return nil, nil, err
	}
	b, err := sc.CanonicalBytes()
	if err != nil {
		return nil, nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.schemas[string(h)]
	if c == nil {
		c = &cachedSchema{bytes: b, principals: map[string]bool{}}
		s.schemas[string(h)] = c
		s.order = append(s.order, string(h))
		if len(s.order) > 256 {
			delete(s.schemas, s.order[0])
			s.order = s.order[1:]
		}
	}
	c.principals[l.Principal] = true
	return sc, h, nil
}

// ---------------------------------------------------------------------------
// /sparrow/schema/{hash} (sparrow.web.resources) and /sparrow/assets/{hash}
// (sparrow.assets.endpoint)
// ---------------------------------------------------------------------------

const immutable = "max-age=31536000, immutable"

func (s *Server) schema(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	hash, err := b64.DecodeString(strings.TrimPrefix(r.URL.Path, SchemaPath))
	if err != nil || len(hash) != 33 {
		http.NotFound(w, r)
		return
	}
	login, err := s.o.Auth.Authenticate(r)
	if err != nil || login == nil {
		http.Error(w, "log in again", http.StatusUnauthorized)
		return
	}
	if _, _, err := s.schemaFor(login); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	s.mu.Lock()
	c := s.schemas[string(hash)]
	ok := c != nil && c.principals[login.Principal]
	var b []byte
	if ok {
		b = c.bytes
	}
	s.mu.Unlock()
	if !ok {
		// Unknown, or a schema of another principal: never revealed.
		http.NotFound(w, r)
		return
	}
	// Schemas differ by permission here, so they are always private (sparrow.web.resources).
	w.Header().Set("Content-Type", "application/cbor")
	w.Header().Set("Cache-Control", "private, "+immutable)
	w.Header().Set("ETag", `"`+b64.EncodeToString(hash)+`"`)
	_, _ = w.Write(b)
}

// ---------------------------------------------------------------------------
// /sparrow/assets/{hash} (sparrow.assets.endpoint)
// ---------------------------------------------------------------------------

// manifestCacheMax bounds the decoded manifests a server keeps by hash.
const manifestCacheMax = 256

// manifestEntry is one cached manifest. A manifest that is obtainable but
// not valid is a cache entry like any other and counts as no entries
// (sparrow.assets.endpoint.invalid_manifest_reaches_nothing); found is false
// only while the bytes cannot be got, which is never cached.
type manifestEntry struct {
	hash    string
	decoded *Manifest // nil when the manifest is not a valid one
	valid   bool
	found   bool
}

type manifestCache struct {
	mu    sync.Mutex
	order []*manifestEntry // front is the most recent
	byKey map[string]*manifestEntry
}

func newManifestCache() *manifestCache { return &manifestCache{byKey: map[string]*manifestEntry{}} }

func (c *manifestCache) get(hash []byte) *manifestEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.byKey[string(hash)]
	if e == nil {
		return nil
	}
	c.touch(e)
	return e
}

func (c *manifestCache) put(e *manifestEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.byKey[e.hash] != nil {
		return
	}
	c.byKey[e.hash] = e
	c.order = append([]*manifestEntry{e}, c.order...)
	if len(c.order) > manifestCacheMax {
		last := c.order[len(c.order)-1]
		c.order = c.order[:len(c.order)-1]
		delete(c.byKey, last.hash)
	}
}

func (c *manifestCache) touch(e *manifestEntry) {
	for i, x := range c.order {
		if x == e {
			c.order = append(c.order[:i], c.order[i+1:]...)
			break
		}
	}
	c.order = append([]*manifestEntry{e}, c.order...)
}

// manifest returns the decoded manifest a facet names, from the cache when
// it is there and from the asset source when it is not. found is false when
// the bytes are unobtainable, which the caller answers 503 for; a failure is
// never cached, so a client can try again later
// (sparrow.assets.endpoint.unavailable_asset). A manifest that is obtainable
// but not valid is cached like any other and counts as no entries
// (sparrow.assets.endpoint.invalid_manifest_reaches_nothing).
func (s *Server) manifest(ctx context.Context, hash []byte) (m *Manifest, valid, found bool) {
	if e := s.manifests.get(hash); e != nil {
		return e.decoded, e.valid, e.found
	}
	e := &manifestEntry{hash: string(hash)}
	if b, ok := s.open(ctx, hash); ok {
		e.found = true
		if m, err := DecodeManifest(b); err == nil {
			e.decoded, e.valid = m, true
		}
		s.manifests.put(e)
	}
	return e.decoded, e.valid, e.found
}

// open gets an asset's bytes and checks them against their hash before
// anything is served: bytes that do not match are never served, and an
// asset over 16 MiB is refused (sparrow.assets.endpoint.check_before_serving,
// sparrow.assets.endpoint.large_assets).
func (s *Server) open(ctx context.Context, hash []byte) ([]byte, bool) {
	if s.o.Assets == nil {
		return nil, false
	}
	b, ok := s.o.Assets.Open(ctx, hash)
	if !ok || len(b) > MaxAsset || !bytes.Equal(AssetHash(b), hash) {
		return nil, false
	}
	return b, true
}

// reach reports what sc says about a hash (sparrow.assets.endpoint): the media
// types and sizes of the entries that reach it, whether it is a facet's
// manifest itself, whether any facet the schema lists reaches it, and
// whether a manifest needed to decide could not be obtained.
func (s *Server) reach(ctx context.Context, sc *schema.Schema, hash []byte) (mediaTypes []string, sizes []uint64, isManifest, found, unavailable bool) {
	for i := range sc.Facets {
		mh, ok, err := ManifestHash(&sc.Facets[i])
		if err != nil || !ok {
			// A malformed reference reaches nothing: the hub refuses such a
			// facet, so a schema a host serves lists none.
			continue
		}
		if bytes.Equal(mh, hash) {
			// The manifest itself is reachable whatever its entries say:
			// its own bytes may still be served by its hash.
			isManifest = true
			found = true
		}
		m, valid, have := s.manifest(ctx, mh)
		if !have {
			// A manifest the schema needs to decide whose bytes the host
			// cannot get (sparrow.assets.endpoint.unavailable_asset).
			unavailable = true
			continue
		}
		if !valid {
			// An invalid manifest counts as no entries.
			continue
		}
		for j := range m.Assets {
			if e := &m.Assets[j]; bytes.Equal(e.Hash, hash) {
				mediaTypes = append(mediaTypes, e.MediaType)
				sizes = append(sizes, e.Size)
				found = true
			}
		}
	}
	return mediaTypes, sizes, isManifest, found, unavailable && !found
}

func (s *Server) assets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	hs := strings.TrimPrefix(r.URL.Path, AssetsPath)
	hash, err := b64.DecodeString(hs)
	if err != nil || !isAssetHash(hash) || strings.Contains(hs, "/") {
		http.NotFound(w, r)
		return
	}
	// The order is fixed. Public first: a hash the anonymous view reaches,
	// and only that one, needs no login (sparrow.assets.endpoint.asset_authentication).
	if anon, err := s.o.Host.SchemaFor("", nil); err == nil && anon != nil {
		mt, sizes, isManifest, found, _ := s.reach(r.Context(), anon, hash)
		if found {
			s.serveAsset(r.Context(), w, hash, mt, sizes, isManifest, true)
			return
		}
	} else if err != nil {
		s.log.Error("web: cannot compose the anonymous schema", "err", err)
	}
	// Every other hash needs the same authentication as /connect, before
	// the host says whether it holds it: a request without a sign-in learns
	// nothing about which hashes a protected host holds.
	login, err := s.o.Auth.Authenticate(r)
	if err != nil || login == nil {
		http.Error(w, "log in again", http.StatusUnauthorized)
		return
	}
	sc, err := s.o.Host.SchemaFor(login.Principal, login.Groups)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	mt, sizes, isManifest, found, unavailable := s.reach(r.Context(), sc, hash)
	if unavailable {
		s.unavailable(w)
		return
	}
	if !found {
		// No facet this requester sees reaches the hash, whether or not
		// the host holds the bytes (sparrow.assets.endpoint.unreachable_not_found).
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "no facet you see reaches this asset", http.StatusNotFound)
		return
	}
	s.serveAsset(r.Context(), w, hash, mt, sizes, isManifest, false)
}

// serveAsset serves the bytes of an asset the requester's schema reaches,
// with the entries' media type (sparrow.assets.endpoint.asset_media_type) and
// the caching and sandbox headers (asset_caching, no_sniffing, sandboxed_assets).
func (s *Server) serveAsset(ctx context.Context, w http.ResponseWriter, hash []byte, mediaTypes []string, sizes []uint64, isManifest, public bool) {
	b, ok := s.open(ctx, hash)
	if !ok {
		s.unavailable(w)
		return
	}
	for _, size := range sizes {
		if uint64(len(b)) != size {
			// The bytes do not have the size every entry that reaches them
			// names, which serves like a hash mismatch
			// (sparrow.assets.endpoint.check_before_serving).
			s.log.Error("web: asset bytes do not match their entry's size", "hash", b64.EncodeToString(hash), "size", size)
			s.unavailable(w)
			return
		}
	}
	ct := "application/octet-stream"
	if mt, ok := commonMediaType(mediaTypes); ok {
		ct = mt
	} else if len(mediaTypes) == 0 && isManifest {
		ct = "application/cbor"
	}
	h := w.Header()
	cc := "private, " + immutable
	if public {
		cc = "public, " + immutable
	}
	h.Set("Content-Type", ct)
	h.Set("Cache-Control", cc)
	h.Set("ETag", `"`+b64.EncodeToString(hash)+`"`)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "sandbox")
	_, _ = w.Write(b)
}

// commonMediaType returns the media type every reaching entry gives, and
// false when there are none or they disagree
// (sparrow.assets.endpoint.asset_media_type).
func commonMediaType(types []string) (string, bool) {
	if len(types) == 0 {
		return "", false
	}
	for _, t := range types[1:] {
		if t != types[0] {
			return "", false
		}
	}
	return types[0], true
}

// unavailable answers AssetUnavailable, with nothing cached
// (sparrow.assets.endpoint.unavailable_asset).
func (s *Server) unavailable(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	http.Error(w, "the host cannot serve this asset now", http.StatusServiceUnavailable)
}

// EncodeHash is the base64url (no padding) form of a hash used in JSON and
// URLs (sparrow.web.connect).
func EncodeHash(h []byte) string { return b64.EncodeToString(h) }

// DecodeHash parses EncodeHash's form.
func DecodeHash(s string) ([]byte, error) { return b64.DecodeString(s) }
