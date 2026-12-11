// Package sqlitestore is signin.Storage on SQLite: the accounts, their
// credentials, sessions, authorization requests, refresh tokens, device
// codes and signing keys in the embedder's database. It mirrors pgstore.
package sqlitestore

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/aiviarium/sparrow/signin"
	"github.com/aiviarium/sparrow/signin/internal/ids"
	"github.com/aiviarium/sparrow/signin/internal/sqlx"
)

// Storage keeps the sign-in's state in DB.
type Storage struct{ DB *sql.DB }

var _ signin.Storage = Storage{}

const accountCols = `a.id, u.name, coalesce(a.login, ''), coalesce(u.email, ''), a.role, a.active, u.disabled, a.created_at,
	a.last_sign_in, a.failures, a.locked_until, coalesce(a.subject, '')`

type scanner interface{ Scan(...any) error }

func (s Storage) q(ctx context.Context) sqlx.Querier { return sqlx.On(ctx, s.DB) }

func isUnique(err error) bool { return sqlx.IsUnique(err) }

func scanAccount(row scanner) (signin.Account, error) {
	var a signin.Account
	var id []byte
	var role string
	var active, disabled int64
	var created int64
	var last, locked sql.NullInt64
	err := row.Scan(&id, &a.Name, &a.Login, &a.Email, &role, &active, &disabled, &created, &last, &a.Failures, &locked, &a.ImportedSubject)
	if errors.Is(err, sql.ErrNoRows) {
		return a, signin.ErrNotFound
	}
	if err != nil {
		return a, err
	}
	a.ID, a.Role, a.Active, a.Disabled = sqlx.IDOf(id), signin.Role(role), active != 0, disabled != 0
	a.CreatedAt, a.LastSignIn, a.LockedUntil = sqlx.At(created), sqlx.AtP(last), sqlx.AtP(locked)
	return a, nil
}

func (s Storage) account(ctx context.Context, q sqlx.Querier, id [16]byte) (signin.Account, error) {
	if q == nil {
		q = s.q(ctx)
	}
	return scanAccount(q.QueryRowContext(ctx, `SELECT `+accountCols+` FROM accounts a JOIN users u ON u.id = a.id WHERE a.id = ?`, id[:]))
}

// Account returns an account by id.
func (s Storage) Account(ctx context.Context, id [16]byte) (signin.Account, error) {
	return s.account(ctx, nil, id)
}

// AccountByLogin returns an active account by its login or e-mail address,
// with its password hash ("" without one).
func (s Storage) AccountByLogin(ctx context.Context, login string) (signin.Account, string, error) {
	login = strings.ToLower(strings.TrimSpace(login))
	var pw sql.NullString
	var a signin.Account
	var id []byte
	var role string
	var active, disabled int64
	var created int64
	var last, locked sql.NullInt64
	err := s.q(ctx).QueryRowContext(ctx, `SELECT `+accountCols+`, p.hash FROM accounts a JOIN users u ON u.id = a.id
		LEFT JOIN passwords p ON p.account = a.id
		WHERE a.active <> 0 AND u.disabled = 0 AND (a.login = ? OR lower(u.email) = ?) ORDER BY a.login = ? DESC LIMIT 1`, login, login, login).
		Scan(&id, &a.Name, &a.Login, &a.Email, &role, &active, &disabled, &created, &last, &a.Failures, &locked, &a.ImportedSubject, &pw)
	if errors.Is(err, sql.ErrNoRows) {
		return a, "", signin.ErrNotFound
	}
	if err != nil {
		return a, "", err
	}
	a.ID, a.Role, a.Active, a.Disabled = sqlx.IDOf(id), signin.Role(role), active != 0, disabled != 0
	a.CreatedAt, a.LastSignIn, a.LockedUntil = sqlx.At(created), sqlx.AtP(last), sqlx.AtP(locked)
	return a, pw.String, nil
}

// CreateInvite keeps an invite. An invite makes its account, inactive,
// with its user record, unless it names an account that was never set
// up, whose earlier invite it replaces; a reset ends the account's
// sessions and refresh tokens.
func (s Storage) CreateInvite(ctx context.Context, n signin.NewInvite) (signin.Account, error) {
	var out signin.Account
	err := sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		id := n.Account
		now := sqlx.Now()
		if n.Kind == signin.KindInvite && id != [16]byte{} {
			// The invite of an account that was never set up replaces its earlier one.
			if _, err := s.account(ctx, tx, id); err != nil {
				return err
			}
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM invites WHERE account = ? AND first_admin <> 0)`, id[:]).Scan(&n.First); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM invites WHERE account = ? AND kind = ?`, id[:], string(n.Kind)); err != nil {
				return err
			}
		} else if n.Kind == signin.KindInvite {
			if n.First {
				if err := endFirstAdministrator(ctx, tx, n.Role); err != nil {
					return err
				}
			}
			id = ids.New()
			name := n.Name
			if name == "" {
				name = "Invited person"
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO users (id, principal, name, email, created_at) VALUES (?, ?, ?, nullif(?, ''), ?)`,
				id[:], n.Principal(id), name, n.Email, now); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO accounts (id, role, created_at) VALUES (?, ?, ?)`, id[:], string(n.Role), now); err != nil {
				return err
			}
		} else {
			if _, err := s.account(ctx, tx, id); err != nil {
				return err
			}
			if n.Kind == signin.KindReset {
				if err := endSessions(ctx, tx, id); err != nil {
					return err
				}
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM invites WHERE account = ? AND kind = ?`, id[:], string(n.Kind)); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO invites (hash, account, kind, created_by, created_at, expires_at, first_admin) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			n.Hash, id[:], string(n.Kind), n.By, now, sqlx.Micros(n.Expires), sqlx.Bool(n.First)); err != nil {
			return err
		}
		var err error
		out, err = s.account(ctx, tx, id)
		return err
	})
	return out, err
}

// endFirstAdministrator refuses, with signin.ErrPrecondition, while an
// account of the role admin is active, and ends the earlier first
// administrator's invites, each with its account.
func endFirstAdministrator(ctx context.Context, tx *sql.Tx, admin signin.Role) error {
	var active bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM accounts a JOIN users u ON u.id = a.id
		WHERE a.role = ? AND a.active <> 0 AND u.disabled = 0)`, string(admin)).Scan(&active); err != nil {
		return err
	}
	if active {
		return fmt.Errorf("an administrator is active; the first administrator's invite is for when none is: %w", signin.ErrPrecondition)
	}
	rows, err := tx.QueryContext(ctx, `SELECT account FROM invites WHERE first_admin <> 0`)
	if err != nil {
		return err
	}
	var earlier [][16]byte
	for rows.Next() {
		var b []byte
		if err := rows.Scan(&b); err != nil {
			rows.Close()
			return err
		}
		earlier = append(earlier, sqlx.IDOf(b))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range earlier {
		if err := drop(ctx, tx, id); err != nil {
			return err
		}
	}
	return nil
}

// ImportAccount keeps an account made at another issuer, inactive and
// without a credential, with a reset invite that sets its first one.
func (s Storage) ImportAccount(ctx context.Context, n signin.NewImport) (signin.Account, error) {
	var out signin.Account
	err := sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		var taken bool
		// A removed account keeps its user record, so its subject stays taken.
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = ? OR principal = ?)`, n.ID[:], n.Principal).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return signin.ErrSubjectTaken
		}
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM accounts WHERE login = ?)`, n.Login).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return fmt.Errorf("the login %q is taken: %w", n.Login, signin.ErrTaken)
		}
		now := sqlx.Now()
		if _, err := tx.ExecContext(ctx, `INSERT INTO users (id, principal, name, email, created_at) VALUES (?, ?, ?, nullif(?, ''), ?)`,
			n.ID[:], n.Principal, n.Name, n.Email, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO accounts (id, login, role, subject, import_pending, created_at) VALUES (?, ?, ?, nullif(?, ''), 1, ?)`,
			n.ID[:], n.Login, string(n.Role), n.ImportedSubject, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO invites (hash, account, kind, created_by, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?)`,
			n.Hash, n.ID[:], string(signin.KindReset), n.By, now, sqlx.Micros(n.Expires)); err != nil {
			return err
		}
		var err error
		out, err = s.account(ctx, tx, n.ID)
		return err
	})
	if isUnique(err) {
		err = fmt.Errorf("%v: %w", err, signin.ErrTaken)
	}
	return out, err
}

// Invite returns the kind and account of an invite that has not expired.
func (s Storage) Invite(ctx context.Context, h []byte, now time.Time) (signin.InviteKind, signin.Account, error) {
	var kind string
	var id []byte
	err := s.q(ctx).QueryRowContext(ctx, `SELECT kind, account FROM invites WHERE hash = ? AND expires_at > ?`, h, sqlx.Micros(now)).Scan(&kind, &id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", signin.Account{}, signin.ErrNotFound
	}
	if err != nil {
		return "", signin.Account{}, err
	}
	a, err := s.Account(ctx, sqlx.IDOf(id))
	return signin.InviteKind(kind), a, err
}

func endSessions(ctx context.Context, tx *sql.Tx, id [16]byte) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM signin_sessions WHERE account = ?`, id[:]); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE account = ?`, id[:])
	return err
}

// Redeem uses an invite once.
func (s Storage) Redeem(ctx context.Context, h []byte, now time.Time, r signin.Redemption) (signin.InviteKind, signin.Account, error) {
	var kind string
	var out signin.Account
	err := sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		var idb []byte
		err := tx.QueryRowContext(ctx, `DELETE FROM invites WHERE hash = ? AND expires_at > ? RETURNING kind, account`, h, sqlx.Micros(now)).Scan(&kind, &idb)
		if errors.Is(err, sql.ErrNoRows) {
			return signin.ErrNotFound
		}
		if err != nil {
			return err
		}
		id := sqlx.IDOf(idb)
		var first bool
		switch signin.InviteKind(kind) {
		case signin.KindInvite:
			if _, err := tx.ExecContext(ctx, `UPDATE users SET name = ? WHERE id = ?`, r.Name, id[:]); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE accounts SET login = ?, active = 1 WHERE id = ?`, r.Login, id[:]); err != nil {
				if isUnique(err) {
					return signin.ErrTaken
				}
				return err
			}
		case signin.KindReset:
			// Only an imported account that has had no credential and that an
			// administrator has not deactivated is activated by its first one.
			if err := tx.QueryRowContext(ctx, `SELECT import_pending <> 0 AND NOT EXISTS (SELECT 1 FROM passwords WHERE account = a.id)
				AND NOT EXISTS (SELECT 1 FROM passkeys WHERE account = a.id) FROM accounts a WHERE a.id = ?`, id[:]).Scan(&first); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM passkeys WHERE account = ?`, id[:]); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM passwords WHERE account = ?`, id[:]); err != nil {
				return err
			}
		}
		if r.Passkey != nil {
			if err := addPasskey(ctx, tx, id, *r.Passkey, now); err != nil {
				return err
			}
		} else if _, err := tx.ExecContext(ctx, `INSERT INTO passwords (account, hash, created_at) VALUES (?, ?, ?)
			ON CONFLICT (account) DO UPDATE SET hash = excluded.hash, created_at = excluded.created_at, last_used = NULL`, id[:], r.PasswordHash, sqlx.Micros(now)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE accounts SET failures = 0, locked_until = NULL, active = active OR ?, import_pending = 0 WHERE id = ?`, sqlx.Bool(first), id[:]); err != nil {
			return err
		}
		out, err = s.account(ctx, tx, id)
		return err
	})
	return signin.InviteKind(kind), out, err
}

// SetFailures records failed passwords and the pause they cause.
func (s Storage) SetFailures(ctx context.Context, id [16]byte, failures int, until *time.Time) error {
	var locked any
	if until != nil {
		locked = sqlx.Micros(*until)
	}
	_, err := s.q(ctx).ExecContext(ctx, `UPDATE accounts SET failures = ?, locked_until = ? WHERE id = ?`, failures, locked, id[:])
	return err
}

// SignedIn clears the failures and records the sign-in.
func (s Storage) SignedIn(ctx context.Context, id [16]byte, now time.Time) error {
	_, err := s.q(ctx).ExecContext(ctx, `UPDATE accounts SET failures = 0, locked_until = NULL, last_sign_in = ? WHERE id = ?`, sqlx.Micros(now), id[:])
	if err != nil {
		return err
	}
	_, err = s.q(ctx).ExecContext(ctx, `UPDATE passwords SET last_used = ? WHERE account = ?`, sqlx.Micros(now), id[:])
	return err
}

// CreateSession keeps a browser session.
func (s Storage) CreateSession(ctx context.Context, h []byte, account [16]byte, now, expires time.Time) error {
	_, err := s.q(ctx).ExecContext(ctx, `INSERT INTO signin_sessions (hash, account, created_at, seen_at, expires_at) VALUES (?, ?, ?, ?, ?)`,
		h, account[:], sqlx.Micros(now), sqlx.Micros(now), sqlx.Micros(expires))
	return err
}

// Session returns the account of a session that is neither expired nor
// idle for longer than idle, and marks it seen.
func (s Storage) Session(ctx context.Context, h []byte, now time.Time, idle time.Duration) (signin.Account, error) {
	var idb []byte
	err := sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `SELECT s.account FROM signin_sessions s
			WHERE s.hash = ? AND s.expires_at > ? AND s.seen_at > ?
			  AND s.account IN (SELECT a.id FROM accounts a JOIN users u ON u.id = a.id WHERE a.active <> 0 AND u.disabled = 0)`,
			h, sqlx.Micros(now), sqlx.Micros(now.Add(-idle))).Scan(&idb)
		if errors.Is(err, sql.ErrNoRows) {
			return signin.ErrNotFound
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE signin_sessions SET seen_at = ? WHERE hash = ?`, sqlx.Micros(now), h)
		return err
	})
	if err != nil {
		return signin.Account{}, err
	}
	return s.Account(ctx, sqlx.IDOf(idb))
}

// DeleteSession ends a browser session.
func (s Storage) DeleteSession(ctx context.Context, h []byte) error {
	_, err := s.q(ctx).ExecContext(ctx, `DELETE FROM signin_sessions WHERE hash = ?`, h)
	return err
}

// SaveAuthRequest keeps an authorization request.
func (s Storage) SaveAuthRequest(ctx context.Context, id [16]byte, request []byte, expires time.Time) error {
	_, err := s.q(ctx).ExecContext(ctx, `INSERT INTO auth_requests (id, request, expires_at) VALUES (?, ?, ?)`, id[:], string(request), sqlx.Micros(expires))
	return err
}

func (s Storage) authRequest(ctx context.Context, where string, arg any, now time.Time) (signin.AuthRecord, error) {
	var r signin.AuthRecord
	var idb, account []byte
	var request, amr string
	var authTime sql.NullInt64
	err := s.q(ctx).QueryRowContext(ctx, `SELECT id, request, account, auth_time, amr FROM auth_requests WHERE `+where+` AND expires_at > ?`, arg, sqlx.Micros(now)).
		Scan(&idb, &request, &account, &authTime, &amr)
	if errors.Is(err, sql.ErrNoRows) {
		return r, signin.ErrNotFound
	}
	if err != nil {
		return r, err
	}
	r.ID, r.Request, r.AuthTime = sqlx.IDOf(idb), []byte(request), sqlx.AtP(authTime)
	if account != nil {
		a := sqlx.IDOf(account)
		r.Account = &a
	}
	_ = json.Unmarshal([]byte(amr), &r.AMR)
	if r.AMR == nil {
		r.AMR = []string{}
	}
	return r, nil
}

// AuthRequest returns an authorization request by id.
func (s Storage) AuthRequest(ctx context.Context, id [16]byte, now time.Time) (signin.AuthRecord, error) {
	return s.authRequest(ctx, "id = ?", id[:], now)
}

// AuthRequestByCode returns an authorization request by its code's hash.
func (s Storage) AuthRequestByCode(ctx context.Context, codeHash []byte, now time.Time) (signin.AuthRecord, error) {
	return s.authRequest(ctx, "code_hash = ?", codeHash, now)
}

// SetAuthCode gives a finished authorization request its code.
func (s Storage) SetAuthCode(ctx context.Context, id [16]byte, codeHash []byte) error {
	t, err := s.q(ctx).ExecContext(ctx, `UPDATE auth_requests SET code_hash = ? WHERE id = ? AND account IS NOT NULL`, codeHash, id[:])
	return one(t, err)
}

// CompleteAuthRequest records who signed in for an authorization request.
func (s Storage) CompleteAuthRequest(ctx context.Context, id, account [16]byte, authTime time.Time, amr []string) error {
	t, err := s.q(ctx).ExecContext(ctx, `UPDATE auth_requests SET account = ?, auth_time = ?, amr = ? WHERE id = ?`,
		account[:], sqlx.Micros(authTime), arrayOf(amr), id[:])
	return one(t, err)
}

// DeleteAuthRequest drops an authorization request.
func (s Storage) DeleteAuthRequest(ctx context.Context, id [16]byte) error {
	_, err := s.q(ctx).ExecContext(ctx, `DELETE FROM auth_requests WHERE id = ?`, id[:])
	return err
}

func one(t sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, _ := t.RowsAffected()
	if n == 0 {
		return signin.ErrNotFound
	}
	return nil
}

func arrayOf(ss []string) string {
	if ss == nil {
		ss = []string{}
	}
	b, _ := json.Marshal(ss)
	return string(b)
}

// CreateRefresh keeps a new refresh token. With old set it replaces that
// one; a second use revokes the whole family and answers signin.ErrReused.
func (s Storage) CreateRefresh(ctx context.Context, t signin.RefreshToken, old []byte) error {
	reused := false
	err := sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		if old != nil {
			tag, err := tx.ExecContext(ctx, `UPDATE refresh_tokens SET replaced_at = ? WHERE hash = ? AND replaced_at IS NULL`,
				sqlx.Micros(t.CreatedAt), old)
			if err != nil {
				return err
			}
			if n, _ := tag.RowsAffected(); n == 0 {
				reused = true
				return nil
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO refresh_tokens (hash, family, account, client_id, scopes, amr, auth_time, created_at, expires_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, t.Hash, t.Family[:], t.Account[:], t.ClientID, arrayOf(t.Scopes), arrayOf(t.AMR),
			sqlx.Micros(t.AuthTime), sqlx.Micros(t.CreatedAt), sqlx.Micros(t.Expires))
		return err
	})
	if err == nil && reused {
		return s.revokeReused(ctx, t.Family)
	}
	return err
}

func (s Storage) revokeReused(ctx context.Context, family [16]byte) error {
	if err := s.RevokeFamily(ctx, family); err != nil {
		return err
	}
	return signin.ErrReused
}

// Refresh returns a refresh token that has not expired and whose account
// is active. One that was replaced revokes its family: signin.ErrReused.
func (s Storage) Refresh(ctx context.Context, h []byte, now time.Time) (signin.RefreshToken, error) {
	t := signin.RefreshToken{Hash: h}
	var family, account []byte
	var scopes, amr string
	var authTime, created, expires int64
	var replaced sql.NullInt64
	err := s.q(ctx).QueryRowContext(ctx, `SELECT r.family, r.account, r.client_id, r.scopes, r.amr, r.auth_time, r.created_at, r.expires_at, r.replaced_at
		FROM refresh_tokens r JOIN accounts a ON a.id = r.account JOIN users u ON u.id = a.id
		WHERE r.hash = ? AND r.expires_at > ? AND a.active <> 0 AND u.disabled = 0`, t.Hash, sqlx.Micros(now)).
		Scan(&family, &account, &t.ClientID, &scopes, &amr, &authTime, &created, &expires, &replaced)
	if errors.Is(err, sql.ErrNoRows) {
		return t, signin.ErrNotFound
	}
	if err != nil {
		return t, err
	}
	t.Family, t.Account = sqlx.IDOf(family), sqlx.IDOf(account)
	_ = json.Unmarshal([]byte(scopes), &t.Scopes)
	_ = json.Unmarshal([]byte(amr), &t.AMR)
	t.AuthTime, t.CreatedAt, t.Expires = sqlx.At(authTime), sqlx.At(created), sqlx.At(expires)
	if t.Scopes == nil {
		t.Scopes = []string{}
	}
	if t.AMR == nil {
		t.AMR = []string{}
	}
	if replaced.Valid {
		return t, s.revokeReused(ctx, t.Family)
	}
	return t, nil
}

// RevokeFamily drops every refresh token of one sign-in.
func (s Storage) RevokeFamily(ctx context.Context, family [16]byte) error {
	_, err := s.q(ctx).ExecContext(ctx, `DELETE FROM refresh_tokens WHERE family = ?`, family[:])
	return err
}

// RevokeRefresh drops the family of the refresh token whose hash is h, if
// it was issued to client.
func (s Storage) RevokeRefresh(ctx context.Context, h []byte, client string) error {
	_, err := s.q(ctx).ExecContext(ctx, `DELETE FROM refresh_tokens WHERE family = (SELECT family FROM refresh_tokens WHERE hash = ? AND client_id = ?)`, h, client)
	return err
}

// RevokeAccount drops an account's refresh tokens of one client.
func (s Storage) RevokeAccount(ctx context.Context, account [16]byte, client string) error {
	_, err := s.q(ctx).ExecContext(ctx, `DELETE FROM refresh_tokens WHERE account = ? AND client_id = ?`, account[:], client)
	return err
}

// SaveDevice keeps a signin.Device authorization.
func (s Storage) SaveDevice(ctx context.Context, client string, deviceHash []byte, userCode string, expires time.Time, scopes []string) error {
	_, err := s.q(ctx).ExecContext(ctx, `INSERT INTO device_codes (hash, user_code, client_id, scopes, expires_at) VALUES (?, ?, ?, ?, ?)`,
		deviceHash, userCode, client, arrayOf(scopes), sqlx.Micros(expires))
	if isUnique(err) {
		return signin.ErrTaken
	}
	return err
}

// PollDevice returns a device authorization by its code and marks it polled.
func (s Storage) PollDevice(ctx context.Context, client string, deviceHash []byte, now time.Time, interval time.Duration) (signin.Device, error) {
	var d signin.Device
	err := sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		var account []byte
		var auth, polled sql.NullInt64
		var scopes string
		var expires int64
		var denied int64
		err := tx.QueryRowContext(ctx, `SELECT client_id, scopes, expires_at, account, auth_time, denied, polled_at FROM device_codes
			WHERE hash = ? AND client_id = ?`, deviceHash, client).Scan(&d.ClientID, &scopes, &expires, &account, &auth, &denied, &polled)
		if errors.Is(err, sql.ErrNoRows) {
			return signin.ErrNotFound
		}
		if err != nil {
			return err
		}
		_ = json.Unmarshal([]byte(scopes), &d.Scopes)
		if d.Scopes == nil {
			d.Scopes = []string{}
		}
		d.Expires, d.Denied = sqlx.At(expires), denied != 0
		if account != nil {
			a := sqlx.IDOf(account)
			d.Account = &a
		}
		d.AuthTime = sqlx.AtP(auth)
		d.TooSoon = polled.Valid && now.Sub(sqlx.At(polled.Int64)) < interval
		_, err = tx.ExecContext(ctx, `UPDATE device_codes SET polled_at = ? WHERE hash = ?`, sqlx.Micros(now), deviceHash)
		return err
	})
	return d, err
}

// DeviceByUserCode returns a pending device authorization by its user code.
func (s Storage) DeviceByUserCode(ctx context.Context, userCode string, now time.Time) (signin.Device, error) {
	var d signin.Device
	var scopes string
	var expires int64
	err := s.q(ctx).QueryRowContext(ctx, `SELECT client_id, scopes, expires_at FROM device_codes
		WHERE user_code = ? AND expires_at > ? AND account IS NULL AND denied = 0`, userCode, sqlx.Micros(now)).Scan(&d.ClientID, &scopes, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return d, signin.ErrNotFound
	}
	if err != nil {
		return d, err
	}
	_ = json.Unmarshal([]byte(scopes), &d.Scopes)
	if d.Scopes == nil {
		d.Scopes = []string{}
	}
	d.Expires = sqlx.At(expires)
	return d, nil
}

// CompleteDevice approves or denies a pending device authorization.
func (s Storage) CompleteDevice(ctx context.Context, userCode string, account [16]byte, now time.Time, deny bool) error {
	var t sql.Result
	var err error
	if deny {
		t, err = s.q(ctx).ExecContext(ctx, `UPDATE device_codes SET denied = 1 WHERE user_code = ? AND account IS NULL AND expires_at > ?`,
			userCode, sqlx.Micros(now))
	} else {
		t, err = s.q(ctx).ExecContext(ctx, `UPDATE device_codes SET account = ?, auth_time = ? WHERE user_code = ? AND account IS NULL AND denied = 0
			AND expires_at > ?`, account[:], sqlx.Micros(now), userCode, sqlx.Micros(now))
	}
	return one(t, err)
}

// SigningKeys returns the signing keys, newest first.
func (s Storage) SigningKeys(ctx context.Context) ([]signin.SigningKey, error) {
	rows, err := s.q(ctx).QueryContext(ctx, `SELECT id, sealed, created_at FROM signing_keys ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []signin.SigningKey{}
	for rows.Next() {
		var k signin.SigningKey
		var created int64
		if err := rows.Scan(&k.ID, &k.Sealed, &created); err != nil {
			return nil, err
		}
		k.CreatedAt = sqlx.At(created)
		out = append(out, k)
	}
	return out, rows.Err()
}

// AddSigningKey keeps a new key and drops the keys older than the one
// before it whose successor came before retire.
func (s Storage) AddSigningKey(ctx context.Context, k signin.SigningKey, retire time.Time) error {
	return sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO signing_keys (id, sealed, created_at) VALUES (?, ?, ?)`, k.ID, k.Sealed, sqlx.Micros(k.CreatedAt)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM signing_keys WHERE EXISTS
			(SELECT 1 FROM signing_keys n WHERE n.created_at > signing_keys.created_at AND n.created_at < ?)`, sqlx.Micros(retire))
		return err
	})
}

// Expire drops what has expired: sessions, requests, tokens, codes and invites.
func (s Storage) Expire(ctx context.Context, now time.Time) error {
	for _, t := range []string{"signin_sessions", "auth_requests", "refresh_tokens", "device_codes", "invites"} {
		if _, err := s.q(ctx).ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s WHERE expires_at <= ?`, t), sqlx.Micros(now)); err != nil {
			return err
		}
	}
	return nil
}

// Ping checks that the database answers.
func (s Storage) Ping(ctx context.Context) error { return s.DB.PingContext(ctx) }

func addPasskey(ctx context.Context, tx *sql.Tx, account [16]byte, p signin.Passkey, now time.Time) error {
	b, err := json.Marshal(p.Credential)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO passkeys (id, account, name, credential, created_at) VALUES (?, ?, ?, ?, ?)`,
		p.ID, account[:], p.Name, string(b), sqlx.Micros(now))
	return err
}

// LoginTaken reports whether an account other than except signs in with login.
func (s Storage) LoginTaken(ctx context.Context, login string, except [16]byte) (bool, error) {
	var taken bool
	err := s.q(ctx).QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM accounts WHERE login = ? AND id <> ?)`, login, except[:]).Scan(&taken)
	return taken, err
}

// Passkeys returns an account's passkeys.
func (s Storage) Passkeys(ctx context.Context, account [16]byte) ([]signin.Passkey, error) {
	rows, err := s.q(ctx).QueryContext(ctx, `SELECT id, name, credential, created_at, last_used FROM passkeys WHERE account = ? ORDER BY created_at`, account[:])
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []signin.Passkey{}
	for rows.Next() {
		var p signin.Passkey
		var credential string
		var created int64
		var last sql.NullInt64
		if err := rows.Scan(&p.ID, &p.Name, &credential, &created, &last); err != nil {
			return nil, err
		}
		p.CreatedAt, p.LastUsed = sqlx.At(created), sqlx.AtP(last)
		if err := json.Unmarshal([]byte(credential), &p.Credential); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UsePasskey records a sign-in with a passkey.
func (s Storage) UsePasskey(ctx context.Context, account [16]byte, c webauthn.Credential, now time.Time) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		t, err := tx.ExecContext(ctx, `UPDATE passkeys SET credential = ?, last_used = ? WHERE id = ? AND account = ?`,
			string(b), sqlx.Micros(now), c.ID, account[:])
		if err := one(t, err); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE accounts SET failures = 0, locked_until = NULL, last_sign_in = ? WHERE id = ?`, sqlx.Micros(now), account[:])
		return err
	})
}

// Accounts lists accounts, oldest first: their ids are UUIDv7.
func (s Storage) Accounts(ctx context.Context, q signin.AccountQuery) ([]signin.Account, string, error) {
	limit := q.Limit
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	var after [16]byte
	if q.After != "" {
		b, err := hex.DecodeString(q.After)
		if err != nil || len(b) != 16 {
			return nil, "", fmt.Errorf("the cursor %q is not one of Accounts.list: %w", q.After, signin.ErrInvalid)
		}
		after = [16]byte(b)
	}
	query := `SELECT ` + accountCols + ` FROM accounts a JOIN users u ON u.id = a.id
		WHERE a.id > ? AND (? OR a.active <> 0)`
	args := []any{after[:], sqlx.Bool(q.IncludeInactive)}
	if text := strings.TrimSpace(q.Text); text != "" {
		pat := "%" + strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(strings.ToLower(text)) + "%"
		query += " AND (lower(u.name) LIKE ? ESCAPE '\\' OR lower(coalesce(a.login, '')) LIKE ? ESCAPE '\\' OR lower(coalesce(u.email, '')) LIKE ? ESCAPE '\\')"
		args = append(args, pat, pat, pat)
	}
	query += ` ORDER BY a.id LIMIT ?`
	args = append(args, limit+1)
	rows, err := s.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []signin.Account{}
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if len(out) <= limit {
		return out, "", nil
	}
	return out[:limit], ids.Hex(out[limit-1].ID), nil
}

// keepAdmin refuses a change that leaves no active account of the role
// admin, which administers accounts.
func keepAdmin(ctx context.Context, tx *sql.Tx, id [16]byte, admin signin.Role) error {
	rows, err := tx.QueryContext(ctx, `SELECT a.id FROM accounts a JOIN users u ON u.id = a.id
		WHERE a.role = ? AND a.active <> 0 AND u.disabled = 0`, string(admin))
	if err != nil {
		return err
	}
	var admins [][16]byte
	for rows.Next() {
		var b []byte
		if err := rows.Scan(&b); err != nil {
			rows.Close()
			return err
		}
		admins = append(admins, sqlx.IDOf(b))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(admins) == 1 && admins[0] == id {
		return fmt.Errorf("this is the last active administrator: %w", signin.ErrPrecondition)
	}
	return nil
}

func (s Storage) change(ctx context.Context, id [16]byte, f func(tx *sql.Tx, a signin.Account) error) (signin.Account, error) {
	var out signin.Account
	err := sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		a, err := s.account(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := f(tx, a); err != nil {
			return err
		}
		out, err = s.account(ctx, tx, id)
		return err
	})
	return out, err
}

// SetRole changes an account's role; the last active account of the role
// admin stays one.
func (s Storage) SetRole(ctx context.Context, id [16]byte, role, admin signin.Role) (signin.Account, error) {
	return s.change(ctx, id, func(tx *sql.Tx, a signin.Account) error {
		if role != admin {
			if err := keepAdmin(ctx, tx, id, admin); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `UPDATE accounts SET role = ? WHERE id = ?`, string(role), id[:])
		return err
	})
}

// SetActive lets an account sign in, or stops it and ends its sessions.
func (s Storage) SetActive(ctx context.Context, id [16]byte, active bool, admin signin.Role) (signin.Account, error) {
	return s.change(ctx, id, func(tx *sql.Tx, a signin.Account) error {
		if active {
			var has bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM passwords WHERE account = ?)
				OR EXISTS (SELECT 1 FROM passkeys WHERE account = ?)`, id[:], id[:]).Scan(&has); err != nil {
				return err
			}
			if !has {
				return fmt.Errorf("the account has no way to sign in yet; its invite makes one: %w", signin.ErrPrecondition)
			}
		} else {
			if err := keepAdmin(ctx, tx, id, admin); err != nil {
				return err
			}
			if err := endSessions(ctx, tx, id); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `UPDATE accounts SET active = ?, import_pending = 0 WHERE id = ?`, sqlx.Bool(active), id[:])
		return err
	})
}

// Unlock ends a pause of an account's password.
func (s Storage) Unlock(ctx context.Context, id [16]byte) (signin.Account, error) {
	return s.change(ctx, id, func(tx *sql.Tx, a signin.Account) error {
		_, err := tx.ExecContext(ctx, `UPDATE accounts SET failures = 0, locked_until = NULL WHERE id = ?`, id[:])
		return err
	})
}

// Remove deletes an account with its credentials, sessions and links, and
// disables its user record.
func (s Storage) Remove(ctx context.Context, id [16]byte, admin signin.Role) error {
	return sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		if _, err := s.account(ctx, tx, id); err != nil {
			return err
		}
		if err := keepAdmin(ctx, tx, id, admin); err != nil {
			return err
		}
		return drop(ctx, tx, id)
	})
}

// drop deletes an account with what hangs on it and disables its user
// record, which stays, so that a principal never names another person.
func drop(ctx context.Context, tx *sql.Tx, id [16]byte) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM accounts WHERE id = ?`, id[:]); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE users SET disabled = 1 WHERE id = ?`, id[:])
	return err
}

// Credentials returns an account's ways to sign in.
func (s Storage) Credentials(ctx context.Context, account [16]byte) ([]signin.Credential, error) {
	ps, err := s.Passkeys(ctx, account)
	if err != nil {
		return nil, err
	}
	out := make([]signin.Credential, 0, len(ps)+1)
	for _, p := range ps {
		out = append(out, signin.Credential{ID: base64.RawURLEncoding.EncodeToString(p.ID), Kind: "passkey", Name: p.Name, CreatedAt: p.CreatedAt, LastUsed: p.LastUsed})
	}
	c := signin.Credential{ID: signin.PasswordID, Kind: "password", Name: "Password"}
	var created int64
	var last sql.NullInt64
	err = s.q(ctx).QueryRowContext(ctx, `SELECT created_at, last_used FROM passwords WHERE account = ?`, account[:]).Scan(&created, &last)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	c.CreatedAt, c.LastUsed = sqlx.At(created), sqlx.AtP(last)
	return append(out, c), nil
}

// RemoveCredential removes one of an account's ways to sign in; the last one stays.
func (s Storage) RemoveCredential(ctx context.Context, account [16]byte, id string) error {
	return sqlx.Begin(ctx, s.DB, func(ctx context.Context, tx *sql.Tx) error {
		var found int
		if err := tx.QueryRowContext(ctx, `SELECT 1 FROM accounts WHERE id = ?`, account[:]).Scan(&found); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return signin.ErrNotFound
			}
			return err
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM passkeys WHERE account = ?) + (SELECT count(*) FROM passwords WHERE account = ?)`,
			account[:], account[:]).Scan(&n); err != nil {
			return err
		}
		var t sql.Result
		var err error
		if id == signin.PasswordID {
			t, err = tx.ExecContext(ctx, `DELETE FROM passwords WHERE account = ?`, account[:])
		} else {
			raw, derr := base64.RawURLEncoding.DecodeString(id)
			if derr != nil {
				return signin.ErrNotFound
			}
			t, err = tx.ExecContext(ctx, `DELETE FROM passkeys WHERE account = ? AND id = ?`, account[:], raw)
		}
		if err != nil {
			return err
		}
		if n, _ := t.RowsAffected(); n == 0 {
			return signin.ErrNotFound
		}
		if n <= 1 {
			return fmt.Errorf("this is the last way to sign in; add another first: %w", signin.ErrPrecondition)
		}
		return nil
	})
}
