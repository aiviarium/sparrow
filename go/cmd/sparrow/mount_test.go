package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/web"
)

// TestHubMountsWithTokenFile starts two hubs from static files: the
// upstream, with the Web Profile and a node that ships signed modules, and a
// hub with a login mount of it whose credential source reads its token from
// a file. A web client of the second loads the mounted module; the token
// file is read on every request, so replacing it takes effect at once.
func TestHubMountsWithTokenFile(t *testing.T) {
	t.Parallel()
	up, _ := webHub(t, map[string]any{"tokens": []map[string]any{
		{"token": "alice-token", "principal": "user:alice", "groups": []string{"group:eng"}},
		{"token": "mount-token", "principal": "user:mount", "groups": []string{"group:eng"}}}})

	dir := t.TempDir()
	tokenFile := filepath.Join(dir, "mount.token")
	if err := os.WriteFile(tokenFile, []byte("mount-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{
		"webtransport": "127.0.0.1:0", "websocket": "127.0.0.1:0", "selfSigned": true, "web": true,
		"dataDir":           filepath.Join(dir, "data"),
		"bootstrap":         []map[string]string{{"principal": "user:admin", "credential": "admin-secret"}},
		"tokens":            []map[string]any{{"token": "alice-token", "principal": "user:alice", "groups": []string{"group:eng"}}},
		"credentialSources": map[string]any{"upstream": map[string]string{"tokenFile": tokenFile}},
		"log":               "debug", "shutdownGraceMs": 3000, "connectTimeoutMs": 15000,
	}
	b, _ := json.Marshal(cfg)
	if err := os.WriteFile(filepath.Join(dir, "hub.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	m := startHub(t, dir)
	doc := map[string]any{
		"nodes": map[string]any{"office": map[string]any{"link": map[string]any{"mount": map[string]any{
			"login": map[string]any{"origin": up.addrs.Web, "source": "upstream", "pin": up.addrs.Pin}}}}},
		"grants": []map[string]string{{"principal": "group:eng", "target": "office/*", "level": "use"}},
	}
	db, _ := json.Marshal(doc)
	docFile := filepath.Join(dir, "doc.json")
	_ = os.WriteFile(docFile, db, 0o600)
	if out := m.admin(t, m.addrs.WebSocket, "commit", "-confirm-within", "10000", "-confirm", docFile); !strings.Contains(out, `"revision": 1`) {
		t.Fatalf("commit: %s", out)
	}
	probe := m.client(t, m.addrs.WebSocket, "alice-token", nil)
	testutil.Eventually(t, 20*time.Second, func() bool {
		s := probe.Session()
		return s != nil && s.PeerFacet("office/echo") != nil
	}, "the mounted facet is not listed\n%s", m.logText())
	probe.Close()

	certHash, _ := hex.DecodeString(m.addrs.CertHash)
	wc := &web.Client{Base: m.addrs.Web, HTTP: pinnedClient(certHash),
		Authorize: func(r *http.Request) { r.Header.Set("Authorization", "Bearer alice-token") }}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	load := func() ([]byte, error) {
		cr, err := wc.Connect(ctx, web.ClientInfo{Name: "go-e2e", Version: "1.0.0", HostAPI: "3.2.0"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		hash, _ := web.DecodeHash(cr.SchemaHash)
		sc, _, err := wc.Schema(ctx, cr.SchemaURL, hash)
		if err != nil {
			t.Fatal(err)
		}
		manifests := map[string]*web.Manifest{}
		for i := range sc.Facets {
			f := &sc.Facets[i]
			mh, ok, err := web.ManifestHash(f)
			if err != nil || !ok {
				continue
			}
			m, err := wc.Manifest(ctx, mh)
			if err != nil {
				return nil, err
			}
			manifests[web.EncodeHash(mh)] = m
		}
		acc, _ := web.Accept(sc, manifests, "3.2.0")
		for _, mod := range acc {
			if mod.Facet == "office/echo" && mod.ID == "echo.ui" {
				b, _, err := wc.Asset(ctx, mod.Hash)
				return b, err
			}
		}
		t.Fatalf("no module echo.ui of office/echo: %v", acc)
		return nil, nil
	}
	// The token is read now: a wrong one is refused by the upstream.
	if err := os.WriteFile(tokenFile, []byte("not-a-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := load(); err == nil {
		t.Fatal("a module was served with a token the upstream refuses")
	}
	if err := os.WriteFile(tokenFile, []byte("mount-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := load()
	if err != nil || !strings.Contains(string(got), "echo.ui") {
		t.Fatalf("module: %q %v\n%s", got, err, m.logText())
	}
}

// TestCredentialSourcesConfig: unknown keys and a source with no token file
// are refused.
func TestCredentialSourcesConfig(t *testing.T) {
	t.Parallel()
	for name, cs := range map[string]string{
		"unknown key":   `{"up": {"tokenFile": "/x", "file": "y"}}`,
		"no token file": `{"up": {}}`,
	} {
		dir := t.TempDir()
		cfg := `{"websocket": "127.0.0.1:0", "websocketPlain": true, "dataDir": "` + dir + `",
			"bootstrap": [{"principal": "user:admin", "credential": "x"}], "credentialSources": ` + cs + `}`
		p := filepath.Join(dir, "hub.json")
		_ = os.WriteFile(p, []byte(cfg), 0o600)
		if _, err := LoadConfig(p); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
