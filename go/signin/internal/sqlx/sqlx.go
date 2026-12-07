// Package sqlx carries a SQLite transaction on the context, so code that
// runs inside a write queries through it.
//
// The store wants one writer: *sql.DB with SetMaxOpenConns(1), opened with
// _txlock=immediate, so every Begin starts BEGIN IMMEDIATE
// (storage.backend.one_writer).
package sqlx

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

// Querier is what a *sql.DB and a *sql.Tx have in common.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

var (
	_ Querier = (*sql.DB)(nil)
	_ Querier = (*sql.Tx)(nil)
)

type key struct{}

type open struct {
	db *sql.DB
	tx *sql.Tx
}

// On is the transaction of db that ctx carries, or else db.
func On(ctx context.Context, db *sql.DB) Querier {
	if o, ok := ctx.Value(key{}).(open); ok && o.db == db && o.tx != nil {
		return o.tx
	}
	return db
}

// Begin runs f in a transaction of db and commits when f returns nil. f's
// context carries the transaction.
func Begin(ctx context.Context, db *sql.DB, f func(ctx context.Context, tx *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := f(context.WithValue(ctx, key{}, open{db: db, tx: tx}), tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// IsUnique reports whether err is a UNIQUE constraint failure.
func IsUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// Now is the current time in Unix microseconds, the database's unit
// (storage.backend.times_to_the_microsecond).
func Now() int64 { return time.Now().UTC().UnixMicro() }

// Micros is a time in the database's unit.
func Micros(t time.Time) int64 { return t.UTC().UnixMicro() }

// At is a time kept in the database.
func At(n int64) time.Time { return time.UnixMicro(n).UTC() }

// AtP is an optional time kept in the database.
func AtP(n sql.NullInt64) *time.Time {
	if !n.Valid {
		return nil
	}
	t := At(n.Int64)
	return &t
}

// Bool is a boolean as SQLite keeps it.
func Bool(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// IDOf reads a 16-byte id.
func IDOf(b []byte) [16]byte {
	var id [16]byte
	copy(id[:], b)
	return id
}
