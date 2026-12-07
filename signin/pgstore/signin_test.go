package pgstore_test

import (
	"testing"
	"time"

	"github.com/aiviarium/sparrow/signin"
	"github.com/aiviarium/sparrow/signin/internal/ids"
	"github.com/aiviarium/sparrow/signin/internal/pgtest"
	"github.com/aiviarium/sparrow/signin/pgstore"
	"github.com/aiviarium/sparrow/signin/signintest"
)

func TestConformance(t *testing.T) {
	signintest.Run(t, func(t *testing.T) func() signin.Storage {
		url := pgtest.URL(t)
		return func() signin.Storage {
			s := pgstore.Storage{Pool: pgtest.Pool(t, url), Schema: "signin"}
			if err := s.Migrate(t.Context()); err != nil {
				t.Fatal(err)
			}
			return s
		}
	})
}

// schemaV1 is the tables of the schema version 1 that matter to the move to
// version 2: accounts with the CHECK on their role, and the tables that
// refer to them.
const schemaV1 = `
CREATE SCHEMA signin;
CREATE TABLE signin.users (id uuid PRIMARY KEY, principal text NOT NULL UNIQUE, name text NOT NULL, email text,
    disabled boolean NOT NULL DEFAULT false, created_at timestamp with time zone NOT NULL DEFAULT now());
CREATE TABLE signin.accounts (
    id uuid PRIMARY KEY REFERENCES signin.users(id) ON DELETE CASCADE,
    login text UNIQUE,
    role text NOT NULL CHECK (role IN ('admin', 'member')),
    active boolean NOT NULL DEFAULT false, created_at timestamp with time zone NOT NULL DEFAULT now(),
    last_sign_in timestamp with time zone, failures integer NOT NULL DEFAULT 0, locked_until timestamp with time zone);
CREATE TABLE signin.invites (
    hash bytea PRIMARY KEY, account uuid NOT NULL REFERENCES signin.accounts(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('invite', 'reset', 'credential')),
    created_by text NOT NULL, created_at timestamp with time zone NOT NULL DEFAULT now(),
    expires_at timestamp with time zone NOT NULL);
CREATE TABLE signin.signin_schema (name text PRIMARY KEY, version integer NOT NULL);
INSERT INTO signin.signin_schema VALUES ('signin', 1);
INSERT INTO signin.users (id, principal, name) VALUES ('00000000-0000-0000-0000-000000000001', 'user:ada', 'Ada');
INSERT INTO signin.accounts (id, login, role, active) VALUES ('00000000-0000-0000-0000-000000000001', 'ada', 'admin', true);
INSERT INTO signin.invites (hash, account, kind, created_by, expires_at)
    VALUES ('\xaa', '00000000-0000-0000-0000-000000000001', 'credential', 'user:ada', 'infinity');
`

// A database of schema version 1 moves to version 2 with its rows kept and
// the roles no longer limited to two.
func TestMigrateFromVersion1(t *testing.T) {
	ctx := t.Context()
	pool := pgtest.Pool(t, pgtest.URL(t))
	if _, err := pool.Exec(ctx, schemaV1); err != nil {
		t.Fatal(err)
	}
	s := pgstore.Storage{Pool: pool, Schema: "signin"}
	for i := 0; i < 2; i++ { // The second run changes nothing.
		if err := s.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
	}
	var version, accounts, invites int
	var role string
	for q, dst := range map[string]any{
		`SELECT version FROM signin.signin_schema WHERE name = 'signin'`: &version,
		`SELECT count(*) FROM signin.accounts`:                           &accounts,
		`SELECT count(*) FROM signin.invites`:                            &invites,
		`SELECT role FROM signin.accounts WHERE login = 'ada'`:           &role,
	} {
		if err := pool.QueryRow(ctx, q).Scan(dst); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if version != pgstore.SchemaVersion || accounts != 1 || invites != 1 || role != "admin" {
		t.Fatalf("after the migration: version %d, %d accounts, %d invites, role %q", version, accounts, invites, role)
	}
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
}
