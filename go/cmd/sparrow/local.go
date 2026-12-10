// The local hub: "sparrow hub" with no -config keeps its state in one
// directory, and client commands with no hub named find it there
// (sparrow.reference_server.local_hub).
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/keyauth"
	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
)

// localHub is the descriptor of a running local hub, running.json.
type localHub struct {
	Addrs
	// Key is the file of the local administrator's key, and Credential the
	// file of its bearer token.
	Key        string `json:"key"`
	Credential string `json:"credential,omitempty"`
}

// localDir is the local hub's state directory.
func localDir() string {
	if d := os.Getenv("SPARROW_HUB_DIR"); d != "" {
		return d
	}
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "sparrow", "hub")
	}
	if home, err := os.UserHomeDir(); err == nil && runtime.GOOS == "linux" {
		return filepath.Join(home, ".local", "state", "sparrow", "hub")
	}
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "sparrow", "hub")
}

// initLocal makes the state directory, the administrator's key and hub.json,
// with the administrator's bearer token, when they are missing, and returns
// the path of hub.json (sparrow.reference_server.local_hub.first_start).
func initLocal(dir string, port int) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	k, err := keyauth.LoadOrCreate(filepath.Join(dir, "admin.key"))
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "hub.json")
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return path, err
	}
	token := filepath.Join(dir, "admin.token")
	if err := newToken(token); err != nil {
		return "", err
	}
	return path, writeJSONFile(path, map[string]any{
		"listen":     []map[string]any{{"addr": fmt.Sprintf("127.0.0.1:%d", port)}},
		"selfSigned": true,
		"dataDir":    filepath.Join(dir, "data"),
		"keys":       true,
		"enroll":     true,
		"web":        true,
		"bootstrap":  []map[string]any{{"principal": k.Principal(), "credentialFile": token}},
	})
}

// localToken is the file and the value of the bearer token the local hub's
// hub.json gives its administrator, or "" for none.
func localToken(c *Config) (file, token string) {
	for _, b := range c.Bootstrap {
		if b.CredentialFile != "" {
			file, _ = filepath.Abs(b.CredentialFile)
			return file, b.Credential
		}
	}
	return "", ""
}

// newToken writes a random bearer token to path, readable by its owner only,
// unless the file has one.
func newToken(path string) error {
	if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) > 0 {
		return nil
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(hex.EncodeToString(b)+"\n"), 0o600)
}

// hostLocal applies the local hub's first administration document, which hosts
// every protocol until its administrator changes it
// (sparrow.reference_server.local_hub). A hub that has a document already
// keeps it.
func hostLocal(m *admin.Manager) error {
	snap := m.Get()
	if snap.Revision != 0 {
		return nil
	}
	doc := snap.Config
	doc.Host = &admin.Hosting{Protocols: []admin.Protocol{admin.HTTP, admin.JSONRPC, admin.GRPC, admin.GRPCWeb, admin.Connect}}
	_, err := m.Commit(&admin.CommitRequest{Config: doc})
	return err
}

// writeJSONFile writes v to path atomically, readable by its owner only.
func writeJSONFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// connectLocal signs in to the running local hub with its administrator's
// key, trusting exactly the certificate the descriptor pins.
func connectLocal(ctx context.Context, cfg func(*session.Config)) (*conn, error) {
	running := filepath.Join(localDir(), "running.json")
	b, err := os.ReadFile(running)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New(`no hub: start one with "sparrow hub", or pass -hub`)
	}
	var d localHub
	if err == nil {
		err = json.Unmarshal(b, &d)
	}
	if err != nil {
		return nil, err
	}
	pin, err := hex.DecodeString(d.Pin)
	if err != nil || len(pin) != sha256.Size {
		return nil, errors.New("running.json holds no valid pin")
	}
	k, err := keyauth.Load(d.Key)
	if err != nil {
		return nil, err
	}
	// A hub that was killed leaves its descriptor: nothing listens where it says.
	if u, err := url.Parse(d.WebSocket); err == nil {
		c, err := (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "tcp", u.Host)
		if err != nil {
			_ = os.Remove(running)
			return nil, fmt.Errorf(`no hub: %v (start one with "sparrow hub", or pass -hub)`, err)
		}
		c.Close()
	}
	tc := client.PinnedTLS(pin)
	do := node.DialOptions{TLSConfig: tc, HTTPClient: &http.Client{Transport: &http.Transport{TLSClientConfig: tc}}}
	return dialDirect(ctx, d.WebSocket, k.Auth(keyauth.Audience(d.WebSocket), time.Now()), cfg, do)
}
