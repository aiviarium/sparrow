// Package web implements the hub side of the Sparrow Web Profile (
// sparrow.web): POST /sparrow/connect with pluggable HTTP authentication and
// single-use HMAC tickets (sparrow.web.connect and sparrow.web.tickets), the
// schema resource (sparrow.web.resources) with its caching rules, and a
// client (Client) that follows the browser rules.
package web

import (
	"encoding/json"
	"errors"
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
	// AuthInfo is optional public auth discovery metadata served at GET /sparrow/auth.
	AuthInfo *AuthDiscovery
	Logger   *slog.Logger
}

// Server serves /sparrow/auth, /sparrow/connect and /sparrow/schema/{hash}.
type Server struct {
	o   ServerOptions
	log *slog.Logger

	mu      sync.Mutex
	schemas map[string]*cachedSchema // schema hash -> bytes and who saw it
	order   []string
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
	s := &Server{o: o, log: o.Logger, schemas: map[string]*cachedSchema{}}
	if s.log == nil {
		s.log = slog.New(slog.DiscardHandler)
	}
	return s, nil
}

// Tickets returns the ticket issuer and verifier.
func (s *Server) Tickets() *Tickets { return s.o.Tickets }

// ServeHTTP routes the three resources.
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
	default:
		http.NotFound(w, r)
	}
}

// Mount registers the server's paths on a mux.
func (s *Server) Mount(mux *http.ServeMux) {
	mux.Handle(AuthPath, s)
	mux.Handle(ConnectPath, s)
	mux.Handle(SchemaPath, s)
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
// /sparrow/schema/{hash} (sparrow.web.resources)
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

// EncodeHash is the base64url (no padding) form of a hash used in JSON and
// URLs (sparrow.web.connect).
func EncodeHash(h []byte) string { return b64.EncodeToString(h) }

// DecodeHash parses EncodeHash's form.
func DecodeHash(s string) ([]byte, error) { return b64.DecodeString(s) }
