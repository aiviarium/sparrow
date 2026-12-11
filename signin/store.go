package signin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
)

// Role is the name of one of the roles the embedder declares in
// Options.Roles. An account has exactly one.
type Role string

// Account is a person the issuer signs in. Its id is the embedder's record
// of the person's.
type Account struct {
	ID    [16]byte
	Name  string
	Login string
	Email string
	Role  Role
	// ImportedSubject is the subject an imported account had at its
	// earlier issuer. It is empty when the subject is the id's hex.
	ImportedSubject string
	Active          bool
	Disabled        bool
	CreatedAt       time.Time
	LastSignIn      *time.Time
	Failures        int
	LockedUntil     *time.Time
}

// Subject is what the tokens' sub claim says: the account's id in
// lowercase hex, or the subject it was imported with.
func (a Account) Subject() string {
	if a.ImportedSubject != "" {
		return a.ImportedSubject
	}
	return hex.EncodeToString(a.ID[:])
}

// InviteKind is what an invite lets its holder do.
type InviteKind string

const (
	// KindInvite makes the account: a name and a first credential.
	KindInvite InviteKind = "invite"
	// KindReset replaces every credential of the account with a new one.
	KindReset InviteKind = "reset"
	// KindCredential adds a credential to the account.
	KindCredential InviteKind = "credential"
)

// Errors of the storage; test with errors.Is.
var (
	ErrNotFound     = errors.New("not found")
	ErrReused       = errors.New("a refresh token was used again")
	ErrTaken        = errors.New("taken")
	ErrPrecondition = errors.New("failed precondition")
)

// ErrSubjectTaken is the ErrTaken of a subject that an account has, or
// had before it was removed.
var ErrSubjectTaken = fmt.Errorf("the subject is taken: %w", ErrTaken)

// NewInvite is an invite to make.
type NewInvite struct {
	Kind InviteKind
	// Account is the account a reset is for, or that an invite sets up
	// again; an invite without one makes a new account.
	Account   [16]byte
	Name      string
	Email     string
	Role      Role
	Principal func(id [16]byte) string
	// First makes the invite the first administrator's: an invite, whose
	// Role is the one that administers accounts. It is refused
	// (ErrPrecondition) while an account of that role is active, and
	// ends the earlier invite made so, with its account.
	First   bool
	Hash    []byte
	By      string
	Expires time.Time
}

// NewImport is an account made at another issuer, to keep with the
// invite that sets its first credential.
type NewImport struct {
	// ID is what the subject gives (ids.OfSubject). ImportedSubject is
	// the subject, empty when it is the id's hex.
	ID              [16]byte
	ImportedSubject string
	// Principal is the hub's principal of the account.
	Principal string
	Name      string
	Login     string
	Email     string
	Role      Role
	Hash      []byte
	By        string
	Expires   time.Time
}

// Redemption is what redeeming an invite sets: a password or a passkey.
type Redemption struct {
	// Name and Login are an invite's; the other kinds keep the account's.
	Name, Login  string
	PasswordHash string
	Passkey      *Passkey
}

// RefreshToken is a refresh token as kept: only its hash.
type RefreshToken struct {
	Hash      []byte
	Family    [16]byte
	Account   [16]byte
	ClientID  string
	Scopes    []string
	AMR       []string
	AuthTime  time.Time
	CreatedAt time.Time
	Expires   time.Time
}

// Device is a device authorization as kept.
type Device struct {
	ClientID string
	Scopes   []string
	Expires  time.Time
	Account  *[16]byte
	AuthTime *time.Time
	Denied   bool
	// TooSoon is set when the device polled again within the interval.
	TooSoon bool
}

// SigningKey is a signing key as kept: sealed.
type SigningKey struct {
	ID        string
	Sealed    []byte
	CreatedAt time.Time
}

// AuthRecord is an authorization request as kept: the request as JSON,
// and who signed in for it once someone did.
type AuthRecord struct {
	ID       [16]byte
	Request  []byte
	Account  *[16]byte
	AuthTime *time.Time
	AMR      []string
}

// Storage keeps the sign-in's state: sqlitestore on SQLite, pgstore on
// Postgres. Secrets reach it only as hashes. ErrNotFound answers a lookup
// that finds nothing.
type Storage interface {
	Account(ctx context.Context, id [16]byte) (Account, error)
	// AccountByLogin returns an active account by its login or e-mail
	// address, with its password hash ("" without one).
	AccountByLogin(ctx context.Context, login string) (Account, string, error)
	// CreateInvite keeps an invite. An invite makes its account, inactive,
	// with its user record, unless it names an account that was never set
	// up, whose earlier invite it replaces; a reset ends the account's sessions and
	// refresh tokens. A reset or credential link drops the account's
	// earlier ones of its kind.
	CreateInvite(ctx context.Context, n NewInvite) (Account, error)
	// ImportAccount keeps an account made at another issuer, inactive
	// and without a credential, with a reset invite that sets its first
	// credential, which also activates it. It refuses a login that
	// another account has (ErrTaken) and a subject that any account has
	// had, removed ones too (ErrSubjectTaken).
	ImportAccount(ctx context.Context, n NewImport) (Account, error)
	Invite(ctx context.Context, h []byte, now time.Time) (InviteKind, Account, error)
	// Redeem uses an invite once (ErrTaken for a login in use). A reset
	// that gives an imported account its first credential also activates
	// it, unless an administrator has activated or deactivated the account
	// since the import.
	Redeem(ctx context.Context, h []byte, now time.Time, r Redemption) (InviteKind, Account, error)
	SetFailures(ctx context.Context, id [16]byte, failures int, until *time.Time) error
	SignedIn(ctx context.Context, id [16]byte, now time.Time) error
	CreateSession(ctx context.Context, h []byte, account [16]byte, now, expires time.Time) error
	// Session returns the account of a session neither expired nor idle
	// for longer than idle, and marks it seen.
	Session(ctx context.Context, h []byte, now time.Time, idle time.Duration) (Account, error)
	DeleteSession(ctx context.Context, h []byte) error
	SaveAuthRequest(ctx context.Context, id [16]byte, request []byte, expires time.Time) error
	AuthRequest(ctx context.Context, id [16]byte, now time.Time) (AuthRecord, error)
	AuthRequestByCode(ctx context.Context, codeHash []byte, now time.Time) (AuthRecord, error)
	SetAuthCode(ctx context.Context, id [16]byte, codeHash []byte) error
	CompleteAuthRequest(ctx context.Context, id, account [16]byte, authTime time.Time, amr []string) error
	DeleteAuthRequest(ctx context.Context, id [16]byte) error
	// CreateRefresh keeps a new refresh token. With old set it replaces
	// that one, which must not have been replaced already: a second use
	// revokes the whole family and answers ErrReused.
	CreateRefresh(ctx context.Context, t RefreshToken, old []byte) error
	// Refresh returns a refresh token that has not expired and whose
	// account is active; one that was replaced revokes its family.
	Refresh(ctx context.Context, h []byte, now time.Time) (RefreshToken, error)
	RevokeFamily(ctx context.Context, family [16]byte) error
	RevokeRefresh(ctx context.Context, h []byte, client string) error
	RevokeAccount(ctx context.Context, account [16]byte, client string) error
	// SaveDevice keeps a device authorization (ErrTaken for a user code
	// in use).
	SaveDevice(ctx context.Context, client string, deviceHash []byte, userCode string, expires time.Time, scopes []string) error
	PollDevice(ctx context.Context, client string, deviceHash []byte, now time.Time, interval time.Duration) (Device, error)
	DeviceByUserCode(ctx context.Context, userCode string, now time.Time) (Device, error)
	CompleteDevice(ctx context.Context, userCode string, account [16]byte, now time.Time, deny bool) error
	// SigningKeys returns the signing keys, newest first.
	SigningKeys(ctx context.Context) ([]SigningKey, error)
	// AddSigningKey keeps a new key and drops those whose successor came
	// before retire.
	AddSigningKey(ctx context.Context, k SigningKey, retire time.Time) error
	// Expire drops expired sessions, requests, tokens, codes and invites.
	Expire(ctx context.Context, now time.Time) error
	Ping(ctx context.Context) error
	LoginTaken(ctx context.Context, login string, except [16]byte) (bool, error)
	Passkeys(ctx context.Context, account [16]byte) ([]Passkey, error)
	UsePasskey(ctx context.Context, account [16]byte, c webauthn.Credential, now time.Time) error
	Accounts(ctx context.Context, q AccountQuery) ([]Account, string, error)
	// SetRole, SetActive and Remove keep the last active account of the
	// role admin, which administers accounts (ErrPrecondition); SetActive
	// needs a credential to activate.
	SetRole(ctx context.Context, id [16]byte, role, admin Role) (Account, error)
	SetActive(ctx context.Context, id [16]byte, active bool, admin Role) (Account, error)
	Unlock(ctx context.Context, id [16]byte) (Account, error)
	Remove(ctx context.Context, id [16]byte, admin Role) error
	Credentials(ctx context.Context, account [16]byte) ([]Credential, error)
	// RemoveCredential keeps the last one (ErrPrecondition).
	RemoveCredential(ctx context.Context, account [16]byte, id string) error
}

func hash(secret string) []byte {
	s := sha256.Sum256([]byte(secret))
	return s[:]
}
