package signintest_test

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"errors"
	"net/url"
	"path/filepath"
	"sync"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/aiviarium/sparrow/signin"
)

// The roles the tests declare: the administrator and the default member,
// and ops, a role of its own.
const (
	admin  signin.Role = "admin"
	member signin.Role = "member"
	ops    signin.Role = "ops"
)

var testRoles = signin.Roles{
	Defs: []signin.RoleDef{
		{Name: admin, Groups: []string{"admin", "member"}},
		{Name: ops, Groups: []string{"ops", "member"}},
		{Name: member, Groups: []string{"member"}},
	},
	Administrator: admin,
	Default:       member,
}

// openDB opens a fresh SQLite database, one writer as the store wants
// (storage.backend.one_writer).
func openDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "signin.db")
	q := url.Values{
		"_pragma": {"busy_timeout(5000)", "journal_mode(wal)", "foreign_keys(1)", "synchronous(off)"},
		"_txlock": {"immediate"},
	}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?"+q.Encode())
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// sealer is a Sealer in memory: AES-256-GCM under a key of the test.
type sealer struct{ aead cipher.AEAD }

func newSealer(t *testing.T) *sealer {
	t.Helper()
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		t.Fatal(err)
	}
	blk, err := aes.NewCipher(key[:])
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCM(blk)
	if err != nil {
		t.Fatal(err)
	}
	return &sealer{aead: aead}
}

func (s *sealer) Seal(b []byte) ([]byte, error) {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return s.aead.Seal(nonce, nonce, b, nil), nil
}

func (s *sealer) Open(b []byte) ([]byte, error) {
	n := s.aead.NonceSize()
	if len(b) < n {
		return nil, errors.New("sealer: the value is too short")
	}
	return s.aead.Open(nil, b[:n], b[n:], nil)
}

// audit records what was done, for the tests to read.
type audit struct {
	mu      sync.Mutex
	entries []signin.AuditEntry
}

func (a *audit) Record(_ context.Context, e signin.AuditEntry) (uint64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.entries = append(a.entries, e)
	return uint64(len(a.entries)), nil
}

// actions is the audit's actions, oldest first.
func (a *audit) actions() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for _, e := range a.entries {
		out = append(out, e.Action)
	}
	return out
}
