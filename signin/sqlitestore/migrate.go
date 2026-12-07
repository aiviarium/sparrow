package sqlitestore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// SchemaVersion is the newest schema this package knows. A database with a
// newer one is refused (storage.newer_schema). Version 2 lets the embedder
// declare the roles: accounts.role has no list of its own, and accounts
// keep the subject they were imported with, until the first credential
// they are given (import_pending).
const SchemaVersion = 2

// accountsDef is the accounts table's columns, which a migration of
// version 1 makes again.
const accountsDef = `(
    id           BLOB PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    login        TEXT UNIQUE,
    role         TEXT NOT NULL,
    active       INTEGER NOT NULL DEFAULT 0,
    created_at   INTEGER NOT NULL,
    last_sign_in INTEGER,
    failures     INTEGER NOT NULL DEFAULT 0,
    locked_until INTEGER,
    subject      TEXT,
    import_pending INTEGER NOT NULL DEFAULT 0
)`

// schema is the store's tables, as the embedder's database has them: the
// same names and columns as the sign-in tables an earlier embedder made, so
// its database migrates as a no-op (storage.own_tables). users is the
// embedder's record of a person; one that already has the table keeps it,
// with its own columns.
const schema = `
CREATE TABLE IF NOT EXISTS users (
    id         BLOB PRIMARY KEY,
    principal  TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    email      TEXT,
    disabled   INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS accounts ` + accountsDef + `;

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
    expires_at INTEGER NOT NULL,
    first_admin INTEGER NOT NULL DEFAULT 0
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
// tables is unchanged, and one with the tables of version 1 gets the
// changes of version 2 with its rows kept.
func Migrate(ctx context.Context, db *sql.DB) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS signin_schema (
		name    TEXT PRIMARY KEY,
		version INTEGER NOT NULL
	)`); err != nil {
		return fmt.Errorf("sqlitestore: the schema version table: %w", err)
	}
	var have int
	err = conn.QueryRowContext(ctx, `SELECT version FROM signin_schema WHERE name = 'signin'`).Scan(&have)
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
	// SQLite changes a CHECK only by making the table again, and the
	// tables that refer to it must not follow it to the grave: foreign
	// keys are off while that goes on, which no transaction may change.
	var def sql.NullString
	if err := conn.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'accounts'`).Scan(&def); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	rebuild := strings.Contains(strings.ToUpper(def.String), "CHECK")
	if rebuild {
		var on int
		if err := conn.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&on); err != nil {
			return err
		}
		if on != 0 {
			if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
				return err
			}
			defer func() { _, _ = conn.ExecContext(context.WithoutCancel(ctx), `PRAGMA foreign_keys = ON`) }()
		}
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := upgrade(ctx, tx, rebuild); err != nil {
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

// upgrade makes the tables that are missing, and changes those of version
// 1: accounts, which rebuild says has its role's CHECK, and invites.
func upgrade(ctx context.Context, tx *sql.Tx, rebuild bool) error {
	if rebuild {
		// The steps SQLite documents for changing a table: make the new one
		// under another name, copy the rows, drop the old one and rename the
		// new. Renaming the old one first would move the tables that refer
		// to it along.
		for _, q := range []string{
			`CREATE TABLE accounts_v2 ` + accountsDef,
			`INSERT INTO accounts_v2 (id, login, role, active, created_at, last_sign_in, failures, locked_until)
				SELECT id, login, role, active, created_at, last_sign_in, failures, locked_until FROM accounts`,
			`DROP TABLE accounts`,
			`ALTER TABLE accounts_v2 RENAME TO accounts`,
		} {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
	}
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	for _, c := range []struct{ table, column, def string }{
		{"accounts", "subject", "TEXT"},
		{"accounts", "import_pending", "INTEGER NOT NULL DEFAULT 0"},
		{"invites", "first_admin", "INTEGER NOT NULL DEFAULT 0"},
	} {
		var has bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pragma_table_info(?) WHERE name = ?)`, c.table, c.column).Scan(&has); err != nil {
			return err
		}
		if !has {
			if _, err := tx.ExecContext(ctx, fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, c.table, c.column, c.def)); err != nil {
				return err
			}
		}
	}
	return nil
}

// Migrate makes the store's tables in its database and records its schema
// version.
func (s Storage) Migrate(ctx context.Context) error { return Migrate(ctx, s.DB) }
