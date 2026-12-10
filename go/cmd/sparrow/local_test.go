package main

import (
	"bytes"
	"encoding/hex"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/keyauth"
)

func TestInitLocalReusesFirstStart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "hub")
	path, err := initLocal(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	cfg1, _ := os.ReadFile(path)
	key1, err := keyauth.Load(filepath.Join(dir, "admin.key"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cfg1, []byte(key1.Principal())) {
		t.Fatalf("hub.json does not name the administrator %s:\n%s", key1.Principal(), cfg1)
	}
	if _, err := initLocal(dir, 9999); err != nil {
		t.Fatal(err)
	}
	cfg2, _ := os.ReadFile(path)
	key2, _ := keyauth.Load(filepath.Join(dir, "admin.key"))
	if !bytes.Equal(cfg1, cfg2) || key1.Principal() != key2.Principal() {
		t.Fatalf("a second start changed the file or the key:\n%s\n%s", cfg1, cfg2)
	}
	if _, err := LoadConfig(path); err != nil {
		t.Fatal(err)
	}
}

func TestLocalHubAnswersClientsWithNoHub(t *testing.T) {
	dir := t.TempDir()
	sparrow := func(args ...string) (string, error) {
		cmd := exec.Command(sparrowBin, args...)
		cmd.Env = append(os.Environ(), "SPARROW_HUB_DIR="+dir, "SPARROW_HUB=", "SPARROW_TOKEN=", "SPARROW_KEY=")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := sparrow("facets"); err == nil || !strings.Contains(out, `no hub: start one with "sparrow hub"`) {
		t.Fatalf("with no hub running: %v\n%s", err, out)
	}

	cmd := exec.Command(sparrowBin, "hub", "-dir", dir, "-port", "0")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	running := filepath.Join(dir, "running.json")
	testutil.Eventually(t, 15*time.Second, func() bool { _, err := os.Stat(running); return err == nil }, "the local hub did not start")

	out, err := sparrow("facets")
	if err != nil || !strings.Contains(out, "sparrow.hub.admin") {
		t.Fatalf("facets: %v\n%s", err, out)
	}

	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("the local hub did not stop")
	}
	if _, err := os.Stat(running); !os.IsNotExist(err) {
		t.Fatalf("running.json is still there after a clean stop: %v", err)
	}
}

// The local hub's first document hosts the bridges, and a hub that has a
// document keeps it (sparrow.reference_server.local_hub).
func TestLocalHubHostsFromItsFirstDocument(t *testing.T) {
	t.Parallel()
	status := func(data string) (call, openapi int) {
		cfg := &Config{Listen: []ListenConfig{{Addr: "127.0.0.1:0"}}, Web: WebConfig{Enabled: true}, SelfSigned: true,
			Anonymous: true, DataDir: data, hostAll: true, Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}}}
		a := runHub(t, cfg)
		hash, _ := hex.DecodeString(a.CertHash)
		c := &http.Client{Transport: &http.Transport{TLSClientConfig: clientTLS(hash)}}
		r, err := c.Post(a.Web+"/sparrow/call/sparrow.nodes/watch", "application/json", nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		o, err := c.Get(a.Web + "/sparrow/openapi.json")
		if err != nil {
			t.Fatal(err)
		}
		o.Body.Close()
		return r.StatusCode, o.StatusCode
	}
	if call, openapi := status(t.TempDir()); call != 200 || openapi != 200 {
		t.Fatalf("a first start: call %d, OpenAPI %d", call, openapi)
	}
	kept := t.TempDir()
	seedHosting(t, kept, 60, false)
	m := openManager(t, kept)
	snap := m.Get()
	doc := snap.Config
	doc.Host = nil
	if _, err := m.Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
		t.Fatal(err)
	}
	m.Stop()
	if call, openapi := status(kept); call != 404 || openapi != 404 {
		t.Fatalf("a start with a document that hosts nothing: call %d, OpenAPI %d", call, openapi)
	}
}
