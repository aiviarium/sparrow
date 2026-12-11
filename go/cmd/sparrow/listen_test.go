package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/node"
	"github.com/pires/go-proxyproto"
)

// runHub runs Run in this process until the test ends and returns its
// endpoints. A logger may be given to read what the hub logs.
func runHub(t *testing.T, cfg *Config, logger ...*slog.Logger) Addrs {
	t.Helper()
	log := newLogger("error")
	if len(logger) > 0 {
		log = logger[0]
	}
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan Addrs, 1)
	done := make(chan error, 1)
	go func() { done <- Run(ctx, cfg, log, func(a Addrs) { ready <- a }) }()
	select {
	case a := <-ready:
		t.Cleanup(func() {
			cancel()
			<-done
		})
		return a
	case err := <-done:
		cancel()
		t.Fatal(err)
	}
	return Addrs{}
}

// dialAnonymous opens a session without a credential, pinned to the hub's
// self-signed certificate.
func dialAnonymous(url, certHash string) error {
	h, _ := hex.DecodeString(certHash)
	n := node.New(node.Options{})
	defer n.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	do := node.DialOptions{CertHashes: [][]byte{h}}
	if strings.HasPrefix(url, "wss://") {
		do.HTTPClient = pinnedClient(h)
	}
	return n.Dial(ctx, url, do)
}

func mustStore(t *testing.T, dir string) *admin.Store {
	t.Helper()
	st, err := admin.OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// Each listen address serves both transports on one port; a sign-in
// listener refuses the anonymous sessions the others take.
func TestListenersAndSignIn(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cfg := &Config{
		Listen: []ListenConfig{
			{Addr: "127.0.0.1:0"},
			{Addr: "127.0.0.1:0", Host: "hub.example.test", SignIn: true},
		},
		SelfSigned: true, Anonymous: true, DataDir: dir,
		Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}},
	}
	a := runHub(t, cfg)
	if len(a.Listeners) != 2 {
		t.Fatalf("listeners: %+v", a.Listeners)
	}
	open, signIn := a.Listeners[0], a.Listeners[1]
	if port(open.WebSocket) != port(open.WebTransport) || !strings.Contains(signIn.WebSocket, "hub.example.test:") {
		t.Fatalf("listener endpoints: %+v", a.Listeners)
	}
	if a.WebSocket != open.WebSocket {
		t.Fatalf("advertised %s, want the first listener's", a.WebSocket)
	}
	for _, u := range []string{open.WebSocket, open.WebTransport} {
		if err := dialAnonymous(u, a.CertHash); err != nil {
			t.Fatalf("anonymous on %s: %v", u, err)
		}
	}
	local := strings.Replace(signIn.WebSocket, "hub.example.test", "127.0.0.1", 1)
	if err := dialAnonymous(local, a.CertHash); err == nil {
		t.Fatal("an anonymous session on the sign-in listener")
	}
	p := &hubProc{t: t, addrs: a}
	if c := p.client(t, local, "adm", nil); c.Session().PeerFacet("sparrow.hub.admin") == nil {
		t.Fatal("the administrator has no admin facet on the sign-in listener")
	}
}

// A session from a signInFrom address signs in on any listener.
func TestSignInFrom(t *testing.T) {
	t.Parallel()
	cfg := &Config{
		Listen:     []ListenConfig{{Addr: "127.0.0.1:0"}},
		SignInFrom: []string{"127.0.0.1"},
		SelfSigned: true, Anonymous: true, DataDir: t.TempDir(),
		Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}},
	}
	a := runHub(t, cfg)
	if err := dialAnonymous(a.WebSocket, a.CertHash); err == nil {
		t.Fatal("an anonymous session from a signInFrom address")
	}
}

// With selfSigned and tls.key, a current certificate for that key in
// tls.cert is served instead of the self-signed one, and a name's own
// certificate to clients that ask for the name; both are read again when
// their files change.
func TestCertificates(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	keyFile, certFile, edgeFile := filepath.Join(dir, "hub.key"), filepath.Join(dir, "hub.pem"), filepath.Join(dir, "edge.pem")
	cfg := &Config{
		Listen:     []ListenConfig{{Addr: "127.0.0.1:0"}},
		SelfSigned: true, DataDir: filepath.Join(dir, "data"),
		TLS:       TLSConfig{Key: keyFile, Cert: certFile, Names: []NamedCert{{Name: "hub.example.test", Cert: edgeFile}}},
		Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}},
	}
	certs, err := newCertificates(cfg, mustStore(t, cfg.DataDir), newLogger("error"))
	if err != nil {
		t.Fatal(err)
	}
	if !certs.selfServed {
		t.Fatal("no tls.cert yet, but the self-signed certificate is not served")
	}
	key, err := parseECKey(mustRead(t, keyFile))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	writeCert(t, certFile, key, "ca.example.test", now.Add(24*time.Hour))
	writeCert(t, edgeFile, key, "hub.example.test", now.Add(24*time.Hour))
	later := now.Add(certRecheck)
	if got := commonName(t, certs.pick("", later)); got != "ca.example.test" {
		t.Fatalf("served %q, want tls.cert's", got)
	}
	if got := commonName(t, certs.pick("HUB.example.test", later)); got != "hub.example.test" {
		t.Fatalf("served %q to the name, want its own", got)
	}
	// An ended certificate gives way to the self-signed one again.
	if c := certs.pick("", now.Add(48*time.Hour)); c != certs.self {
		t.Fatal("an ended tls.cert is still served")
	}
	// The public key pin is the key's, whichever certificate is served.
	leaf, _ := x509.ParseCertificate(certs.pick("", later).Certificate[0])
	if hex.EncodeToString(hub.PinFor(leaf)) != certs.pin {
		t.Fatal("tls.cert's pin differs from the self-signed one's")
	}
}

func port(u string) string {
	u = strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "wss://")
	_, p, _ := net.SplitHostPort(strings.SplitN(u, "/", 2)[0])
	return p
}

func writeCert(t *testing.T, file string, key *ecdsa.PrivateKey, cn string, until time.Time) {
	t.Helper()
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: cn}, DNSNames: []string{cn},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: until}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	// A new modification time even on a coarse clock.
	_ = os.Chtimes(file, time.Now(), time.Now().Add(time.Duration(len(cn))*time.Second))
}

func commonName(t *testing.T, c *tls.Certificate) string {
	t.Helper()
	leaf, err := x509.ParseCertificate(c.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	return leaf.Subject.CommonName
}

func mustRead(t *testing.T, f string) []byte {
	t.Helper()
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// clientTLS is the TLS client configuration pinnedClient dials with.
func clientTLS(hash []byte) *tls.Config {
	return pinnedClient(hash).Transport.(*http.Transport).TLSClientConfig
}

// headerTransport dials with the PROXY header header makes for the
// destination, then TLS pinned to the hub's certificate.
func headerTransport(header func(dst net.Addr) *proxyproto.Header, hash []byte) *http.Transport {
	return &http.Transport{
		TLSClientConfig: clientTLS(hash),
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			var d net.Dialer
			conn, err := d.DialContext(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			dst, err := net.ResolveTCPAddr("tcp", addr)
			if err != nil {
				conn.Close()
				return nil, err
			}
			if _, err := header(dst).WriteTo(conn); err != nil {
				conn.Close()
				return nil, err
			}
			return conn, nil
		},
	}
}

// proxyTransport dials with a PROXY protocol v2 header naming src.
func proxyTransport(src netip.AddrPort, hash []byte) *http.Transport {
	return headerTransport(func(dst net.Addr) *proxyproto.Header {
		return proxyproto.HeaderProxyFromAddrs(2, net.TCPAddrFromAddrPort(src), dst)
	}, hash)
}

// openManager opens the administration state of a data directory, for a hub
// that serves the Web Profile.
func openManager(t *testing.T, dir string) *admin.Manager {
	t.Helper()
	st, err := admin.OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	m, err := admin.NewManager(admin.Options{Store: st, Env: func() admin.ValidateEnv { return admin.ValidateEnv{Web: true} }})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// seedHosting commits the first document of a data directory, which hosts
// http with the anonymous rate and X-Forwarded-For setting given.
func seedHosting(t *testing.T, dir string, rate uint64, forwarded bool) {
	t.Helper()
	m := openManager(t, dir)
	defer m.Stop()
	doc := admin.EmptyConfig()
	doc.Host = &admin.Hosting{Protocols: []admin.Protocol{admin.HTTP}, AnonymousRate: &rate, TrustForwarded: &forwarded}
	if _, err := m.Commit(&admin.CommitRequest{Config: doc}); err != nil {
		t.Fatal(err)
	}
}

// hostedCall posts one anonymous call and returns its status; the
// body is closed at once, also for a stream that would not end.
func hostedCall(t *testing.T, c *http.Client, url string) int {
	t.Helper()
	resp, err := c.Post(url, "application/json", strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

// A proxyProtocol listener takes a relayed client's address from the PROXY
// header: the anonymous rate limit and the session log both name it, and a
// connection without a header is served as its socket peer
// (sparrow.reference_server.listen_proxy_protocol, session_source).
func TestProxyProtocolRelayed(t *testing.T) {
	t.Parallel()
	var buf syncBuffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	dir := t.TempDir()
	seedHosting(t, dir, 2, false)
	cfg := &Config{
		Listen:     []ListenConfig{{Addr: "127.0.0.1:0", ProxyProtocol: true}},
		Web:        WebConfig{Enabled: true},
		SelfSigned: true, Anonymous: true, DataDir: dir,
		Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}},
	}
	a := runHub(t, cfg, log)
	hash, _ := hex.DecodeString(a.CertHash)
	const call = "/sparrow/call/sparrow.nodes/watch"
	seven := &http.Client{Transport: proxyTransport(netip.MustParseAddrPort("203.0.113.7:4711"), hash)}
	for i := 0; i < 2; i++ {
		if s := hostedCall(t, seven, a.Web+call); s != http.StatusOK {
			t.Fatalf("anonymous call %d from 203.0.113.7: %d", i+1, s)
		}
	}
	if s := hostedCall(t, seven, a.Web+call); s != http.StatusTooManyRequests {
		t.Fatalf("the third anonymous call from 203.0.113.7: %d, want 429", s)
	}
	eight := &http.Client{Transport: proxyTransport(netip.MustParseAddrPort("203.0.113.8:4712"), hash)}
	if s := hostedCall(t, eight, a.Web+call); s != http.StatusOK {
		t.Fatalf("an anonymous call from 203.0.113.8: %d, want 200: the limit must key on the relayed address", s)
	}

	// A session through the same dialer logs the relayed source.
	n := node.New(node.Options{})
	defer n.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := n.Dial(ctx, a.WebSocket, node.DialOptions{HTTPClient: seven}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(buf.String(), "remote=203.0.113.7:4711") {
		if time.Now().After(deadline) {
			t.Fatalf("the session log names no relayed source:\n%s", buf.String())
		}
		time.Sleep(10 * time.Millisecond)
	}

	// A connection without a header is still served, as its socket peer.
	if err := dialAnonymous(a.WebSocket, a.CertHash); err != nil {
		t.Fatalf("a connection without a PROXY header: %v", err)
	}
}

// A listener without proxyProtocol refuses a PROXY header: the TLS
// handshake fails, and the header's address is never taken
// (sparrow.reference_server.proxy_header_refused).
func TestProxyHeaderRefusedOnUntrustedListener(t *testing.T) {
	t.Parallel()
	var buf syncBuffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	cfg := &Config{Listen: []ListenConfig{{Addr: "127.0.0.1:0"}}, SelfSigned: true, Anonymous: true, DataDir: t.TempDir(),
		Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}}}
	a := runHub(t, cfg, log)
	hash, _ := hex.DecodeString(a.CertHash)
	conn, err := net.Dial("tcp", "127.0.0.1:"+port(a.WebSocket))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	h := proxyproto.HeaderProxyFromAddrs(2, &net.TCPAddr{IP: net.IPv4(203, 0, 113, 7), Port: 4711}, conn.RemoteAddr())
	if _, err := h.WriteTo(conn); err != nil {
		t.Fatal(err)
	}
	tc := tls.Client(conn, clientTLS(hash))
	if err := tc.Handshake(); err == nil {
		t.Fatal("the handshake took a PROXY header on an untrusted listener")
	}
	if err := dialAnonymous(a.WebSocket, a.CertHash); err != nil {
		t.Fatalf("a normal client after the refused header: %v", err)
	}
	if s := buf.String(); strings.Contains(s, "203.0.113.7") {
		t.Fatalf("the header's address reached the log:\n%s", s)
	}
}

// proxyProtocol is allowed only on a literal loopback address
// (sparrow.reference_server.proxy_protocol_loopback).
func TestProxyProtocolNeedsLoopback(t *testing.T) {
	t.Parallel()
	check := func(addr string) error {
		dir := t.TempDir()
		cfg := map[string]any{
			"listen":     []map[string]any{{"addr": addr, "proxyProtocol": true}},
			"selfSigned": true, "dataDir": filepath.Join(dir, "data"),
			"bootstrap": []map[string]string{{"principal": "user:admin", "credential": "adm"}},
		}
		b, err := json.Marshal(cfg)
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, "hub.json")
		if err := os.WriteFile(file, b, 0o600); err != nil {
			t.Fatal(err)
		}
		_, err = LoadConfig(file)
		return err
	}
	for _, addr := range []string{"0.0.0.0:0", "192.0.2.1:7443", "localhost:0"} {
		if err := check(addr); err == nil || !strings.Contains(err.Error(), "proxyProtocol needs a loopback address") {
			t.Fatalf("%s: %v", addr, err)
		}
	}
	if err := check("127.0.0.2:0"); err != nil {
		t.Fatalf("127.0.0.2: %v", err)
	}
}

// signInFrom matches the socket peer, not the source a PROXY header names
// (sparrow.reference_server.sign_in_from_peer).
func TestSignInFromUsesPeer(t *testing.T) {
	t.Parallel()
	cfg := &Config{
		Listen:     []ListenConfig{{Addr: "127.0.0.1:0", ProxyProtocol: true}},
		SignInFrom: []string{"127.0.0.1"},
		SelfSigned: true, Anonymous: true, DataDir: t.TempDir(),
		Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}},
	}
	a := runHub(t, cfg)
	hash, _ := hex.DecodeString(a.CertHash)
	c := &http.Client{Transport: proxyTransport(netip.MustParseAddrPort("203.0.113.7:4711"), hash)}
	n := node.New(node.Options{})
	defer n.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := n.Dial(ctx, a.WebSocket, node.DialOptions{HTTPClient: c}); err == nil {
		t.Fatal("an anonymous session signed in although its peer is a signInFrom address")
	}
}

// A proxyProtocol listener takes version 2 only: a version 1 header ends
// the connection (sparrow.reference_server.listen_proxy_protocol).
func TestProxyHeaderVersion2Only(t *testing.T) {
	t.Parallel()
	cfg := &Config{Listen: []ListenConfig{{Addr: "127.0.0.1:0", ProxyProtocol: true}}, SelfSigned: true, Anonymous: true,
		DataDir: t.TempDir(), Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}}}
	a := runHub(t, cfg)
	hash, _ := hex.DecodeString(a.CertHash)
	conn, err := net.Dial("tcp", "127.0.0.1:"+port(a.WebSocket))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	h := proxyproto.HeaderProxyFromAddrs(1, &net.TCPAddr{IP: net.IPv4(203, 0, 113, 7), Port: 4711}, conn.RemoteAddr())
	if _, err := h.WriteTo(conn); err != nil {
		t.Fatal(err)
	}
	tc := tls.Client(conn, clientTLS(hash))
	if err := tc.Handshake(); err == nil {
		t.Fatal("the handshake took a PROXY protocol version 1 header")
	}
	// The listener still serves version 2 and headerless connections.
	if err := dialAnonymous(a.WebSocket, a.CertHash); err != nil {
		t.Fatalf("a headerless connection after the refused header: %v", err)
	}
}

// A version 2 LOCAL command with AF_UNSPEC names no source, so the
// session keeps its socket peer
// (sparrow.reference_server.listen_proxy_protocol).
func TestProxyHeaderWithoutSourceKeepsPeer(t *testing.T) {
	t.Parallel()
	var buf syncBuffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	cfg := &Config{Listen: []ListenConfig{{Addr: "127.0.0.1:0", ProxyProtocol: true}}, SelfSigned: true, Anonymous: true,
		DataDir: t.TempDir(), Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}}}
	a := runHub(t, cfg, log)
	hash, _ := hex.DecodeString(a.CertHash)
	h := &proxyproto.Header{Version: 2, Command: proxyproto.LOCAL, TransportProtocol: proxyproto.UNSPEC}
	c := &http.Client{Transport: headerTransport(func(net.Addr) *proxyproto.Header { return h }, hash)}
	n := node.New(node.Options{})
	defer n.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := n.Dial(ctx, a.WebSocket, node.DialOptions{HTTPClient: c}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(buf.String(), "remote=127.0.0.1:") {
		if time.Now().After(deadline) {
			t.Fatalf("the session log names no socket peer:\n%s", buf.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// X-Forwarded-For is the source of a hosted call only when no PROXY header named
// one (sparrow.reference_server.listen_proxy_protocol).
func TestProxyHeaderBeatsForwardedFor(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	seedHosting(t, dir, 2, true)
	cfg := &Config{
		Listen:     []ListenConfig{{Addr: "127.0.0.1:0", ProxyProtocol: true}},
		Web:        WebConfig{Enabled: true},
		SelfSigned: true, Anonymous: true, DataDir: dir,
		Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}},
	}
	a := runHub(t, cfg)
	hash, _ := hex.DecodeString(a.CertHash)
	call := func(c *http.Client, forwarded string) int {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, a.Web+"/sparrow/call/sparrow.nodes/watch", strings.NewReader(""))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", forwarded)
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	// The header names the source, so a new X-Forwarded-For each time does
	// not open a new rate limit.
	proxied := &http.Client{Transport: proxyTransport(netip.MustParseAddrPort("203.0.113.7:4711"), hash)}
	for i, forwarded := range []string{"198.51.100.1", "198.51.100.2"} {
		if s := call(proxied, forwarded); s != http.StatusOK {
			t.Fatalf("anonymous call %d through the PROXY header: %d", i+1, s)
		}
	}
	if s := call(proxied, "198.51.100.3"); s != http.StatusTooManyRequests {
		t.Fatalf("the third call through the PROXY header: %d, want 429: X-Forwarded-For must not replace it", s)
	}
	// Without a header the socket peer is 127.0.0.1, and X-Forwarded-For
	// is the source.
	plain := &http.Client{Transport: &http.Transport{TLSClientConfig: clientTLS(hash)}}
	for i := 0; i < 2; i++ {
		if s := call(plain, "198.51.100.9"); s != http.StatusOK {
			t.Fatalf("anonymous call %d with X-Forwarded-For: %d", i+1, s)
		}
	}
	if s := call(plain, "198.51.100.9"); s != http.StatusTooManyRequests {
		t.Fatalf("the third call with X-Forwarded-For: %d, want 429", s)
	}
}

// A proxyProtocol listener takes a PROXY header on TCP only: the UDP
// side, which serves WebTransport, is the plain socket, so a header sent
// there arrives as payload
// (sparrow.reference_server.proxy_protocol_tcp_only).
func TestProxyProtocolTCPOnly(t *testing.T) {
	t.Parallel()
	cfg := &Config{Listen: []ListenConfig{{Addr: "127.0.0.1:0", ProxyProtocol: true}}}
	var a Addrs
	ls, err := listen(cfg, &a)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		for _, l := range ls {
			l.close()
		}
	}()
	if _, ok := ls[0].ln.(*proxyproto.Listener); !ok {
		t.Fatalf("the TCP listener takes no PROXY header: %T", ls[0].ln)
	}
	c, err := net.Dial("udp", ls[0].pc.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	h := proxyproto.HeaderProxyFromAddrs(2, &net.UDPAddr{IP: net.IPv4(203, 0, 113, 7), Port: 4711}, c.LocalAddr())
	want, err := h.Format()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.WriteTo(c); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, len(want))
	_ = ls[0].pc.SetReadDeadline(time.Now().Add(10 * time.Second))
	n, _, err := ls[0].pc.ReadFrom(buf)
	if err != nil {
		t.Fatal(err)
	}
	if string(buf[:n]) != string(want) {
		t.Fatalf("the UDP side took the header: read %q, want %q", buf[:n], want)
	}
}

func TestAutomaticPortRetriesUDPConflict(t *testing.T) {
	t.Parallel()
	calls := 0
	conflict := func(network, addr string) (net.PacketConn, error) {
		calls++
		if calls == 1 {
			return nil, &net.OpError{Op: "listen", Net: network, Err: syscall.EADDRINUSE}
		}
		return net.ListenPacket(network, addr)
	}
	ln, pc, err := listenBoth("127.0.0.1:0", conflict)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	defer pc.Close()
	if calls < 2 || ln.Addr().String() != pc.LocalAddr().String() {
		t.Fatalf("after %d attempts: %s and %s", calls, ln.Addr(), pc.LocalAddr())
	}
}

func TestAutomaticPortStopsOnOtherErrors(t *testing.T) {
	t.Parallel()
	calls := 0
	_, _, err := listenBoth("127.0.0.1:0", func(string, string) (net.PacketConn, error) {
		calls++
		return nil, syscall.EACCES
	})
	if !errors.Is(err, syscall.EACCES) || calls != 1 {
		t.Fatalf("%d attempts: %v", calls, err)
	}
}
