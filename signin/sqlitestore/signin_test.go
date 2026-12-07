package sqlitestore_test

import (
	"context"
	"database/sql"
	"net/url"
	"path/filepath"
	"sync"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/aiviarium/sparrow/signin"
	"github.com/aiviarium/sparrow/signin/internal/ids"
	"github.com/aiviarium/sparrow/signin/signintest"
	"github.com/aiviarium/sparrow/signin/sqlitestore"
)

// open opens path, one writer as the store wants
// (storage.backend.one_writer).
func open(t *testing.T, path string) *sql.DB {
	t.Helper()
	q := url.Values{
		"_pragma": {"busy_timeout(5000)", "journal_mode(wal)", "foreign_keys(1)", "synchronous(off)"},
		"_txlock": {"immediate"},
	}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?"+q.Encode())
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	return db
}

func TestConformance(t *testing.T) {
	signintest.Run(t, func(t *testing.T) func() signin.Storage {
		path := filepath.Join(t.TempDir(), "signin.db")
		var mu sync.Mutex
		var last *sql.DB
		return func() signin.Storage {
			mu.Lock()
			defer mu.Unlock()
			if last != nil {
				_ = last.Close()
			}
			db := open(t, path)
			if err := sqlitestore.Migrate(context.Background(), db); err != nil {
				t.Fatal(err)
			}
			last = db
			return sqlitestore.Storage{DB: db}
		}
	})
}

// schemaV1 is the tables of the schema version 1 that matter to the move
// to version 2: accounts with the CHECK on their role, and the tables that
// refer to them.
const schemaV1 = `
CREATE TABLE users (
    id BLOB PRIMARY KEY, principal TEXT NOT NULL UNIQUE, name TEXT NOT NULL, email TEXT,
    disabled INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL);
CREATE TABLE accounts (
    id BLOB PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    login TEXT UNIQUE,
    role TEXT NOT NULL CHECK (role IN ('admin', 'member')),
    active INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL, last_sign_in INTEGER,
    failures INTEGER NOT NULL DEFAULT 0, locked_until INTEGER);
CREATE TABLE passwords (
    account BLOB PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
    hash TEXT NOT NULL, created_at INTEGER NOT NULL, last_used INTEGER);
CREATE TABLE invites (
    hash BLOB PRIMARY KEY, account BLOB NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('invite', 'reset', 'credential')),
    created_by TEXT NOT NULL, created_at INTEGER NOT NULL, expires_at INTEGER NOT NULL);
CREATE TABLE signin_schema (name TEXT PRIMARY KEY, version INTEGER NOT NULL);
INSERT INTO signin_schema VALUES ('signin', 1);
INSERT INTO users VALUES (x'00000000000000000000000000000001', 'user:ada', 'Ada', NULL, 0, 1);
INSERT INTO accounts VALUES (x'00000000000000000000000000000001', 'ada', 'admin', 1, 1, NULL, 0, NULL);
INSERT INTO passwords VALUES (x'00000000000000000000000000000001', 'hash', 1, NULL);
INSERT INTO invites VALUES (x'aa', x'00000000000000000000000000000001', 'credential', 'user:ada', 1, 9223372036854775807);
`

// A database of schema version 1 moves to version 2 with its rows kept, the
// tables that refer to accounts still referring to them, and the roles no
// longer limited to two.
func TestMigrateFromVersion1(t *testing.T) {
	ctx := context.Background()
	db := open(t, filepath.Join(t.TempDir(), "signin.db"))
	defer db.Close()
	if _, err := db.ExecContext(ctx, schemaV1); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ { // The second run changes nothing.
		if err := sqlitestore.Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	var version, fk, accounts, passwords, invites int
	var role string
	for q, dst := range map[string]*int{
		`SELECT version FROM signin_schema WHERE name = 'signin'`: &version,
		`PRAGMA foreign_keys`:            &fk,
		`SELECT count(*) FROM accounts`:  &accounts,
		`SELECT count(*) FROM passwords`: &passwords,
		`SELECT count(*) FROM invites`:   &invites,
	} {
		if err := db.QueryRowContext(ctx, q).Scan(dst); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if err := db.QueryRowContext(ctx, `SELECT role FROM accounts WHERE login = 'ada'`).Scan(&role); err != nil {
		t.Fatal(err)
	}
	if version != sqlitestore.SchemaVersion || fk != 1 || accounts != 1 || passwords != 1 || invites != 1 || role != "admin" {
		t.Fatalf("after the migration: version %d, foreign keys %d, %d accounts, %d passwords, %d invites, role %q",
			version, fk, accounts, passwords, invites, role)
	}
	// A role of the embedder's own is kept.
	s := sqlitestore.Storage{DB: db}
	in, err := s.CreateInvite(ctx, signin.NewInvite{Kind: signin.KindInvite, Role: "ops", First: true, Principal: func([16]byte) string { return "user:new" },
		Hash: []byte("h"), By: "local", Expires: time.Now().Add(time.Hour)})
	if err != nil || in.Role != "ops" {
		t.Fatalf("an invite of a role of the embedder's: %+v %v", in, err)
	}
	// The migrated accounts take an import, which is pending until its first credential.
	imp, err := s.ImportAccount(ctx, signin.NewImport{ID: ids.OfSubject("281474976710656"), ImportedSubject: "281474976710656", Principal: "user:281474976710656",
		Name: "Bo", Login: "bo", Role: "member", Hash: []byte("imp"), By: "local", Expires: time.Now().Add(time.Hour)})
	if err != nil || imp.Active {
		t.Fatalf("an import into a migrated database: %+v %v", imp, err)
	}
	if _, done, err := s.Redeem(ctx, []byte("imp"), time.Now(), signin.Redemption{PasswordHash: "pw"}); err != nil || !done.Active {
		t.Fatalf("redeeming it: %+v %v", done, err)
	}
	// The tables that referred to the old accounts refer to the new ones: an
	// account's removal takes its password and invites along.
	a, err := s.Account(ctx, [16]byte{15: 1})
	if err != nil || a.Login != "ada" || !a.Active {
		t.Fatalf("the account kept: %+v %v", a, err)
	}
	if err := s.Remove(ctx, a.ID, "ops"); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"passwords", "invites"} {
		var n int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` WHERE account = ?`, a.ID[:]).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s of the removed account: %d %v", table, n, err)
		}
	}
}
