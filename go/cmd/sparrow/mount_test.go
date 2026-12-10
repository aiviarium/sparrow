package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/internal/testutil"
)

// TestHubMountsWithTokenFile starts two hubs from static files: the
// upstream, with the Web Profile and an echo node, and a hub with a login
// mount of it whose credential source reads its token from a file. A client
// of the second hub sees the mounted facet.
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
