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
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/node"
)

// runHub runs Run in this process until the test ends and returns its
// endpoints.
func runHub(t *testing.T, cfg *Config) Addrs {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan Addrs, 1)
	done := make(chan error, 1)
	go func() { done <- Run(ctx, cfg, newLogger("error"), func(a Addrs) { ready <- a }) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	select {
	case a := <-ready:
		return a
	case err := <-done:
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
		TLS:        TLSConfig{Key: keyFile, Cert: certFile, Names: []NamedCert{{Name: "hub.example.test", Cert: edgeFile}}},
		Bootstrap:  []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}},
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
