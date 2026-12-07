package sqlitestore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SchemaVersion is the newest schema this package knows. A database with a
// newer one is refused (storage.newer_schema).
const SchemaVersion = 1

// schema is the store's tables, as the embedder's database has them: the
// same names and columns as the sign-in tables an earlier embedder made
// package existed, so its database migrates as a no-op
// (storage.own_tables). users is the embedder's record of a person; one
// that already has the table keeps it, with its own columns.
const schema = `
CREATE TABLE IF NOT EXISTS users (
    id         BLOB PRIMARY KEY,
    principal  TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    email      TEXT,
    disabled   INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS accounts (
    id           BLOB PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    login        TEXT UNIQUE,
    role         TEXT NOT NULL CHECK (role IN ('admin', 'member')),
    active       INTEGER NOT NULL DEFAULT 0,
    created_at   INTEGER NOT NULL,
    last_sign_in INTEGER,
    failures     INTEGER NOT NULL DEFAULT 0,
    locked_until INTEGER
);

CREATE TABLE IF NOT EXISTS passwords (
    account    BLOB PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
    hash       TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    last_used  INTEGER
);

CREATE TABLE IF NOT EXISTS passkeys (
    id         BLOB PRIMARY KEY,
    account    BLOB NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    credential TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    last_used  INTEGER
);
CREATE INDEX IF NOT EXISTS passkeys_account ON passkeys (account);

CREATE TABLE IF NOT EXISTS invites (
    hash       BLOB PRIMARY KEY,
    account    BLOB NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    kind       TEXT NOT NULL CHECK (kind IN ('invite', 'reset', 'credential')),
    created_by TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS invites_account ON invites (account);

CREATE TABLE IF NOT EXISTS signin_sessions (
    hash       BLOB PRIMARY KEY,
    account    BLOB NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    seen_at    INTEGER NOT NULL,
    expires_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS signin_sessions_account ON signin_sessions (account);

CREATE TABLE IF NOT EXISTS auth_requests (
    id         BLOB PRIMARY KEY,
    request    TEXT NOT NULL,
    account    BLOB REFERENCES accounts (id) ON DELETE CASCADE,
    auth_time  INTEGER,
    amr        TEXT NOT NULL DEFAULT '[]',
    code_hash  BLOB UNIQUE,
    expires_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    hash        BLOB PRIMARY KEY,
    family      BLOB NOT NULL,
    account     BLOB NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    client_id   TEXT NOT NULL,
    scopes      TEXT NOT NULL,
    amr         TEXT NOT NULL DEFAULT '[]',
    auth_time   INTEGER NOT NULL,
    created_at  INTEGER NOT NULL,
    expires_at  INTEGER NOT NULL,
    replaced_at INTEGER
);
CREATE INDEX IF NOT EXISTS refresh_tokens_family ON refresh_tokens (family);
CREATE INDEX IF NOT EXISTS refresh_tokens_account ON refresh_tokens (account);

CREATE TABLE IF NOT EXISTS device_codes (
    hash       BLOB PRIMARY KEY,
    user_code  TEXT NOT NULL UNIQUE,
    client_id  TEXT NOT NULL,
    scopes     TEXT NOT NULL,
    expires_at INTEGER NOT NULL,
    polled_at  INTEGER,
    account    BLOB REFERENCES accounts (id) ON DELETE CASCADE,
    auth_time  INTEGER,
    denied     INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS signing_keys (
    id         TEXT PRIMARY KEY,
    sealed     BLOB NOT NULL,
    created_at INTEGER NOT NULL
);
`

// Migrate makes the store's tables in db and records its schema version
// under the signin key. It is idempotent: a database that already has the
// tables is unchanged.
func Migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS signin_schema (
		name    TEXT PRIMARY KEY,
		version INTEGER NOT NULL
	)`); err != nil {
		return fmt.Errorf("sqlitestore: the schema version table: %w", err)
	}
	var have int
	err := db.QueryRowContext(ctx, `SELECT version FROM signin_schema WHERE name = 'signin'`).Scan(&have)
	if errors.Is(err, sql.ErrNoRows) {
		have, err = 0, nil
	}
	if err != nil {
		return err
	}
	if have > SchemaVersion {
		return fmt.Errorf("sqlitestore: the database's sign-in schema is version %d, newer than this program's %d", have, SchemaVersion)
	}
	if have == SchemaVersion {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("sqlitestore: the migrations: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO signin_schema (name, version) VALUES ('signin', ?)
		ON CONFLICT (name) DO UPDATE SET version = excluded.version`, SchemaVersion); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// Migrate makes the store's tables in its database and records its schema
// version.
func (s Storage) Migrate(ctx context.Context) error { return Migrate(ctx, s.DB) }
