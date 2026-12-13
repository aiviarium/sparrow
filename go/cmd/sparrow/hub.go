// sparrow hub runs the Sparrow reference server: a hub (Hub Profile,
// sparrow.hub) configured at run time through sparrow.hub.admin
// (sparrow.hub_admin), listening on WebTransport (HTTP/3) and WebSocket.
//
//	sparrow hub -config hub.json [-addr-file addrs.json]
//	sparrow hub [-dir DIR] [-port N]    the local hub, with no configuration (local.go)
//
// The static configuration file (JSON) holds only what cannot come through
// sparrow.hub.admin: listen addresses, TLS, the data directory and the
// bootstrap administrator. See Config. The hub never starts nodes: they
// dial in, or the hub dials the ones the document lists with a URL and pin.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/bridge/bridgeclient"
	"github.com/aiviarium/sparrow/go/bridge/grpchost"
	"github.com/aiviarium/sparrow/go/bridge/host"
	"github.com/aiviarium/sparrow/go/bridge/httphost"
	"github.com/aiviarium/sparrow/go/bridge/jsonrpchost"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/keyauth"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/transport/webtransport"
	"github.com/aiviarium/sparrow/go/web"
)

// Config is the static configuration file.
type Config struct {
	// hostAll is set for the local hub, whose first document hosts every
	// protocol (sparrow.reference_server.local_hub).
	hostAll bool
	// SchemaName names the schema documents the hub sends.
	SchemaName string `json:"schemaName"`
	// WebTransport is the UDP address for HTTP/3 ("" disables it), served
	// at /sparrow/wt.
	WebTransport string `json:"webtransport"`
	// WebSocket is the TCP address for WebSocket ("" disables it), served
	// at /sparrow/ws; over TLS unless WebSocketPlain is set.
	WebSocket      string `json:"websocket"`
	WebSocketPlain bool   `json:"websocketPlain"`
	// Listen are addresses that each serve WebSocket, the Web Profile and
	// the hosted protocols on TCP and WebTransport on UDP, at the same port and over
	// TLS: the form for a hub on several networks, instead of webtransport
	// and websocket.
	Listen []ListenConfig `json:"listen"`
	// SignInFrom are source addresses whose sessions and hosted calls
	// always bring a credential although anonymous is on: relays that
	// forward clients from a public address to a private listener.
	SignInFrom []string `json:"signInFrom"`
	// TLS certificate and key files; or SelfSigned (a 10-day certificate
	// for Hosts, whose hash is logged and written to the address file for
	// serverCertificateHashes pinning). The files are read again when they
	// change.
	TLS        TLSConfig `json:"tls"`
	SelfSigned bool      `json:"selfSigned"`
	Hosts      []string  `json:"hosts"`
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
	// Web turns on the Web Profile: POST /sparrow/connect,
	// /sparrow/schema/{hash} and /sparrow/assets/{hash} on both listeners.
	// `true` or an object (WebConfig).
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
	// Anonymous accepts sessions and hosted calls without a credential, as
	// anon:public; grants to "*" include them.
	Anonymous bool `json:"anonymous"`
	// AssetsDir is a directory of asset files, found by the hash of their
	// contents, which the facets' manifests name: the hub serves them with
	// web on and reads the view assets of facets from them
	// (sparrow.assets.endpoint.any_source).
	AssetsDir string `json:"assetsDir"`
	// WebDir is a directory served at / when web is on: a client's web
	// build, for people who open the hub in a browser. "" serves the
	// built-in shell, which signs in, lists the facets and draws their views.
	WebDir string `json:"webDir"`
	// WebIsolated opts a custom web build into cross-origin isolation.
	WebIsolated bool `json:"webIsolated"`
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
	// BridgeCommands are the programs, with their arguments and nothing
	// secret in them, that JSON-RPC client bridges start and speak to over
	// their standard input and output, by name
	// (sparrow.bridges.configuration.bridge_commands).
	BridgeCommands map[string][]string `json:"bridgeCommands"`
	// Log is the level: debug, info, warn or error.
	Log string `json:"log"`
}

// ListenConfig is one of Config.Listen.
type ListenConfig struct {
	// Addr is host:port, on TCP and UDP.
	Addr string `json:"addr"`
	// Host names the hub in this listener's URLs (default: its address,
	// or the first of hosts for an unspecified one).
	Host string `json:"host"`
	// SignIn makes every session and hosted call here bring a credential
	// although anonymous is on.
	SignIn bool `json:"signIn"`
	// ProxyProtocol takes a PROXY protocol version 2 header at the start
	// of each TCP connection as the connection's source, for a local
	// relay such as a relay's link end (sparrow.reference_server). Off by
	// default, and allowed only on a loopback address: only a program on the
	// hub's machine may name the source of a connection. UDP (WebTransport)
	// takes none.
	ProxyProtocol bool `json:"proxyProtocol"`
}

// TLSConfig is the hub's certificates. With selfSigned, key (if set) is
// the self-signed certificate's key, made when missing, and cert is served
// instead while it is a current certificate for that key: one an
// operator's certificate authority signed for the hub.
type TLSConfig struct {
	Cert string `json:"cert"`
	Key  string `json:"key"`
	// Names are further certificates, each served to clients that ask for
	// its name (SNI), such as a public name's from an ACME client.
	Names []NamedCert `json:"names"`
}

// NamedCert is a certificate for one name; Key defaults to tls.key.
type NamedCert struct {
	Name string `json:"name"`
	Cert string `json:"cert"`
	Key  string `json:"key"`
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
	// IntrospectionClientSecretFile reads the secret from a file instead.
	IntrospectionClientSecretFile string `json:"introspectionClientSecretFile"`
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
	// Listeners are the endpoints of each of listen's addresses, in order;
	// the fields above are then the advertised ones: publicUrl's, else the
	// first listener's that is not on loopback, else the first.
	Listeners []ListenerAddrs `json:"listeners,omitempty"`
}

// ListenerAddrs are one listener's endpoints.
type ListenerAddrs struct {
	WebTransport string `json:"webtransport"`
	WebSocket    string `json:"websocket"`
	Web          string `json:"web,omitempty"`
}

func hubMain(args []string) {
	fs := flag.NewFlagSet("sparrow hub", flag.ExitOnError)
	cfgPath := fs.String("config", "", "static configuration file (JSON)")
	addrFile := fs.String("addr-file", "", "write the listening endpoints (JSON) to this file once ready")
	dir := fs.String("dir", localDir(), "without -config, the local hub's state directory")
	port := fs.Int("port", 7443, "without -config, the port, when hub.json is first made")
	_ = fs.Parse(args)
	running := "" // the local hub's descriptor
	if *cfgPath == "" {
		var err error
		if *cfgPath, err = initLocal(*dir, *port); err != nil {
			fmt.Fprintln(os.Stderr, "sparrow hub:", err)
			os.Exit(2)
		}
		running = filepath.Join(*dir, "running.json")
	}
	cfg, err := LoadConfig(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sparrow hub:", err)
		os.Exit(2)
	}
	cfg.hostAll = running != ""
	log := newLogger(cfg.Log)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err = Run(ctx, cfg, log, func(a Addrs) {
		log.Info("ready", "webtransport", a.WebTransport, "websocket", a.WebSocket, "certHash", a.CertHash, "pin", a.Pin)
		if *addrFile != "" {
			_ = writeJSONFile(*addrFile, a)
		}
		if running != "" {
			key, _ := filepath.Abs(filepath.Join(*dir, "admin.key"))
			file, token := localToken(cfg)
			if err := writeJSONFile(running, localHub{Addrs: a, Key: key, Credential: file}); err != nil {
				log.Warn("local hub descriptor", "err", err)
			}
			if a.Web != "" && token != "" {
				// The one place the token is shown: the page's address, for a browser.
				fmt.Printf("sparrow hub: open %s/#token=%s\n", a.Web, token)
			}
		}
	})
	if running != "" {
		_ = os.Remove(running)
	}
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
	for name, argv := range c.BridgeCommands {
		if len(argv) == 0 || argv[0] == "" {
			return nil, fmt.Errorf("bridgeCommands.%s: a program is required", name)
		}
	}
	if len(c.Listen) > 0 && (c.WebTransport != "" || c.WebSocket != "") {
		return nil, errors.New("listen replaces webtransport and websocket: use one form")
	}
	for i, l := range c.Listen {
		if _, _, err := net.SplitHostPort(l.Addr); err != nil {
			return nil, fmt.Errorf("listen[%d].addr: %v", i, err)
		}
		if l.ProxyProtocol {
			// A literal loopback IP: localhost could resolve elsewhere, so it
			// does not count (sparrow.reference_server.proxy_protocol_loopback).
			h, _, _ := net.SplitHostPort(l.Addr)
			if ip, err := netip.ParseAddr(h); err != nil || !isLoopback(ip.String()) {
				return nil, fmt.Errorf("listen[%d].proxyProtocol needs a loopback address", i)
			}
		}
	}
	for i, a := range c.SignInFrom {
		if _, err := netip.ParseAddr(a); err != nil {
			return nil, fmt.Errorf("signInFrom[%d]: %v", i, err)
		}
	}
	for i, n := range c.TLS.Names {
		if n.Name == "" || n.Cert == "" || (n.Key == "" && c.TLS.Key == "") {
			return nil, fmt.Errorf("tls.names[%d]: name, cert and a key (its own or tls.key) are required", i)
		}
	}
	for i := range c.Issuers {
		is := &c.Issuers[i]
		if is.IntrospectionClientSecretFile != "" {
			v, err := os.ReadFile(is.IntrospectionClientSecretFile)
			if err != nil {
				return nil, fmt.Errorf("issuers[%d]: %v", i, err)
			}
			is.IntrospectionClientSecret = strings.TrimSpace(string(v))
		}
	}
	if c.WebTransport == "" && c.WebSocket == "" && len(c.Listen) == 0 {
		return nil, errors.New("listen on webtransport, websocket or both")
	}
	if !c.SelfSigned && (c.TLS.Cert == "" || c.TLS.Key == "") && (c.WebTransport != "" || !c.WebSocketPlain || len(c.Listen) > 0) {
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

// Run serves until ctx ends, then shuts down gracefully: GoAway to every
// session and node, then the listeners close.
func Run(ctx context.Context, c *Config, log *slog.Logger, ready func(Addrs)) error {
	store, err := admin.OpenStore(c.DataDir)
	if err != nil {
		return err
	}
	certs, err := newCertificates(c, store, log)
	if err != nil {
		return err
	}
	addrs := Addrs{CertHash: certs.hash, Pin: certs.pin}
	// Listen first: the Web Profile needs the endpoints before serving.
	ls, err := listen(c, &addrs)
	if err != nil {
		return err
	}
	closeListeners := func() {
		for _, l := range ls {
			l.close()
		}
	}
	ms := func(v uint64) time.Duration { return time.Duration(v) * time.Millisecond }
	o := hub.Options{Store: store, SchemaName: c.SchemaName, Logger: log, Web: c.Web.Enabled, ConnectTimeout: ms(c.ConnectTimeoutMs),
		RedialBackoff: ms(c.RedialBackoffMs), RedialBackoffMax: ms(c.RedialBackoffMaxMs), DialTimeout: ms(c.DialTimeoutMs)}
	if c.AssetsDir != "" {
		o.Assets = &assets.Dir{Path: c.AssetsDir}
	}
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
	o.Bridges = &bridgeclient.Bridges{Commands: c.BridgeCommands, Logger: log, Grace: time.Duration(c.ShutdownGraceMs) * time.Millisecond}
	o.Keys = c.Keys || c.Enroll
	o.ClassicalKeys = c.ClassicalKeys
	o.Anonymous = c.Anonymous
	if o.Keys {
		us := []string{c.PublicURL, addrs.WebTransport, addrs.WebSocket}
		for _, l := range addrs.Listeners {
			us = append(us, l.WebTransport, l.WebSocket)
		}
		for _, u := range us {
			if a := keyauth.Audience(u); u != "" && !slices.Contains(o.KeyAudiences, a) {
				o.KeyAudiences = append(o.KeyAudiences, a)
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
		o.Authenticate = hub.TicketAuth(tickets)
	}
	h, err := hub.New(o)
	if err != nil {
		closeListeners()
		return err
	}
	if c.hostAll {
		if err := hostLocal(h.Admin()); err != nil {
			h.Close(time.Second)
			closeListeners()
			return err
		}
	}
	checkOrigin := originChecker(c.AllowedOrigins)
	var webSrv *web.Server
	var bridges []interface{ Mount(*http.ServeMux) }
	if c.Web.Enabled {
		so := web.ServerOptions{Tickets: tickets, Host: h, Logger: log, AllowedOrigins: c.AllowedOrigins, Assets: h.Assets(),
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
		// A bootstrap administrator signs in with the credential at /connect and at the
		// hosted protocols, as in a session; the discovery document names it no mode.
		boot := &web.StaticTokens{SessionLifetime: st.SessionLifetime}
		for _, b := range c.Bootstrap {
			if b.Credential != "" {
				boot.Tokens = append(boot.Tokens, web.StaticToken{Token: b.Credential, Principal: b.Principal})
			}
		}
		so.Auth = append(web.MultiAuthenticator{boot}, auths...)
		so.AuthInfo = authInfo
		// Browsers pin by hash only a certificate of at most two weeks,
		// the self-signed one; anything else they verify.
		if certs.selfServed && c.PublicURL == "" {
			sum := sha256.Sum256(certs.self.Certificate[0])
			so.CertHashes = [][]byte{sum[:]}
		}
		if webSrv, err = web.NewServer(so); err != nil {
			h.Close(time.Second)
			closeListeners()
			return err
		}
		hosted := host.New(host.Options{Hub: h, Auth: so.Auth, Tickets: tickets,
			Anonymous: c.Anonymous, Logger: log})
		defer hosted.Close()
		bridges = append(bridges, httphost.New(hosted), jsonrpchost.New(hosted, checkOrigin), grpchost.New(hosted))
	}
	tlsConf := certs.config()
	errc := make(chan error, 2*len(ls))
	var closers []func()
	for _, l := range ls {
		wrap := signInWrapper(l.signIn, c.SignInFrom)
		if l.pc != nil {
			srv := webtransport.NewServer(webtransport.ServerOptions{TLSConfig: tlsConf, CheckOrigin: checkOrigin})
			mux := http.NewServeMux()
			mux.Handle("/sparrow/wt", h.WebTransportHandler(srv))
			if webSrv != nil {
				webSrv.Mount(mux)
			}
			srv.WT.H3.Handler = wrap(mux)
			go func(pc net.PacketConn) { errc <- srv.Serve(pc) }(l.pc)
			closers = append(closers, func() { _ = srv.Close() })
		}
		if l.ln != nil {
			mux := http.NewServeMux()
			mux.Handle("/sparrow/ws", h.WebSocketHandler(checkOrigin))
			if webSrv != nil {
				webSrv.Mount(mux)
				if c.WebDir != "" {
					mux.Handle("/", webBuild(os.DirFS(c.WebDir), c.WebIsolated))
				} else {
					mux.Handle("/", static(shellFiles))
				}
			}
			for _, b := range bridges {
				b.Mount(mux)
			}
			handler := wrap(mux)
			hs := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
			if l.proxy {
				hs.ConnContext = peerContext
				hs.Handler = proxiedSource(handler)
			}
			if c.WebSocketPlain {
				go func(ln net.Listener) { errc <- hs.Serve(ln) }(l.ln)
			} else {
				hs.TLSConfig = tlsConf.Clone()
				go func(ln net.Listener) { errc <- hs.ServeTLS(ln, "", "") }(l.ln)
			}
			closers = append(closers, func() {
				sctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				_ = hs.Shutdown(sctx)
			})
		}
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

func webBuild(fsys fs.FS, isolated bool) http.Handler {
	files := static(fsys)
	if !isolated {
		return files
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
		files.ServeHTTP(w, r)
	})
}

// static serves a client's web build (Config.WebDir) or the built-in shell:
// index.html is never cached, the rest is revalidated.
func static(fsys fs.FS) http.Handler {
	files := http.FileServerFS(fsys)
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
