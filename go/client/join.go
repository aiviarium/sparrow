package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/keyauth"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// NodeLink says how a program joins a hub as a node. It is read from a
// sparrow://node URL:
//
//	sparrow://node?url=wss://hub.example.com/sparrow/ws&id=printer&enroll=sen_...
//
// url is the hub's node endpoint (wss:// for WebSocket, https:// for
// WebTransport), id the node ID to ask for, enroll an optional enrollment
// token that adopts the node at once, pin an optional certificate hash for
// WebTransport (base64url SHA-256), and ws a WebSocket endpoint to fall
// back to.
type NodeLink struct {
	URL       string
	WebSocket string
	ID        string
	Enroll    string
	Pin       string
}

// ParseNodeLink reads a sparrow://node URL.
func ParseNodeLink(s string) (*NodeLink, error) {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil {
		return nil, err
	}
	if u.Scheme != "sparrow" || (u.Host != "node" && u.Opaque != "node") {
		return nil, fmt.Errorf("%q is not a sparrow://node link", s)
	}
	q := u.Query()
	l := &NodeLink{URL: q.Get("url"), WebSocket: q.Get("ws"), ID: q.Get("id"), Enroll: q.Get("enroll"), Pin: q.Get("pin")}
	if l.URL == "" || l.ID == "" {
		return nil, errors.New("a sparrow://node link needs url and id")
	}
	return l, nil
}

// String returns the link as a sparrow://node URL.
func (l *NodeLink) String() string {
	q := url.Values{}
	q.Set("url", l.URL)
	q.Set("id", l.ID)
	if l.WebSocket != "" {
		q.Set("ws", l.WebSocket)
	}
	if l.Enroll != "" {
		q.Set("enroll", l.Enroll)
	}
	if l.Pin != "" {
		q.Set("pin", l.Pin)
	}
	return "sparrow://node?" + q.Encode()
}

// DialOptions returns the node library's dial options for the link.
func (l *NodeLink) DialOptions() nd.DialOptions {
	o := nd.DialOptions{WebSocketURL: l.WebSocket}
	if l.Pin != "" {
		if h, err := decodePin(l.Pin); err == nil {
			o.CertHashes = [][]byte{h}
		}
	}
	return o
}

// Join gets the link credential of a node: from CredentialPath if an
// earlier Join stored it, else by signing in with the program's key and
// asking the hub's sparrow.hub.enroll to adopt it (at once with an
// enrollment token, or when an administrator approves). The credential is
// stored in CredentialPath for the next start.
type Join struct {
	Link *NodeLink
	// KeyPath holds the program's key, made on first use.
	KeyPath string
	// CredentialPath holds the link credential once the hub adopted the
	// node.
	CredentialPath string
	Facets         []string
	Description    string
	// Out gets progress for a person ("waiting for approval ...").
	Out io.Writer
}

// DefaultJoinPaths returns the key and credential paths for a node ID under
// dir (or the user's config directory).
func DefaultJoinPaths(dir, nodeID string) (key, cred string) {
	if dir == "" {
		if c, err := os.UserConfigDir(); err == nil {
			dir = filepath.Join(c, "sparrow", "nodes", nodeID)
		} else {
			dir = filepath.Join(".sparrow", nodeID)
		}
	}
	return filepath.Join(dir, "key"), filepath.Join(dir, "credential")
}

// Auth returns the node's link auth, enrolling first if needed.
func (j *Join) Auth(ctx context.Context) (*wire.Auth, error) {
	cred, err := j.Credential(ctx)
	if err != nil {
		return nil, err
	}
	return &wire.Auth{Scheme: "link", Credentials: cbor.AppendText(nil, cred)}, nil
}

// Credential returns the node's link credential, enrolling first if
// needed.
func (j *Join) Credential(ctx context.Context) (string, error) {
	if b, err := os.ReadFile(j.CredentialPath); err == nil {
		if s := strings.TrimSpace(string(b)); s != "" {
			return s, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	k, err := keyauth.LoadOrCreate(j.KeyPath)
	if err != nil {
		return "", err
	}
	cred, err := j.enroll(ctx, k)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(j.CredentialPath), 0o700); err != nil {
		return "", err
	}
	tmp := j.CredentialPath + ".tmp"
	if err := os.WriteFile(tmp, []byte(cred+"\n"), 0o600); err != nil {
		return "", err
	}
	return cred, os.Rename(tmp, j.CredentialPath)
}

// ErrRejected wraps the hub's refusal of an enrollment request.
var ErrRejected = errors.New("the hub rejected the enrollment")

func (j *Join) say(format string, a ...any) {
	if j.Out != nil {
		fmt.Fprintf(j.Out, format+"\n", a...)
	}
}

func (j *Join) enroll(ctx context.Context, k *keyauth.Key) (string, error) {
	backoff := time.Second
	for {
		cred, err := j.enrollOnce(ctx, k)
		if err == nil || errors.Is(err, ErrRejected) || ctx.Err() != nil {
			return cred, err
		}
		j.say("enrollment: %v; trying again in %v", err, backoff)
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}

func (j *Join) enrollOnce(ctx context.Context, k *keyauth.Key) (string, error) {
	n := nd.New(nd.Options{Auth: k.Auth(keyauth.Audience(j.Link.URL), time.Now())})
	dctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	err := n.Dial(dctx, j.Link.URL, j.Link.DialOptions())
	cancel()
	if err != nil {
		return "", err
	}
	defer n.Close()
	in := value.Struct{0: j.Link.ID}
	if len(j.Facets) > 0 {
		l := make([]any, len(j.Facets))
		for i, f := range j.Facets {
			l[i] = f
		}
		in[1] = l
	}
	if j.Link.Enroll != "" {
		in[2] = j.Link.Enroll
	}
	if j.Description != "" {
		in[3] = j.Description
	}
	c, err := n.Open(ctx, "sparrow.hub.enroll", "request", in, nil)
	if err != nil {
		return "", err
	}
	for {
		v, err := c.Recv(ctx)
		if err != nil {
			return "", err
		}
		u, _ := v.(value.Struct)
		st, _ := u[0].(string)
		switch st {
		case "pending":
			j.say("waiting for an administrator to approve node %q (key %s)", j.Link.ID, k.Fingerprint()[:16])
		case "approved":
			cred, _ := u[2].(string)
			if cred == "" {
				return "", errors.New("the hub approved the node without a credential")
			}
			if id, _ := u[1].(string); id != "" && id != j.Link.ID {
				j.say("the hub adopted this program as node %q", id)
			}
			return cred, nil
		case "rejected":
			reason, _ := u[3].(string)
			return "", fmt.Errorf("%w: %s", ErrRejected, reason)
		}
	}
}

func decodePin(s string) ([]byte, error) { return web.DecodeHash(s) }
