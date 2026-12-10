package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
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
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	// The administrator also has a random bearer token in a file only the
	// owner reads, which a later start keeps.
	file, token := localToken(cfg)
	st, err := os.Stat(file)
	if err != nil || file != filepath.Join(dir, "admin.token") || st.Mode().Perm() != 0o600 || len(token) < 32 {
		t.Fatalf("token file %q: %v %v, token %d characters", file, st, err, len(token))
	}
	if cfg.Anonymous {
		t.Fatal("anonymous access is on")
	}
	// A program on the machine can become a node with a token the
	// administrator mints.
	if !cfg.Enroll {
		t.Fatal("enrolment is off")
	}
}

// startLocal starts the local hub in dir and waits for its descriptor; done
// receives the end of the process.
func startLocal(t *testing.T, dir string) (cmd *exec.Cmd, done chan error) {
	t.Helper()
	cmd = exec.Command(sparrowBin, "hub", "-dir", dir, "-port", "0")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done = make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	running := filepath.Join(dir, "running.json")
	testutil.Eventually(t, 15*time.Second, func() bool { _, err := os.Stat(running); return err == nil }, "the local hub did not start")
	return cmd, done
}

// clientIn runs the sparrow binary against the local hub of dir alone.
func clientIn(dir string) func(args ...string) (string, error) {
	return func(args ...string) (string, error) {
		cmd := exec.Command(sparrowBin, args...)
		cmd.Env = append(os.Environ(), "SPARROW_HUB_DIR="+dir, "SPARROW_HUB=", "SPARROW_TOKEN=", "SPARROW_KEY=")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
}

func TestLocalHubAnswersClientsWithNoHub(t *testing.T) {
	dir := t.TempDir()
	sparrow := clientIn(dir)
	if out, err := sparrow("facets"); err == nil || !strings.Contains(out, `no hub: start one with "sparrow hub"`) {
		t.Fatalf("with no hub running: %v\n%s", err, out)
	}
	cmd, done := startLocal(t, dir)
	out, err := sparrow("facets")
	if err != nil || !strings.Contains(out, "sparrow.hub.admin") {
		t.Fatalf("facets: %v\n%s", err, out)
	}
	if out, err := sparrow("admin", "get"); err != nil || !strings.Contains(out, "revision") {
		t.Fatalf("admin get on the local hub: %v\n%s", err, out)
	}

	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("the local hub did not stop")
	}
	if _, err := os.Stat(filepath.Join(dir, "running.json")); !os.IsNotExist(err) {
		t.Fatalf("running.json is still there after a clean stop: %v", err)
	}
}

// The descriptor names the administrator's token, which the hosted protocols
// take and which they ask for; a hub that is killed leaves its descriptor,
// and the next client says there is no hub and removes the file
// (sparrow.reference_server.local_hub).
func TestLocalHubTokenAndStaleDescriptor(t *testing.T) {
	dir := t.TempDir()
	cmd, done := startLocal(t, dir)
	running := filepath.Join(dir, "running.json")
	var d localHub
	raw, _ := os.ReadFile(running)
	if err := json.Unmarshal(raw, &d); err != nil || d.Credential != filepath.Join(dir, "admin.token") {
		t.Fatalf("running.json: %v\n%s", err, raw)
	}
	tok, _ := os.ReadFile(d.Credential)
	pin, _ := hex.DecodeString(d.CertHash)
	hc := &http.Client{Transport: &http.Transport{TLSClientConfig: clientTLS(pin)}}
	get := func(bearer string) int {
		req, _ := http.NewRequest("GET", d.Web+"/sparrow/openapi.json", nil)
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		r, err := hc.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.StatusCode
	}
	if with, without := get(strings.TrimSpace(string(tok))), get(""); with != 200 || without != 401 {
		t.Fatalf("OpenAPI with the token %d, without %d", with, without)
	}

	_ = cmd.Process.Kill()
	<-done
	if out, err := clientIn(dir)("facets"); err == nil || !strings.Contains(out, "no hub: ") {
		t.Fatalf("with a stale descriptor: %v\n%s", err, out)
	}
	if _, err := os.Stat(running); !os.IsNotExist(err) {
		t.Fatalf("the stale running.json is still there: %v", err)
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
