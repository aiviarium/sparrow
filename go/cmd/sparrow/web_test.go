package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// manifestModule is a web.module manifest entry for a module file under the id.
func manifestModule(id, hostAPI string, file []byte) web.AssetEntry {
	meta := cbor.AppendMapHead(nil, 3)
	meta = cbor.AppendText(cbor.AppendText(meta, "version"), "1.0.0")
	meta = cbor.AppendArrayHead(cbor.AppendText(meta, "deps"), 0)
	meta = cbor.AppendText(cbor.AppendText(meta, "hostApi"), hostAPI)
	return web.AssetEntry{Hash: web.AssetHash(file), Kind: web.KindModule, MediaType: "text/javascript",
		Size: uint64(len(file)), Name: id, Meta: meta}
}

// webHub starts the sparrow-hub binary with the Web Profile on and two
// examples/echo-node processes: echo, which dials in and ships an asset
// manifest with two client modules (one for host API 3, one for host API
// 9), and dialed, which the hub dials.
func webHub(t *testing.T, extra map[string]any) (*hubProc, []byte) {
	dir := t.TempDir()
	assets := filepath.Join(dir, "assets")
	_ = os.MkdirAll(assets, 0o755)
	app := []byte("export default function register(host) { return { id: 'echo.ui' }; }\n")
	stray := []byte("export default function register(host) { return { id: 'echo.stray' }; }\n")
	_ = os.WriteFile(filepath.Join(assets, "echo-ui.js"), app, 0o644)
	_ = os.WriteFile(filepath.Join(assets, "echo-stray.js"), stray, 0o644)
	manifest := web.EncodeManifest(&web.Manifest{Assets: []web.AssetEntry{
		manifestModule("echo.ui", "^3.1", app),
		manifestModule("echo.stray", "^9", stray),
	}})
	manifestFile := filepath.Join(dir, "echo-manifest.cbor")
	_ = os.WriteFile(manifestFile, manifest, 0o644)
	// The manifest is an asset like any other: the hub's asset store holds
	// its bytes as well.
	_ = os.WriteFile(filepath.Join(assets, "echo-manifest.cbor"), manifest, 0o644)

	cfg := map[string]any{
		"webtransport": "127.0.0.1:0", "websocket": "127.0.0.1:0", "selfSigned": true,
		"dataDir":   filepath.Join(dir, "data"),
		"bootstrap": []map[string]string{{"principal": "user:admin", "credential": "admin-secret"}},
		"tokens":    []map[string]any{{"token": "alice-token", "principal": "user:alice", "groups": []string{"group:eng"}}},
		"web":       map[string]any{"assetsDir": assets, "minHostApi": "3.0.0"},
		"log":       "debug", "shutdownGraceMs": 3000, "connectTimeoutMs": 5000,
	}
	for k, v := range extra {
		cfg[k] = v
	}
	b, _ := json.Marshal(cfg)
	_ = os.WriteFile(filepath.Join(dir, "hub.json"), b, 0o600)
	p := startHub(t, dir)
	if p.addrs.Web == "" {
		t.Fatalf("no web address: %+v", p.addrs)
	}

	_, url, pin := echoListening(t, "dialed", "dial-secret")
	p.admin(t, p.addrs.WebSocket, "set-secret", "dialed-cred", "dial-secret")
	p.admin(t, p.addrs.WebSocket, "set-secret", "echo-cred", "echo-secret")
	webExt := cbor.AppendMapHead(nil, 1)
	webExt = cbor.AppendRaw(cbor.AppendText(webExt, "web.apply"), cbor.AppendText(nil, "reload"))
	webExt, _ = cbor.Canonical(webExt, cbor.Options{})
	doc := map[string]any{
		"nodes": map[string]any{
			"echo":   map[string]any{"link": map[string]any{"credential": "echo-cred"}},
			"dialed": map[string]any{"link": map[string]any{"dial": map[string]any{"url": url, "pin": pin, "credential": "dialed-cred"}}}},
		"extensions": map[string]string{"ref.web": hex.EncodeToString(webExt)},
		"grants":     []map[string]string{{"principal": "group:eng", "target": "echo", "level": "use"}, {"principal": "group:eng", "target": "dialed", "level": "use"}},
	}
	db, _ := json.Marshal(doc)
	docFile := filepath.Join(dir, "doc.json")
	_ = os.WriteFile(docFile, db, 0o600)
	if out := p.admin(t, p.addrs.WebSocket, "commit", "-confirm-within", "10000", "-confirm", docFile); !strings.Contains(out, `"revision": 1`) {
		t.Fatalf("commit: %s", out)
	}
	p.echoDialIn(t, "echo", "echo-secret", "-asset-manifest", manifestFile)
	// Wait until both nodes are connected, so the schema stays put.
	probe := p.client(t, p.addrs.WebSocket, "alice-token", nil)
	testutil.Eventually(t, 20*time.Second, func() bool {
		s := probe.Session()
		return s != nil && s.PeerFacet("echo") != nil && s.PeerFacet("dialed") != nil
	}, "nodes not listed")
	probe.Close()
	h, _ := hex.DecodeString(p.addrs.CertHash)
	return p, h
}

// TestWebEndToEnd runs the built sparrow-hub with the Web Profile and goes
// through what a browser client does, over WebTransport and over
// WebSocket: /connect, a ticket in Hello, calls to the dial-in and the
// dialed node, ticket replay refused, AuthRefresh with a refreshed ticket,
// the schema resource, and module acceptance and fetch.
func TestWebEndToEnd(t *testing.T) {
	t.Parallel()
	p, certHash := webHub(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	wc := &web.Client{Base: p.addrs.Web, HTTP: pinnedClient(certHash),
		Authorize: func(r *http.Request) { r.Header.Set("Authorization", "Bearer alice-token") }}
	for _, binding := range []string{"webtransport", "websocket"} {
		t.Run(binding, func(t *testing.T) {
			cr, err := wc.Connect(ctx, web.ClientInfo{Name: "go-e2e", Version: "1.0.0", HostAPI: "3.2.0"}, nil)
			if err != nil {
				t.Fatalf("connect: %v\n%s", err, p.logText())
			}
			if cr.Endpoints.WebTransport != p.addrs.WebTransport || cr.Endpoints.WebSocket != p.addrs.WebSocket {
				t.Fatalf("endpoints %+v vs %+v", cr.Endpoints, p.addrs)
			}
			if len(cr.ServerCertificateHashes) != 1 || cr.ServerCertificateHashes[0] != web.EncodeHash(certHash) {
				t.Fatalf("serverCertificateHashes %v", cr.ServerCertificateHashes)
			}
			endpoint := cr.Endpoints.WebTransport
			if binding == "websocket" {
				endpoint = cr.Endpoints.WebSocket
			}
			statuses := make(chan *wire.AuthStatus, 4)
			dial := func(ticket string) (*node.Node, error) {
				n := node.New(node.Options{Auth: &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, ticket)},
					Session: func(c *session.Config) {
						c.OnAuthStatus = func(s *session.Session, m *wire.AuthStatus) { statuses <- m }
					}})
				do := node.DialOptions{CertHashes: [][]byte{certHash}, HTTPClient: pinnedClient(certHash)}
				dctx, dcancel := context.WithTimeout(ctx, 15*time.Second)
				defer dcancel()
				if err := n.Dial(dctx, endpoint, do); err != nil {
					return nil, err
				}
				t.Cleanup(n.Close)
				return n, nil
			}
			c, err := dial(cr.Ticket)
			if err != nil {
				t.Fatalf("dial with the ticket: %v\n%s", err, p.logText())
			}
			s := c.Session()
			if h, _ := s.PeerSchema().Schema().Hash(); web.EncodeHash(h) != cr.SchemaHash {
				t.Fatalf("the session's schema is not the one /connect named")
			}
			testutil.Eventually(t, 20*time.Second, func() bool {
				return s.PeerFacet("echo") != nil && s.PeerFacet("dialed") != nil
			}, "echo and dialed not listed")
			if v, err := c.Call(ctx, "echo", "echo", "through the web profile"); err != nil || v != "through the web profile" {
				t.Fatalf("echo: %v %v", v, err)
			}
			if v, err := c.Call(ctx, "echo", "whoami", nil); err != nil || v != "user:alice" {
				t.Fatalf("whoami: %v %v", v, err)
			}
			if v, err := c.Call(ctx, "dialed", "reverse", "dialed"); err != nil || v != "delaid" {
				t.Fatalf("dialed: %v %v", v, err)
			}
			// A ticket is single-use.
			if _, err := dial(cr.Ticket); session.Code(err) != status.Unauthenticated {
				t.Fatalf("replayed ticket: %v", err)
			}
			// Refresh: a new ticket for this endpoint, sent in AuthRefresh.
			nt, err := wc.Refresh(ctx, endpoint)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.RefreshAuth(wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, nt)}); err != nil {
				t.Fatal(err)
			}
			select {
			case m := <-statuses:
				sexp, _ := time.Parse(time.RFC3339, cr.SessionExpiresAt)
				if status.Code(m.Status) != status.OK || m.ExpiresAt == nil || m.ExpiresAt.Sec < sexp.Unix() {
					t.Fatalf("AuthStatus %+v", m)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("no AuthStatus after AuthRefresh")
			}
			if _, err := c.Call(ctx, "echo", "echo", "after refresh"); err != nil {
				t.Fatal(err)
			}
			// The schema resource, checked against the session's hash.
			cur := s.PeerSchema().Schema()
			ch, _ := cur.Hash()
			// The schema may have grown since /connect; ask /connect again
			// for the current hash and fetch that.
			cr2, err := wc.Connect(ctx, web.ClientInfo{Name: "go-e2e", HostAPI: "3.2.0"}, ch)
			if err != nil {
				t.Fatal(err)
			}
			hh, _ := web.DecodeHash(cr2.SchemaHash)
			sc, _, err := wc.Schema(ctx, cr2.SchemaURL, hh)
			if err != nil {
				t.Fatalf("schema: %v", err)
			}
			if !bytes.Equal(hh, ch) {
				t.Fatalf("the schema resource differs from the session's schema")
			}
			// Modules: the manifests are fetched, echo.ui accepted, echo.stray
			// (another host API) skipped and reported to the client.
			manifests := map[string]*web.Manifest{}
			for i := range sc.Facets {
				f := &sc.Facets[i]
				mh, ok, err := web.ManifestHash(f)
				if err != nil || !ok {
					continue
				}
				m, err := wc.Manifest(ctx, mh)
				if err != nil {
					t.Fatalf("manifest: %v", err)
				}
				manifests[web.EncodeHash(mh)] = m
			}
			acc, rej := web.Accept(sc, manifests, "3.2.0")
			if len(acc) != 1 || acc[0].ID != "echo.ui" || len(rej) != 1 || rej[0].ID != "echo.stray" || rej[0].Reason != web.ReasonHostAPI {
				t.Fatalf("accepted %v rejected %v", acc, rej)
			}
			for _, mod := range acc {
				b, hdr, err := wc.Asset(ctx, mod.Hash)
				if err != nil {
					t.Fatalf("module: %v", err)
				}
				if cc := hdr.Get("Cache-Control"); cc != "private, max-age=31536000, immutable" {
					t.Fatalf("Cache-Control %q", cc)
				}
				_ = b
			}
			// An asset no facet reaches is not served.
			if _, _, err := wc.Asset(ctx, append([]byte{1}, make([]byte, 32)...)); err == nil {
				t.Fatal("unknown asset served")
			}
		})
	}
	// A ticket presented to a hub instance it was not issued for is
	// refused: here, a ticket of the right shape signed by another key.
	_, other, _ := ed25519.GenerateKey(nil)
	forged, _, _ := (&web.Tickets{Key: other, Audience: p.addrs.WebTransport}).Issue(&web.Login{Principal: "user:alice", Session: "x", Expires: time.Now().Add(time.Hour)})
	n := node.New(node.Options{Auth: &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, forged)}})
	err := n.Dial(ctx, p.addrs.WebTransport, node.DialOptions{CertHashes: [][]byte{certHash}})
	if session.Code(err) != status.Unauthenticated {
		t.Fatalf("forged ticket: %v", err)
	}
	// /connect without a login.
	anon := &web.Client{Base: p.addrs.Web, HTTP: pinnedClient(certHash)}
	if _, err := anon.Connect(ctx, web.ClientInfo{HostAPI: "3.2.0"}, nil); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("anonymous connect: %v", err)
	}
}
