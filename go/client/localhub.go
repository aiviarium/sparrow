package client

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// LocalHub describes the hub of the desktop app on this computer, so
// programs here can join it without being told where it is. The desktop
// writes it to LocalHubPath (mode 0600) while it runs; only the user's own
// programs can read it, and its enrollment token lets them become nodes
// without asking.
type LocalHub struct {
	// Web is the hub's web address; WebSocket its session endpoint.
	Web       string `json:"web"`
	WebSocket string `json:"websocket"`
	// Enroll is an enrollment token for any node ID.
	Enroll  string    `json:"enroll,omitempty"`
	Expires time.Time `json:"expires,omitempty"`
	// PID is the desktop app's process.
	PID int `json:"pid,omitempty"`
	// App names the desktop app that wrote it, such as Crow's "electron" or "wails".
	App string `json:"app,omitempty"`
}

// LocalHubPath returns where the local hub's description is kept.
func LocalHubPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "sparrow", "local-hub.json")
}

// ReadLocalHub reads the local hub's description.
func ReadLocalHub() (*LocalHub, error) {
	p := LocalHubPath()
	if p == "" {
		return nil, errors.New("no user config directory")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("no local hub: start a desktop app that runs one (such as Crow), or give the hub's sparrow://node link")
		}
		return nil, err
	}
	var h LocalHub
	if err := json.Unmarshal(b, &h); err != nil {
		return nil, err
	}
	return &h, nil
}

// WriteLocalHub writes the local hub's description.
func WriteLocalHub(h *LocalHub) error {
	p := LocalHubPath()
	if p == "" {
		return errors.New("no user config directory")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// RemoveLocalHub removes the description, if it is this process's.
func RemoveLocalHub() {
	if h, err := ReadLocalHub(); err == nil && h.PID == os.Getpid() {
		_ = os.Remove(LocalHubPath())
	}
}

// NodeLink returns the link for joining the local hub as node id.
func (h *LocalHub) NodeLink(id string) *NodeLink {
	return &NodeLink{URL: h.WebSocket, ID: id, Enroll: h.Enroll}
}
