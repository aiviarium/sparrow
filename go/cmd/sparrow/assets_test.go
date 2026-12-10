package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/viewsiface"
	"github.com/aiviarium/sparrow/go/wire"
)

// TestAssetsDir: a hub with assetsDir serves the assets the manifest of a
// node's facet lists, found by the hash of their contents whatever the files
// are named, to a caller who sees the facet and to nobody else
// (reference_server.web_profile).
func TestAssetsDir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	assetDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	icon := []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")
	detail, err := viewsiface.Encode(&viewsiface.View{})
	if err != nil {
		t.Fatal(err)
	}
	manifest := assets.Encode(&assets.Manifest{Assets: []assets.Entry{
		{Hash: assets.Hash(icon), Kind: "acme.icons", MediaType: "image/svg+xml", Size: uint64(len(icon)), Name: "icon"},
		viewsiface.AssetEntry("detail", detail)}})
	for name, b := range map[string][]byte{"some-name.svg": icon, "detail.cbor": detail, "manifest.bin": manifest} {
		if err := os.WriteFile(filepath.Join(assetDir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	cfg := &Config{WebTransport: "127.0.0.1:0", WebSocket: "127.0.0.1:0", SelfSigned: true, DataDir: filepath.Join(dir, "data"), AssetsDir: assetDir}
	cfg.Web.Enabled = true
	cfg.Bootstrap = []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}}
	cfg.Tokens = append(cfg.Tokens, struct {
		Token     string   `json:"token"`
		Principal string   `json:"principal"`
		Groups    []string `json:"groups"`
	}{Token: "alice-token", Principal: "user:alice"})
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan Addrs, 1)
	done := make(chan error, 1)
	go func() { done <- Run(ctx, cfg, newLogger("error"), func(a Addrs) { ready <- a }) }()
	var a Addrs
	select {
	case a = <-ready:
	case err := <-done:
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		<-done
	})

	adm := func(args ...string) string {
		var out strings.Builder
		if err := run(append([]string{"-url", a.WebSocket, "-token", "adm", "-cert-hash", a.CertHash}, args...), strings.NewReader(""), &out); err != nil {
			t.Fatalf("%v: %v %s", args, err, out.String())
		}
		return out.String()
	}
	adm("set-secret", "acme-link", "acme-secret")
	doc := filepath.Join(dir, "doc.json")
	if err := os.WriteFile(doc, []byte(`{"nodes": {"acme": {"link": {"credential": "acme-link"}}}, "host": {"protocols": ["http"]},
		"grants": [{"principal": "user:alice", "target": "acme.*", "level": "use"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	adm("commit", "-confirm-within", "10000", "-confirm", doc)

	fb := node.NewFacet("acme.notes", "1.0.0").Annotation(assets.Annotation, cbor.AppendBytes(nil, assets.Hash(manifest)))
	fb.Service("Svc").Method("ping", node.Unit, node.Unit, func(context.Context, *session.ServerCall) (any, error) { return nil, nil })
	n := node.New(node.Options{Auth: &wire.Auth{Scheme: "link", Credentials: cbor.AppendText(nil, "acme-secret")}})
	if _, err := n.Add(context.Background(), fb.MustBuild()); err != nil {
		t.Fatal(err)
	}
	certHash, _ := hex.DecodeString(a.CertHash)
	dctx, dcancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer dcancel()
	if err := n.Dial(dctx, a.WebSocket, node.DialOptions{CertHashes: [][]byte{certHash}, HTTPClient: pinnedClient(certHash)}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Close)
	p := &hubProc{t: t, addrs: a}
	alice := p.client(t, a.WebSocket, "alice-token", nil)
	testutil.Eventually(t, 20*time.Second, func() bool {
		s := alice.Session()
		return s != nil && s.PeerFacet("acme.notes") != nil
	}, "acme.notes is not listed")

	get := func(hash []byte, token string) (int, []byte) {
		req, _ := http.NewRequest(http.MethodGet, a.Web+assets.URL(hash), nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := pinnedClient(certHash).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, b
	}
	for what, hash := range map[string][]byte{"the manifest": assets.Hash(manifest), "an asset it lists": assets.Hash(icon)} {
		if code, b := get(hash, "alice-token"); code != 200 || len(b) == 0 {
			t.Fatalf("%s: %d %q", what, code, b)
		}
		if code, _ := get(hash, ""); code != 401 {
			t.Fatalf("%s without a login: %d", what, code)
		}
	}
	if code, _ := get(assets.Hash([]byte("a file no manifest lists")), "alice-token"); code != 404 {
		t.Fatalf("an asset no facet reaches: %d", code)
	}

	// The OpenAPI document names the facet's view assets, and not its other
	// assets (sparrow.bridges.http.openapi.openapi_view_names).
	req, _ := http.NewRequest(http.MethodGet, a.Web+"/sparrow/openapi.json", nil)
	req.Header.Set("Authorization", "Bearer alice-token")
	resp, err := pinnedClient(certHash).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var openapi struct {
		Tags []map[string]any `json:"tags"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&openapi); err != nil {
		t.Fatal(err)
	}
	for _, tag := range openapi.Tags {
		if tag["name"] == "acme.notes" {
			if got := fmt.Sprint(tag["x-sparrow-views"]); got != "[detail]" {
				t.Fatalf("the views of acme.notes: %s", got)
			}
			return
		}
	}
	t.Fatalf("no tag of acme.notes: %v", openapi.Tags)
}
