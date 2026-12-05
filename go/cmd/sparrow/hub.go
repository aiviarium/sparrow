// sparrow hub runs the Sparrow reference server: a hub (Hub Profile,
// sparrow.hub) configured at run time through sparrow.hub.admin
// (sparrow.hub_admin), listening on WebTransport (HTTP/3) and WebSocket.
//
//	sparrow hub -config hub.json [-addr-file addrs.json]
//
// The static configuration file (JSON) holds only what cannot come through
// sparrow.hub.admin: listen addresses, TLS, the data directory and the
// bootstrap administrator. See Config. The hub never starts nodes: they
// dial in, or the hub dials the ones the document lists with a URL and pin.
package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/gateway"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/keyauth"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/transport/webtransport"
	"github.com/aiviarium/sparrow/go/web"
)

// Config is the static configuration file.
type Config struct {
	// SchemaName names the schema documents the hub sends.
	SchemaName string `json:"schemaName"`
	// WebTransport is the UDP address for HTTP/3 ("" disables it), served
	// at /sparrow/wt.
	WebTransport string `json:"webtransport"`
	// WebSocket is the TCP address for WebSocket ("" disables it), served
	// at /sparrow/ws; over TLS unless WebSocketPlain is set.
	WebSocket      string `json:"websocket"`
	WebSocketPlain bool   `json:"websocketPlain"`
	// TLS certificate and key files; or SelfSigned for development (a
	// 10-day certificate for Hosts, whose hash is logged and written to
	// the address file for serverCertificateHashes pinning).
	TLS struct {
		Cert string `json:"cert"`
		Key  string `json:"key"`
	} `json:"tls"`
	SelfSigned bool     `json:"selfSigned"`
	Hosts      []string `json:"hosts"`
	// DataDir holds the persisted state (sparrow.hub_admin.configuration.persistence).
	DataDir string `json:"dataDir"`
	// Bootstrap administrators, always allowed on sparrow.hub.admin; each
	// authenticates with ["bearer", credential]. CredentialFile reads the
	// credential from a file instead.
	Bootstrap []BootstrapAdmin `json:"bootstrap"`
	// Tokens are static bearer credentials for clients (development and
	// tests; sparrow.reference_server.web_profile).
	Tokens []struct {
		Token     string   `json:"token"`
		Principal string   `json:"principal"`
		Groups    []string `json:"groups"`
	} `json:"tokens"`
	// Issuers are the identity providers the hub trusts for people. The
	// OpenID Connect sign-in is on the Web Profile endpoints, so it needs
	// web; a peer hub may name their people either way.
	Issuers []IssuerConfig `json:"issuers"`
	// Web turns on the Web Profile: facet 1 sparrow.web, POST
	// /sparrow/connect, /sparrow/schema/{hash} and /sparrow/mods/{hash}.{ext}
	// on both listeners. `true` or an object (WebConfig).
	Web WebConfig `json:"web"`
	// PublicURL is the hub's origin as people and programs reach it, such as
	// "https://hub.example.com" behind a proxy that terminates TLS: the
	// WebSocket endpoint and the Web Profile base are announced under it,
	// and key credentials may name it as their audience.
	PublicURL string `json:"publicUrl"`
	// Keys accepts key sign-in (key:<fingerprint> principals); a bootstrap
	// administrator may then be a key principal without a credential.
	Keys bool `json:"keys"`
	// ClassicalKeys is "accept" (the default) or "refuse": whether Ed25519
	// keys may still sign in, besides mldsa65-ed25519 ones.
	ClassicalKeys string `json:"classicalKeys"`
	// Enroll publishes sparrow.hub.enroll, through which programs that
	// signed in with a key ask to become nodes (turns on Keys).
	Enroll bool `json:"enroll"`
	// Anonymous accepts sessions and gateway calls without a credential, as
	// anon:public; grants to "*" include them.
	Anonymous bool `json:"anonymous"`
	// WebDir is a directory served at / when web is on: a client's web
	// build, such as Crow's, for people who open the hub in a browser.
	// Sparrow has no client of its own; "" serves nothing there.
	WebDir string `json:"webDir"`
	// Gateway is the HTTP gateway at /sparrow/call/ (on when web is on,
	// unless disabled).
	Gateway GatewayConfig `json:"gateway"`
	// ConnectTimeoutMs bounds how long a call waits for a node that is not
	// connected (sparrow.hub.offline; default 10000).
	ConnectTimeoutMs uint64 `json:"connectTimeoutMs"`
	// RedialBackoffMs and RedialBackoffMaxMs bound the wait before the hub
	// redials a dialed node (defaults 500 and 30000), DialTimeoutMs one
	// attempt (default 10000).
	RedialBackoffMs    uint64 `json:"redialBackoffMs"`
	RedialBackoffMaxMs uint64 `json:"redialBackoffMaxMs"`
	DialTimeoutMs      uint64 `json:"dialTimeoutMs"`
	// AllowedOrigins are the Origins accepted besides the hub's own (and
	// requests without one); ["*"] allows every origin.
	AllowedOrigins []string `json:"allowedOrigins"`
	// ShutdownGraceMs bounds the drain at shutdown (default 10000).
	ShutdownGraceMs uint64 `json:"shutdownGraceMs"`
	// CredentialSources are the sources of the tokens that login mounts
	// sign in with, by name.
	CredentialSources map[string]CredentialSource `json:"credentialSources"`
	// Log is the level: debug, info, warn or error.
	Log string `json:"log"`
}

// CredentialSource is a source of bearer tokens for login mounts. The
// reference server has one kind: TokenFile reads the token from a file, on
// every request, so that replacing the file rotates it.
type CredentialSource struct {
	TokenFile string `json:"tokenFile"`
}

// Token implements client.TokenSource. Nothing is cached.
func (s CredentialSource) Token(ctx context.Context, force bool) (string, error) {
	b, err := os.ReadFile(s.TokenFile)
	if err != nil {
		return "", err
	}
	tok := strings.TrimSpace(string(b))
	if tok == "" {
		return "", fmt.Errorf("%s holds no token", s.TokenFile)
	}
	return tok, nil
}

// BootstrapAdmin is a bootstrap administrator: a principal and its bearer
// credential (or the file holding it). A key principal (key:<fingerprint>)
// needs none when keys are on.
type BootstrapAdmin struct {
	Principal      string `json:"principal"`
	Credential     string `json:"credential"`
	CredentialFile string `json:"credentialFile"`
}

// GatewayConfig configures the HTTP gateway (package gateway).
type GatewayConfig struct {
	Disabled bool `json:"disabled"`
	// AnonymousRate is the number of anonymous calls per minute one source
	// may start (default 60).
	AnonymousRate int `json:"anonymousRate"`
	// TrustForwarded takes a call's source from X-Forwarded-For (set it
	// behind a proxy).
	TrustForwarded bool `json:"trustForwarded"`
}

// WebConfig configures the Web Profile (sparrow.web).
type WebConfig struct {
	Enabled bool `json:"-"`
	// Audience names this edge instance in tickets (default: the
	// WebTransport endpoint, else the WebSocket one).
	Audience string `json:"audience"`
	// TicketKeyFile holds the hex Ed25519 seed that signs tickets; without
	// it a new key is made at every start (tickets then do not survive a
	// restart, which their 60 s lifetime makes harmless).
	TicketKeyFile string `json:"ticketKeyFile"`
	// TicketLifetimeMs is how long a ticket may be presented (default
	// 45000, at most 60000).
	TicketLifetimeMs uint64 `json:"ticketLifetimeMs"`
	// SessionLifetimeMs is the login session of a static token (default
	// 8 h).
	SessionLifetimeMs uint64 `json:"sessionLifetimeMs"`
	// ModulesDir is a directory of module and asset files, found by the
	// hash of their contents; the facets' web.modules entries sign them.
	ModulesDir string `json:"modulesDir"`
	// RootKeys (hex Ed25519 public keys) of the client build: ref.web
	// certificates and revocation lists must be signed by one of them.
	RootKeys []string `json:"rootKeys"`
	// Publisher names who signs the modules, advertised with RootKeys in
	// GET /sparrow/auth.
	Publisher string `json:"publisher"`
	// MinHostAPI is the lowest client hostApi served (426 below it).
	MinHostAPI string `json:"minHostApi"`
}

// IssuerConfig is a trusted issuer (sparrow.hub.authorization): an OpenID Connect
// provider whose JWTs, or opaque tokens it introspects, the hub accepts for
// people on Web Profile endpoints, and whose people a peer hub may name.
// Changing the issuers needs a restart.
type IssuerConfig struct {
	// ID is the issuer ID, the suffix of its people's principals
	// (user:<subject>@<id>). It defaults to the lowercased host name of
	// Issuer; set it when two issuers share a host. Every hub that trusts
	// the issuer, where those hubs are peers, gives it the same ID.
	ID                        string   `json:"id"`
	Issuer                    string   `json:"issuer"`
	ClientID                  string   `json:"clientId"`
	Audience                  string   `json:"audience"`
	Scopes                    []string `json:"scopes"`
	GroupsClaim               string   `json:"groupsClaim"`
	DisableZitadelRoles       bool     `json:"disableZitadelRoles"`
	ZitadelProjectID          string   `json:"zitadelProjectId"`
	AllowedAlgs               []string `json:"allowedAlgs"`
	IntrospectionURL          string   `json:"introspectionUrl"`
	IntrospectionClientID     string   `json:"introspectionClientId"`
	IntrospectionClientSecret string   `json:"introspectionClientSecret"`
	// CAFile is a PEM file of the certificate authorities the issuer's
	// TLS certificate is checked against for discovery, JWKS and
	// introspection, instead of the system's: for an issuer with a
	// self-signed certificate.
	CAFile string `json:"caFile"`
}

// UnmarshalJSON accepts true, false or an object.
func (w *WebConfig) UnmarshalJSON(b []byte) error {
	var on bool
	if err := json.Unmarshal(b, &on); err == nil {
		*w = WebConfig{Enabled: on}
		return nil
	}
	type plain WebConfig
	var p plain
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return fmt.Errorf("web: %v", err)
	}
	*w = WebConfig(p)
	w.Enabled = true
	return nil
}

// Addrs are the endpoints the hub listens on, written to -addr-file.
type Addrs struct {
	WebTransport string `json:"webtransport,omitempty"`
	WebSocket    string `json:"websocket,omitempty"`
	// CertHash is the SHA-256 of the certificate (serverCertificateHashes)
	// and Pin the SHA-256 of its SubjectPublicKeyInfo (Dial.pin of a hub
	// that dials this one), both hex.
	CertHash string `json:"certHash"`
	Pin      string `json:"pin"`
	// Web is the base URL of the Web Profile endpoints on the TCP
	// listener (POST <web>/sparrow/connect), when web is on.
	Web string `json:"web,omitempty"`
}

func hubMain(args []string) {
	fs := flag.NewFlagSet("sparrow hub", flag.ExitOnError)
	cfgPath := fs.String("config", "", "static configuration file (JSON)")
	addrFile := fs.String("addr-file", "", "write the listening endpoints (JSON) to this file once ready")
	_ = fs.Parse(args)
	if *cfgPath == "" {
		fmt.Fprintln(os.Stderr, "usage: sparrow hub -config hub.json [-addr-file addrs.json]")
		os.Exit(2)
	}
	cfg, err := LoadConfig(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sparrow hub:", err)
		os.Exit(2)
	}
	log := newLogger(cfg.Log)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err = Run(ctx, cfg, log, func(a Addrs) {
		log.Info("ready", "webtransport", a.WebTransport, "websocket", a.WebSocket, "certHash", a.CertHash, "pin", a.Pin)
		if *addrFile != "" {
			b, _ := json.MarshalIndent(a, "", "  ")
			tmp := *addrFile + ".tmp"
			if err := os.WriteFile(tmp, b, 0o600); err == nil {
				_ = os.Rename(tmp, *addrFile)
			}
		}
	})
	if err != nil {
		log.Error("sparrow hub", "err", err)
		os.Exit(1)
	}
}

func newLogger(level string) *slog.Logger {
	var l slog.Level
	switch strings.ToLower(level) {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: l}))
}

// LoadConfig reads and checks a static configuration file.
func LoadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	if c.DataDir == "" {
		return nil, errors.New("dataDir is required")
	}
	if len(c.Bootstrap) == 0 {
		return nil, errors.New("at least one bootstrap administrator is required")
	}
	for i := range c.Bootstrap {
		b := &c.Bootstrap[i]
		if b.CredentialFile != "" {
			v, err := os.ReadFile(b.CredentialFile)
			if err != nil {
				return nil, err
			}
			b.Credential = strings.TrimSpace(string(v))
		}
		if b.Credential == "" && !((c.Keys || c.Enroll) && strings.HasPrefix(b.Principal, "key:")) {
			return nil, fmt.Errorf("bootstrap administrator %q has no credential", b.Principal)
		}
	}
	if err := c.normalizeIssuers(); err != nil {
		return nil, err
	}
	for name, cs := range c.CredentialSources {
		if cs.TokenFile == "" {
			return nil, fmt.Errorf("credentialSources.%s: tokenFile is required", name)
		}
	}
	if c.WebTransport == "" && c.WebSocket == "" {
		return nil, errors.New("listen on webtransport, websocket or both")
	}
	if !c.SelfSigned && (c.TLS.Cert == "" || c.TLS.Key == "") && (c.WebTransport != "" || !c.WebSocketPlain) {
		return nil, errors.New("tls.cert and tls.key are required (or selfSigned for development)")
	}
	return &c, nil
}

// normalizeIssuers gives each issuer its ID (the lowercased host name of its
// URL unless set) and checks that IDs and URLs are distinct.
func (c *Config) normalizeIssuers() error {
	ids, urls := map[string]bool{}, map[string]bool{}
	for i := range c.Issuers {
		is := &c.Issuers[i]
		is.Issuer = strings.TrimRight(strings.TrimSpace(is.Issuer), "/")
		if is.Issuer == "" {
			return fmt.Errorf("issuers[%d]: issuer is required", i)
		}
		if is.ID == "" {
			u, err := url.Parse(is.Issuer)
			if err != nil || u.Hostname() == "" {
				return fmt.Errorf("issuers[%d]: cannot take an ID from %q; set id", i, is.Issuer)
			}
			is.ID = strings.ToLower(u.Hostname())
		}
		if !names.IsNodeID(is.ID) {
			return fmt.Errorf("issuers[%d]: %q is not a valid issuer ID (lowercase letters, digits, - and .); set id", i, is.ID)
		}
		if ids[is.ID] {
			return fmt.Errorf("issuers[%d]: the issuer ID %q is used twice; set id", i, is.ID)
		}
		if urls[is.Issuer] {
			return fmt.Errorf("issuers[%d]: the issuer %q is listed twice", i, is.Issuer)
		}
		ids[is.ID], urls[is.Issuer] = true, true
	}
	return nil
}

// selfSignedKeyFile keeps the key of the self-signed certificate in the
// data directory: the certificate is made anew at every start, but its SPKI
// pin, which nodes dialing in may check, stays the same.
const selfSignedKeyFile = "selfsigned.key"

func selfSignedKey(store *admin.Store) (*ecdsa.PrivateKey, error) {
	b, err := store.Read(selfSignedKeyFile)
	if err == nil {
		if blk, _ := pem.Decode(b); blk != nil {
			return x509.ParseECPrivateKey(blk.Bytes)
		}
		return nil, fmt.Errorf("%s: no PEM block", selfSignedKeyFile)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, err
	}
	return key, store.Write(selfSignedKeyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}))
}

// Run serves until ctx ends, then shuts down gracefully: GoAway to every
// session and node, then the listeners close.
func Run(ctx context.Context, c *Config, log *slog.Logger, ready func(Addrs)) error {
	var cert tls.Certificate
	store, err := admin.OpenStore(c.DataDir)
	if err != nil {
		return err
	}
	if c.SelfSigned {
		hosts := c.Hosts
		if len(hosts) == 0 {
			hosts = []string{"127.0.0.1", "localhost"}
		}
		var key *ecdsa.PrivateKey
		if key, err = selfSignedKey(store); err == nil {
			cert, _, err = webtransport.SelfSignedWithKey(key, hosts...)
		}
	} else if c.TLS.Cert != "" {
		cert, err = tls.LoadX509KeyPair(c.TLS.Cert, c.TLS.Key)
	}
	if err != nil {
		return err
	}
	var addrs Addrs
	if len(cert.Certificate) > 0 {
		leaf, err := x509.ParseCertificate(cert.Certificate[0])
		if err != nil {
			return err
		}
		sum := sha256.Sum256(cert.Certificate[0])
		addrs.CertHash = hex.EncodeToString(sum[:])
		addrs.Pin = hex.EncodeToString(hub.PinFor(leaf))
	}
	// Listen first: the Web Profile needs the endpoints before serving.
	var pc net.PacketConn
	var ln net.Listener
	if c.WebTransport != "" {
		if pc, err = net.ListenPacket("udp", c.WebTransport); err != nil {
			return err
		}
		addrs.WebTransport = "https://" + hostPort(pc.LocalAddr(), c.Hosts) + "/sparrow/wt"
	}
	if c.WebSocket != "" {
		if ln, err = net.Listen("tcp", c.WebSocket); err != nil {
			if pc != nil {
				pc.Close()
			}
			return err
		}
		scheme, httpScheme := "wss://", "https://"
		if c.WebSocketPlain {
			scheme, httpScheme = "ws://", "http://"
		}
		addrs.WebSocket = scheme + hostPort(ln.Addr(), c.Hosts) + "/sparrow/ws"
		if c.Web.Enabled {
			addrs.Web = httpScheme + hostPort(ln.Addr(), c.Hosts)
		}
		if pub := strings.TrimRight(c.PublicURL, "/"); pub != "" {
			addrs.WebSocket = "ws" + strings.TrimPrefix(pub, "http") + "/sparrow/ws"
			if c.Web.Enabled {
				addrs.Web = pub
			}
		}
	}
	closeListeners := func() {
		if pc != nil {
			pc.Close()
		}
		if ln != nil {
			ln.Close()
		}
	}
	ms := func(v uint64) time.Duration { return time.Duration(v) * time.Millisecond }
	o := hub.Options{Store: store, SchemaName: c.SchemaName, Web: c.Web.Enabled, Logger: log, ConnectTimeout: ms(c.ConnectTimeoutMs),
		RedialBackoff: ms(c.RedialBackoffMs), RedialBackoffMax: ms(c.RedialBackoffMaxMs), DialTimeout: ms(c.DialTimeoutMs)}
	for _, b := range c.Bootstrap {
		o.Bootstrap = append(o.Bootstrap, hub.Credential{Principal: b.Principal, Token: b.Credential})
	}
	if err := c.normalizeIssuers(); err != nil {
		closeListeners()
		return err
	}
	for _, is := range c.Issuers {
		o.TrustedIssuers = append(o.TrustedIssuers, is.ID)
	}
	if len(c.CredentialSources) > 0 {
		o.CredentialSources = func(name string) (client.TokenSource, bool) {
			cs, ok := c.CredentialSources[name]
			return cs, ok
		}
	}
	o.Keys = c.Keys || c.Enroll
	o.ClassicalKeys = c.ClassicalKeys
	o.Anonymous = c.Anonymous
	if o.Keys {
		for _, u := range []string{c.PublicURL, addrs.WebTransport, addrs.WebSocket} {
			if u != "" {
				o.KeyAudiences = append(o.KeyAudiences, keyauth.Audience(u))
			}
		}
	}
	if c.Enroll {
		o.Enroll = &hub.EnrollOptions{OnRequest: func(p hub.EnrollRequest) {
			log.Info("a program asks to become a node", "node", p.NodeID, "fingerprint", p.Fingerprint, "description", p.Description)
		}}
	}
	for _, t := range c.Tokens {
		o.Tokens = append(o.Tokens, hub.Credential{Token: t.Token, Principal: t.Principal, Groups: t.Groups})
	}
	var tickets *web.Tickets
	if c.Web.Enabled {
		if tickets, err = newTickets(&c.Web, addrs); err != nil {
			closeListeners()
			return err
		}
		for _, k := range c.Web.RootKeys {
			b, err := hex.DecodeString(k)
			if err != nil || len(b) != 32 {
				closeListeners()
				return fmt.Errorf("web.rootKeys: %q is not a hex Ed25519 public key", k)
			}
			o.WebRoots = append(o.WebRoots, b)
		}
		o.Authenticate = hub.TicketAuth(tickets)
	}
	h, err := hub.New(o)
	if err != nil {
		closeListeners()
		return err
	}
	var webSrv *web.Server
	var gw *gateway.Gateway
	if c.Web.Enabled {
		so := web.ServerOptions{Tickets: tickets, Host: h, Logger: log, AllowedOrigins: c.AllowedOrigins, MinHostAPI: c.Web.MinHostAPI,
			Endpoints: web.Endpoints{WebTransport: addrs.WebTransport, WebSocket: addrs.WebSocket}}
		st := &web.StaticTokens{SessionLifetime: time.Duration(c.Web.SessionLifetimeMs) * time.Millisecond}
		for _, t := range c.Tokens {
			st.Tokens = append(st.Tokens, web.StaticToken{Token: t.Token, Principal: t.Principal, Groups: t.Groups})
		}
		var auths web.MultiAuthenticator
		authInfo := &web.AuthDiscovery{}
		if len(c.Issuers) > 0 {
			var oas []*web.OIDCAuthenticator
			for _, is := range c.Issuers {
				roots, rerr := issuerRoots(is.CAFile)
				if rerr != nil {
					h.Close(time.Second)
					closeListeners()
					return fmt.Errorf("issuers: %s: %w", is.ID, rerr)
				}
				oa, oerr := web.NewOIDCAuthenticator(web.OIDCOptions{
					RootCAs:                   roots,
					IssuerID:                  is.ID,
					Issuer:                    is.Issuer,
					ClientID:                  is.ClientID,
					Audience:                  is.Audience,
					Scopes:                    is.Scopes,
					GroupsClaim:               is.GroupsClaim,
					DisableZitadelRoles:       is.DisableZitadelRoles,
					ZitadelProjectID:          is.ZitadelProjectID,
					AllowedAlgs:               is.AllowedAlgs,
					IntrospectionURL:          is.IntrospectionURL,
					IntrospectionClientID:     is.IntrospectionClientID,
					IntrospectionClientSecret: is.IntrospectionClientSecret,
				})
				if oerr != nil {
					h.Close(time.Second)
					closeListeners()
					return fmt.Errorf("issuers: %s: %w", is.ID, oerr)
				}
				oas = append(oas, oa)
				authInfo.Issuers = append(authInfo.Issuers, *oa.DiscoveryInfo())
			}
			auths = append(auths, web.Issuers(oas))
			authInfo.Modes = append(authInfo.Modes, "oidc")
			authInfo.OIDC = &authInfo.Issuers[0]
		}
		if len(st.Tokens) > 0 || len(auths) == 0 {
			auths = append(auths, st)
			authInfo.Modes = append(authInfo.Modes, "bearer")
		}
		if len(c.Web.RootKeys) > 0 {
			authInfo.Modules = &web.ModulePublisher{Publisher: c.Web.Publisher, Keys: c.Web.RootKeys}
		}
		so.Auth = auths
		so.AuthInfo = authInfo
		if c.SelfSigned && len(cert.Certificate) > 0 {
			sum := sha256.Sum256(cert.Certificate[0])
			so.CertHashes = [][]byte{sum[:]}
		}
		var dir web.ModuleSource
		if c.Web.ModulesDir != "" {
			dir = &web.ModuleDir{Dir: c.Web.ModulesDir}
		}
		so.Modules = h.ModuleSource(dir)
		if webSrv, err = web.NewServer(so); err != nil {
			h.Close(time.Second)
			closeListeners()
			return err
		}
		if !c.Gateway.Disabled {
			// Bootstrap administrators may use the gateway with their
			// credential, like a session.
			boot := &web.StaticTokens{SessionLifetime: time.Hour}
			for _, b := range c.Bootstrap {
				if b.Credential != "" {
					boot.Tokens = append(boot.Tokens, web.StaticToken{Token: b.Credential, Principal: b.Principal})
				}
			}
			gw = gateway.New(gateway.Options{Hub: h, Auth: append(web.MultiAuthenticator{boot}, auths...), Tickets: tickets, Anonymous: c.Anonymous,
				AnonymousRate: c.Gateway.AnonymousRate, TrustForwarded: c.Gateway.TrustForwarded, Logger: log})
			defer gw.Close()
		}
	}
	checkOrigin := originChecker(c.AllowedOrigins)
	tlsConf := &tls.Config{Certificates: []tls.Certificate{cert}}
	errc := make(chan error, 2)
	var closers []func()
	if pc != nil {
		srv := webtransport.NewServer(webtransport.ServerOptions{TLSConfig: tlsConf, CheckOrigin: checkOrigin})
		mux := http.NewServeMux()
		mux.Handle("/sparrow/wt", h.WebTransportHandler(srv))
		if webSrv != nil {
			webSrv.Mount(mux)
		}
		srv.WT.H3.Handler = mux
		go func() { errc <- srv.Serve(pc) }()
		closers = append(closers, func() { _ = srv.Close() })
	}
	if ln != nil {
		mux := http.NewServeMux()
		mux.Handle("/sparrow/ws", h.WebSocketHandler(checkOrigin))
		if webSrv != nil {
			webSrv.Mount(mux)
			if c.WebDir != "" {
				mux.Handle("/", staticDir(c.WebDir))
			}
		}
		if gw != nil {
			mux.Handle(gateway.Path, gw)
		}
		hs := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
		if c.WebSocketPlain {
			go func() { errc <- hs.Serve(ln) }()
		} else {
			hs.TLSConfig = tlsConf.Clone()
			go func() { errc <- hs.ServeTLS(ln, "", "") }()
		}
		closers = append(closers, func() {
			sctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = hs.Shutdown(sctx)
		})
	}
	if ready != nil {
		ready(addrs)
	}
	var serveErr error
	select {
	case <-ctx.Done():
	case serveErr = <-errc:
	}
	grace := time.Duration(c.ShutdownGraceMs) * time.Millisecond
	if grace <= 0 {
		grace = 10 * time.Second
	}
	log.Info("shutting down", "grace", grace)
	h.Close(grace)
	for _, f := range closers {
		f()
	}
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) && !errors.Is(serveErr, net.ErrClosed) {
		return serveErr
	}
	return nil
}

func hostPort(a net.Addr, hosts []string) string {
	host, port, _ := net.SplitHostPort(a.String())
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		host = "127.0.0.1"
		if len(hosts) > 0 {
			host = hosts[0]
		}
	}
	return net.JoinHostPort(host, port)
}

// newTickets makes the ticket issuer: the HMAC key derived from the seed in
// TicketKeyFile or a new one, this edge instance as the audience.
func newTickets(w *WebConfig, a Addrs) (*web.Tickets, error) {
	seed := make([]byte, 32)
	if w.TicketKeyFile != "" {
		b, err := os.ReadFile(w.TicketKeyFile)
		if err != nil {
			return nil, err
		}
		seed, err = hex.DecodeString(strings.TrimSpace(string(b)))
		if err != nil || len(seed) != 32 {
			return nil, errors.New("web.ticketKeyFile must hold a 32-byte seed in hex")
		}
	} else if _, err := rand.Read(seed); err != nil {
		return nil, err
	}
	aud := w.Audience
	if aud == "" {
		aud = a.WebTransport
		if aud == "" {
			aud = a.WebSocket
		}
	}
	if w.TicketLifetimeMs > 60000 {
		return nil, errors.New("web.ticketLifetimeMs is at most 60000 (sparrow.web.tickets)")
	}
	return &web.Tickets{Secret: web.TicketSecret(seed), Audience: aud, Lifetime: time.Duration(w.TicketLifetimeMs) * time.Millisecond}, nil
}

// originChecker allows requests without Origin, the hub's own origin, and
// the configured ones (sparrow.streams.websocket: servers MUST check Origin).
func originChecker(allowed []string) func(*http.Request) bool {
	return func(r *http.Request) bool {
		o := r.Header.Get("Origin")
		if o == "" {
			return true
		}
		for _, a := range allowed {
			if a == "*" || a == o {
				return true
			}
		}
		u, err := url.Parse(o)
		return err == nil && u.Host == r.Host
	}
}

// staticDir serves a client's web build (Config.WebDir): index.html is
// never cached, the rest is revalidated.
func staticDir(dir string) http.Handler {
	files := http.FileServerFS(os.DirFS(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if p := path.Clean("/" + r.URL.Path); p == "/" || p == "/index.html" {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=300")
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	})
}

// issuerRoots reads an issuer's caFile: nil, for the system's roots, when
// it names none.
func issuerRoots(path string) (*x509.CertPool, error) {
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("caFile: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(b) {
		return nil, fmt.Errorf("caFile: %s holds no PEM certificate", path)
	}
	return pool, nil
}
