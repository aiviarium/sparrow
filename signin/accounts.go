package signin

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/signin/internal/ids"
)

// Passkey is a passkey an account signs in with.
type Passkey struct {
	ID         []byte
	Name       string
	Credential webauthn.Credential
	CreatedAt  time.Time
	LastUsed   *time.Time
}

// Credential is a way an account signs in, as its holder sees it.
type Credential struct {
	// ID is a passkey's credential id in base64url, or "password".
	ID        string
	Kind      string // "passkey" or "password"
	Name      string
	CreatedAt time.Time
	LastUsed  *time.Time
}

// PasswordID is the password's Credential.ID.
const PasswordID = "password"

// AccountQuery is which accounts Accounts lists.
type AccountQuery struct {
	Text            string
	IncludeInactive bool
	// After is the next of the previous page.
	After string
	Limit int
}

// CredentialLifetime is how long a link that adds a credential lasts.
const CredentialLifetime = 10 * time.Minute

// apiErr turns a store error into the provider's error.
func apiErr(err error) error {
	if errors.Is(err, ErrNotFound) {
		return ErrNotFound
	}
	return err
}

// AccountOf is the account a principal of this issuer names. It does not
// say that the account exists.
func (i *Issuer) AccountOf(principal string) ([16]byte, bool) {
	enc, ok := strings.CutPrefix(principal, "user:")
	enc, ok2 := strings.CutSuffix(enc, "@"+i.o.IssuerID)
	sub, err := url.PathUnescape(enc)
	if !ok || !ok2 || err != nil || sub == "" || names.EncodeName(sub) != enc {
		return [16]byte{}, false
	}
	return ids.OfSubject(sub), true
}

// Account returns an account.
func (i *Issuer) Account(ctx context.Context, id [16]byte) (Account, error) {
	a, err := i.store.Account(ctx, id)
	return a, apiErr(err)
}

// Accounts lists accounts.
func (i *Issuer) Accounts(ctx context.Context, q AccountQuery) ([]Account, string, error) {
	return i.store.Accounts(ctx, q)
}

// SetRole changes an account's role.
func (i *Issuer) SetRole(ctx context.Context, id [16]byte, role Role) (Account, error) {
	if !i.o.Roles.has(role) {
		return Account{}, fmt.Errorf("the role %q is not declared: %w", role, ErrInvalid)
	}
	a, err := i.store.SetRole(ctx, id, role, i.o.Roles.Administrator)
	return a, apiErr(err)
}

// SetActive lets an account sign in, or stops it.
func (i *Issuer) SetActive(ctx context.Context, id [16]byte, active bool) (Account, error) {
	a, err := i.store.SetActive(ctx, id, active, i.o.Roles.Administrator)
	return a, apiErr(err)
}

// Unlock ends a pause of an account's password.
func (i *Issuer) Unlock(ctx context.Context, id [16]byte) (Account, error) {
	a, err := i.store.Unlock(ctx, id)
	return a, apiErr(err)
}

// Remove deletes an account; its user record stays, disabled.
func (i *Issuer) Remove(ctx context.Context, id [16]byte) error {
	return apiErr(i.store.Remove(ctx, id, i.o.Roles.Administrator))
}

// Credentials returns an account's ways to sign in.
func (i *Issuer) Credentials(ctx context.Context, id [16]byte) ([]Credential, error) {
	return i.store.Credentials(ctx, id)
}

// RemoveCredential removes one of an account's ways to sign in.
func (i *Issuer) RemoveCredential(ctx context.Context, account [16]byte, id string) error {
	return apiErr(i.store.RemoveCredential(ctx, account, id))
}

// CredentialLink makes a link, lasting CredentialLifetime, that adds a
// credential to an account.
func (i *Issuer) CredentialLink(ctx context.Context, account [16]byte, by string) (Invited, error) {
	return i.invite(ctx, NewInvite{Kind: KindCredential, Account: account, By: by}, CredentialLifetime)
}

// ImportedAccount is an account made at another issuer.
type ImportedAccount struct {
	// Subject is what the earlier issuer put in sub, which stays the
	// account's subject.
	Subject, Name, Login, Email string
	Role                        Role
	// By is who imports, for the audit.
	By string
}

// Import keeps an account made at another issuer with its subject, name,
// login, e-mail address and role, inactive and without a credential. It
// answers the invite that sets its first credential and activates it,
// which lasts InviteLifetime. An embedder that serves the issuer under the
// earlier issuer's ID keeps every principal unchanged
// (sign_in.accounts.life.import_keeps_subject). It refuses, with ErrTaken,
// a login that another account has, and, with ErrSubjectTaken, a subject
// that any account has had (sign_in.accounts.life.unique_logins).
func (i *Issuer) Import(ctx context.Context, in ImportedAccount) (Invited, error) {
	in.Login, in.Name, in.Email = strings.ToLower(strings.TrimSpace(in.Login)), strings.TrimSpace(in.Name), strings.TrimSpace(in.Email)
	if in.Name == "" {
		in.Name = in.Login
	}
	switch {
	case in.Subject == "" || len(in.Subject) > 255 || !utf8.ValidString(in.Subject) || strings.ContainsFunc(in.Subject, unicode.IsControl):
		return Invited{}, fmt.Errorf("the subject %q is not 1 to 255 characters without control characters: %w", in.Subject, ErrInvalid)
	case in.Login == "" || utf8.RuneCountInString(in.Login) > 100:
		return Invited{}, fmt.Errorf("the login of %q is not 1 to 100 characters: %w", in.Subject, ErrInvalid)
	case utf8.RuneCountInString(in.Name) > 100:
		return Invited{}, fmt.Errorf("the name of %q is longer than 100 characters: %w", in.Subject, ErrInvalid)
	case !i.o.Roles.has(in.Role):
		return Invited{}, fmt.Errorf("the role %q is not declared: %w", in.Role, ErrInvalid)
	}
	n := NewImport{ID: ids.OfSubject(in.Subject), Principal: names.PersonPrincipal(i.o.IssuerID, in.Subject),
		Name: in.Name, Login: in.Login, Email: in.Email, Role: in.Role, By: in.By}
	if ids.Hex(n.ID) != in.Subject {
		n.ImportedSubject = in.Subject
	}
	token := randomToken()
	n.Hash, n.Expires = hash(token), i.now().Add(InviteLifetime)
	a, err := i.store.ImportAccount(ctx, n)
	if err != nil {
		return Invited{}, err
	}
	i.audit(ctx, n.By, "signin.import", "user://"+a.Subject(), Values{"role": string(a.Role)}, false)
	return Invited{Account: a, Link: i.o.Issuer + "/invite#" + token, Expires: n.Expires}, nil
}
