package pgstore

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// SchemaVersion is the newest schema this package knows. A database with a
// newer one is refused (storage.newer_schema). Version 2 lets the embedder
// declare the roles: accounts.role has no list of its own, and accounts
// keep the subject they were imported with, until the first credential
// they are given (import_pending).
const SchemaVersion = 2

// migrateLockKey serializes the migrations of one database between servers.
const migrateLockKey int64 = 0x7369676e696e6d67 // "signinmg"

// ddl is the store's tables, as the embedder's database has them: the same
// names and columns as the sign-in tables an earlier embedder made, so its
// database migrates as a no-op (storage.own_tables). users is the embedder's
// record of a person; one that already has the table keeps it, with its own
// columns. {schema} is the schema's (quoted) name.
const ddl = `
CREATE TABLE IF NOT EXISTS {schema}.users (
    id         uuid PRIMARY KEY,
    principal  text NOT NULL UNIQUE,
    name       text NOT NULL,
    email      text,
    disabled   boolean NOT NULL DEFAULT false,
    created_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS {schema}.accounts (
    id uuid PRIMARY KEY REFERENCES {schema}.users(id) ON DELETE CASCADE,
    login text UNIQUE,
    role text NOT NULL,
    active boolean NOT NULL DEFAULT false,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    last_sign_in timestamp with time zone,
    failures integer NOT NULL DEFAULT 0,
    locked_until timestamp with time zone,
    subject text,
    import_pending boolean NOT NULL DEFAULT false
);

CREATE TABLE IF NOT EXISTS {schema}.passwords (
    account uuid PRIMARY KEY REFERENCES {schema}.accounts(id) ON DELETE CASCADE,
    hash text NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    last_used timestamp with time zone
);

CREATE TABLE IF NOT EXISTS {schema}.passkeys (
    id bytea PRIMARY KEY,
    account uuid NOT NULL REFERENCES {schema}.accounts(id) ON DELETE CASCADE,
    name text NOT NULL,
    credential jsonb NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    last_used timestamp with time zone
);
CREATE INDEX IF NOT EXISTS passkeys_account ON {schema}.passkeys (account);

CREATE TABLE IF NOT EXISTS {schema}.invites (
    hash bytea PRIMARY KEY,
    account uuid NOT NULL REFERENCES {schema}.accounts(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('invite', 'reset', 'credential')),
    created_by text NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    expires_at timestamp with time zone NOT NULL,
    first_admin boolean NOT NULL DEFAULT false
);
CREATE INDEX IF NOT EXISTS invites_account ON {schema}.invites (account);

CREATE TABLE IF NOT EXISTS {schema}.signin_sessions (
    hash bytea PRIMARY KEY,
    account uuid NOT NULL REFERENCES {schema}.accounts(id) ON DELETE CASCADE,
    created_at timestamp with time zone NOT NULL,
    seen_at timestamp with time zone NOT NULL,
    expires_at timestamp with time zone NOT NULL
);
CREATE INDEX IF NOT EXISTS signin_sessions_account ON {schema}.signin_sessions (account);

CREATE TABLE IF NOT EXISTS {schema}.auth_requests (
    id uuid PRIMARY KEY,
    request jsonb NOT NULL,
    account uuid REFERENCES {schema}.accounts(id) ON DELETE CASCADE,
    auth_time timestamp with time zone,
    amr text[] NOT NULL DEFAULT '{}',
    code_hash bytea UNIQUE,
    expires_at timestamp with time zone NOT NULL
);

CREATE TABLE IF NOT EXISTS {schema}.refresh_tokens (
    hash bytea PRIMARY KEY,
    family uuid NOT NULL,
    account uuid NOT NULL REFERENCES {schema}.accounts(id) ON DELETE CASCADE,
    client_id text NOT NULL,
    scopes text[] NOT NULL,
    amr text[] NOT NULL DEFAULT '{}',
    auth_time timestamp with time zone NOT NULL,
    created_at timestamp with time zone NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    replaced_at timestamp with time zone
);
CREATE INDEX IF NOT EXISTS refresh_tokens_family ON {schema}.refresh_tokens (family);
CREATE INDEX IF NOT EXISTS refresh_tokens_account ON {schema}.refresh_tokens (account);

CREATE TABLE IF NOT EXISTS {schema}.device_codes (
    hash bytea PRIMARY KEY,
    user_code text NOT NULL UNIQUE,
    client_id text NOT NULL,
    scopes text[] NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    polled_at timestamp with time zone,
    account uuid REFERENCES {schema}.accounts(id) ON DELETE CASCADE,
    auth_time timestamp with time zone,
    denied boolean NOT NULL DEFAULT false
);

CREATE TABLE IF NOT EXISTS {schema}.signing_keys (
    id text PRIMARY KEY,
    sealed bytea NOT NULL,
    created_at timestamp with time zone NOT NULL
);
`

// Migrate makes the store's tables in the schema and records its version
// under the signin key. It is idempotent: a database that already has the
// tables is unchanged, and one with the tables of version 1 gets the
// changes of version 2 with its rows kept.
func (s Storage) Migrate(ctx context.Context) error {
	conn, err := s.Pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", migrateLockKey); err != nil {
		return err
	}
	defer func() {
		_, _ = conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", migrateLockKey)
	}()
	if _, err := conn.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{s.schema()}.Sanitize()); err != nil {
		return err
	}
	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS `+s.tbl("signin_schema")+` (
		name    text PRIMARY KEY,
		version integer NOT NULL)`); err != nil {
		return fmt.Errorf("pgstore: the schema version table: %w", err)
	}
	var have int
	err = conn.QueryRow(ctx, `SELECT version FROM `+s.tbl("signin_schema")+` WHERE name = 'signin'`).Scan(&have)
	if errors.Is(err, pgx.ErrNoRows) {
		have, err = 0, nil
	}
	if err != nil {
		return err
	}
	if have > SchemaVersion {
		return fmt.Errorf("pgstore: the database's sign-in schema is version %d, newer than this program's %d", have, SchemaVersion)
	}
	if have == SchemaVersion {
		return nil
	}
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, strings.ReplaceAll(ddl, "{schema}", pgx.Identifier{s.schema()}.Sanitize())); err != nil {
			return fmt.Errorf("pgstore: the migrations: %w", err)
		}
		if err := s.upgrade(ctx, tx); err != nil {
			return fmt.Errorf("pgstore: the migrations: %w", err)
		}
		_, err := tx.Exec(ctx, `INSERT INTO `+s.tbl("signin_schema")+` (name, version) VALUES ('signin', $1)
			ON CONFLICT (name) DO UPDATE SET version = excluded.version`, SchemaVersion)
		return err
	})
}

// upgrade changes the tables of version 1 to version 2: accounts lose the
// CHECK on their role, which the embedder declares, and get the subject and import_pending,
// and invites get first_admin. Each step does nothing to a table that has
// it done already.
func (s Storage) upgrade(ctx context.Context, tx pgx.Tx) error {
	rows, err := tx.Query(ctx, `SELECT conname FROM pg_constraint WHERE conrelid = $1::regclass AND contype = 'c' AND pg_get_constraintdef(oid) LIKE '%role%'`, s.tbl("accounts"))
	if err != nil {
		return err
	}
	checks, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, c := range checks {
		if _, err := tx.Exec(ctx, `ALTER TABLE `+s.tbl("accounts")+` DROP CONSTRAINT `+pgx.Identifier{c}.Sanitize()); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `ALTER TABLE `+s.tbl("accounts")+` ADD COLUMN IF NOT EXISTS subject text`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `ALTER TABLE `+s.tbl("accounts")+` ADD COLUMN IF NOT EXISTS import_pending boolean NOT NULL DEFAULT false`); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `ALTER TABLE `+s.tbl("invites")+` ADD COLUMN IF NOT EXISTS first_admin boolean NOT NULL DEFAULT false`)
	return err
}
