// Package signin is an embeddable OpenID Connect provider on
// zitadel/oidc's op, with accounts, invites, passkeys (go-webauthn),
// argon2id passwords, browser sessions, rate limits and lockout.
// A hub trusts it as it trusts any issuer: a person is
// user:<subject>@<issuer id>, in the groups of the account's role at it.
package signin

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/zitadel/oidc/v3/pkg/op"
	"golang.org/x/text/language"
)

// Sealer seals values the provider keeps in the database and must read
// back, such as its signing keys. The embedder supplies one, and keeps the
// key outside the database.
type Sealer interface {
	Seal([]byte) ([]byte, error)
	Open([]byte) ([]byte, error)
}

// Options configure New.
type Options struct {
	Storage Storage
	Sealer  Sealer
	// Audit records sign-ins, pauses and invites.
	Audit Audit
	// Issuer is the issuer's https URL, such as
	// https://hub.example.test:8443.
	Issuer string
	// IssuerID is the name the hub gives the issuer: a person is
	// user:<account id>@<IssuerID>.
	IssuerID string
	// Roles are the roles of the accounts, each with its groups.
	Roles Roles
	// ClientID is the one client the provider knows: a native public
	// client, PKCE required, loopback redirects on any port. The
	// embedder registers it with the programs that sign in.
	ClientID string
	// Brand is the provider's name on its pages and in the passkey
	// prompt (default "Sign in").
	Brand string
	// CookiePrefix is the prefix of its __Host- cookies (default
	// "signin", giving __Host-signin-session and __Host-signin-csrf).
	CookiePrefix string
	// Passwords allows passwords; without them only passkeys sign in.
	Passwords bool
	// Redirects are redirects besides loopback ones that the client
	// may use, such as web clients the hub serves.
	Redirects []string
	// TrustedProxies may set X-Forwarded-For.
	TrustedProxies []netip.Prefix
	// HSTS sends Strict-Transport-Security: only with the operator's
	// certificate.
	HSTS bool
	Now  func() time.Time
	Log  *slog.Logger
}

// Issuer is the running sign-in.
type Issuer struct {
	o        Options
	store    Storage
	keys     *keyring
	client   *client
	provider *op.Provider
	now      func() time.Time
	log      *slog.Logger
	addr     func(*http.Request) netip.Addr
	csrfKey  []byte
	pages    *pages

	webauthn   *webauthn.WebAuthn
	challenges challenges
}

// New makes the issuer and its first signing key.
func New(ctx context.Context, o Options) (*Issuer, error) {
	u, err := url.Parse(o.Issuer)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Path != "" && u.Path != "/" {
		return nil, fmt.Errorf("signin: the issuer %q is not an https URL without a path", o.Issuer)
	}
	if !names.IsNodeID(o.IssuerID) {
		return nil, fmt.Errorf("signin: the issuer id %q is not a node id", o.IssuerID)
	}
	if err := o.Roles.check(); err != nil {
		return nil, fmt.Errorf("signin: Options.Roles: %w", err)
	}
	if o.ClientID == "" {
		return nil, fmt.Errorf("signin: no client id")
	}
	if o.Brand == "" {
		o.Brand = "Sign in"
	}
	if o.CookiePrefix == "" {
		o.CookiePrefix = "signin"
	}
	o.Issuer = strings.TrimSuffix(o.Issuer, "/")
	i := &Issuer{o: o, store: o.Storage, now: o.Now, log: o.Log, addr: clientAddr(o.TrustedProxies)}
	if i.now == nil {
		i.now = time.Now
	}
	if i.log == nil {
		i.log = slog.New(slog.DiscardHandler)
	}
	i.keys = &keyring{store: i.store, seal: o.Sealer}
	if err := i.keys.rotate(ctx, i.now()); err != nil {
		return nil, fmt.Errorf("signin: the signing keys: %w", err)
	}
	i.client = &client{id: o.ClientID, redirects: append([]string{"http://127.0.0.1/callback"}, o.Redirects...)}
	i.csrfKey = make([]byte, 32)
	var crypt [32]byte
	_, _ = rand.Read(i.csrfKey)
	_, _ = rand.Read(crypt[:])
	i.provider, err = op.NewProvider(&op.Config{
		CryptoKey:                crypt,
		DefaultLogoutRedirectURI: "/signed-out",
		CodeMethodS256:           true,
		GrantTypeRefreshToken:    true,
		SupportedUILocales:       []language.Tag{language.English},
		DeviceAuthorization: op.DeviceAuthorizationConfig{
			Lifetime: requestLifetime, PollInterval: devicePoll, UserFormPath: "/device", UserCode: op.UserCodeBase20,
		},
	}, storage{i}, op.StaticIssuer(o.Issuer), op.WithLogger(i.log.With("part", "op")))
	if err != nil {
		return nil, fmt.Errorf("signin: %w", err)
	}
	if i.webauthn, err = newWebAuthn(o.Issuer, o.Brand); err != nil {
		return nil, fmt.Errorf("signin: passkeys: %w", err)
	}
	if i.webauthn == nil {
		if !o.Passwords {
			return nil, fmt.Errorf("signin: passkeys need the issuer %s at a DNS name, not an IP address; give signIn.issuer one, or allow passwords", o.Issuer)
		}
		i.log.Warn("passkeys are off: the issuer is at an IP address, which WebAuthn does not allow; only passwords sign in", "issuer", o.Issuer)
	}
	if i.pages, err = newPages(i); err != nil {
		return nil, err
	}
	return i, nil
}

// Principal is the hub's principal of an account.
func (i *Issuer) Principal(a Account) string {
	return names.PersonPrincipal(i.o.IssuerID, a.Subject())
}

// Run does the issuer's background work until ctx ends: it drops expired
// state every hour and rotates the signing key once a day.
func (i *Issuer) Run(ctx context.Context) error {
	expire, rotate := time.NewTicker(time.Hour), time.NewTicker(24*time.Hour)
	defer expire.Stop()
	defer rotate.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-expire.C:
			if err := i.store.Expire(ctx, i.now()); err != nil && ctx.Err() == nil {
				i.log.Warn("dropping expired sign-in state failed", "err", err)
			}
		case <-rotate.C:
			if err := i.keys.rotate(ctx, i.now()); err != nil && ctx.Err() == nil {
				i.log.Warn("rotating the signing key failed; the current key keeps signing", "err", err)
			}
		}
	}
}

// InviteLifetime is how long an invite lasts unless its maker says;
// ResetLifetime a reset's.
const (
	InviteLifetime = 7 * 24 * time.Hour
	ResetLifetime  = 24 * time.Hour
)

// Invitation is an invite to make.
type Invitation struct {
	Name, Email string
	// Role defaults to Roles.Default.
	Role Role
	// Lifetime defaults to InviteLifetime.
	Lifetime time.Duration
	// By is who invites, for the audit.
	By string
}

// Invited is an invite made: its account, inactive until the link is
// used, the link and when it expires.
type Invited struct {
	Account Account
	Link    string
	Expires time.Time
}

// ErrInvalid is a value the rules refuse.
var ErrInvalid = errors.New("invalid")

// Invite makes an account, inactive, and the link that activates it.
func (i *Issuer) Invite(ctx context.Context, in Invitation) (Invited, error) {
	if in.Role == "" {
		in.Role = i.o.Roles.Default
	}
	if !i.o.Roles.has(in.Role) {
		return Invited{}, fmt.Errorf("the role %q is not declared: %w", in.Role, ErrInvalid)
	}
	if in.Lifetime <= 0 {
		in.Lifetime = InviteLifetime
	}
	return i.invite(ctx, NewInvite{Kind: KindInvite, Name: in.Name, Email: in.Email, Role: in.Role, By: in.By}, in.Lifetime)
}

// Reset ends an account's sessions and refresh tokens and makes a link
// that replaces its credentials. An account that was never set up, with
// no login yet, gets an invite instead, which replaces its earlier one
// (sign_in.accounts.invites.reset_unset).
func (i *Issuer) Reset(ctx context.Context, account [16]byte, by string) (Invited, error) {
	a, err := i.store.Account(ctx, account)
	if errors.Is(err, ErrNotFound) {
		return Invited{}, ErrNotFound
	}
	if err != nil {
		return Invited{}, err
	}
	if !a.Active && a.Login == "" {
		return i.invite(ctx, NewInvite{Kind: KindInvite, Account: account, By: by}, InviteLifetime)
	}
	return i.invite(ctx, NewInvite{Kind: KindReset, Account: account, By: by}, ResetLifetime)
}

// FirstAdministrator makes the invite of the first administrator, an
// account of the administering role, and answers its link, for the
// embedder to hand to its operator once. The account has the e-mail
// address given, if any, which signs in as its login does. It ends the
// earlier invite made so, and answers ErrPrecondition while an account of
// the role is active (sign_in.accounts.invites.first_administrator).
func (i *Issuer) FirstAdministrator(ctx context.Context, email string) (link string, err error) {
	in, err := i.invite(ctx, NewInvite{Kind: KindInvite, Email: email, Role: i.o.Roles.Administrator, First: true, By: "local"}, InviteLifetime)
	return in.Link, err
}

func (i *Issuer) invite(ctx context.Context, n NewInvite, lifetime time.Duration) (Invited, error) {
	token := randomToken()
	n.Hash, n.Expires, n.Principal = hash(token), i.now().Add(lifetime), func(id [16]byte) string { return i.Principal(Account{ID: id}) }
	a, err := i.store.CreateInvite(ctx, n)
	if errors.Is(err, ErrNotFound) {
		return Invited{}, ErrNotFound
	}
	if err != nil {
		return Invited{}, err
	}
	i.audit(ctx, n.By, "signin."+string(n.Kind), "user://"+a.Subject(), Values{"role": string(a.Role)}, false)
	return Invited{Account: a, Link: i.o.Issuer + "/invite#" + token, Expires: n.Expires}, nil
}

// The pause after failed passwords in a row.
const (
	pauseAfter = 5
	firstPause = 15 * time.Minute
	maxPause   = 24 * time.Hour
)

// errSignIn is the one answer to an unknown name, a wrong password and a
// paused account.
var errSignIn = errors.New("the name or password is wrong, or sign-in is paused; try again later")

// checkPassword signs in with a login and a password. Every failure takes
// one argon2id hash and answers errSignIn.
func (i *Issuer) checkPassword(ctx context.Context, login, password string) (Account, error) {
	a, phc, err := i.store.AccountByLogin(ctx, login)
	if errors.Is(err, ErrNotFound) || err == nil && phc == "" {
		CheckPassword(dummyHash, password)
		i.audit(ctx, "", "signin.failed", "", nil, true)
		return Account{}, errSignIn
	}
	if err != nil {
		return Account{}, err
	}
	now := i.now()
	if a.LockedUntil != nil && now.Before(*a.LockedUntil) {
		CheckPassword(phc, password)
		i.audit(ctx, "", "signin.failed", "user://"+a.Subject(), Values{"paused": true}, true)
		return Account{}, errSignIn
	}
	if !CheckPassword(phc, password) {
		n := a.Failures + 1
		var until *time.Time
		if n >= pauseAfter {
			d := firstPause << min(n-pauseAfter, 10)
			t := now.Add(min(d, maxPause))
			until = &t
		}
		if err := i.store.SetFailures(ctx, a.ID, n, until); err != nil {
			return Account{}, err
		}
		i.audit(ctx, "", "signin.failed", "user://"+a.Subject(), nil, true)
		if until != nil {
			i.audit(ctx, "", "signin.paused", "user://"+a.Subject(), Values{"until": until.UTC().Format(time.RFC3339)}, false)
		}
		return Account{}, errSignIn
	}
	if err := i.store.SignedIn(ctx, a.ID, now); err != nil {
		return Account{}, err
	}
	i.audit(ctx, i.Principal(a), "signin.succeeded", "user://"+a.Subject(), Values{"method": "password"}, false)
	return a, nil
}

// audit records an entry; a failure to record is logged, not returned.
func (i *Issuer) audit(ctx context.Context, actor, action, subject string, details Values, failed bool) {
	if i.o.Audit == nil {
		return
	}
	if actor == "" {
		actor = "anonymous"
	}
	e := AuditEntry{Actor: actor, Via: "signin", Action: action, Subject: subject, Details: details}
	if failed {
		e.Outcome = &Failure{Code: uint64(status.Unauthenticated), Message: "sign-in failed"}
	}
	if _, err := i.o.Audit.Record(context.WithoutCancel(ctx), e); err != nil {
		i.log.Warn("recording a sign-in event failed", "action", action, "err", err)
	}
}

func randomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
