// Package signintest checks that an implementation of signin.Storage
// behaves as the sign-in provider expects. The Postgres storage and the
// SQLite one run the same checks (storage.conformance.one_suite).
package signintest

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/aiviarium/sparrow/signin"
	"github.com/aiviarium/sparrow/signin/internal/ids"
)

// Backing makes a fresh, migrated, empty backend for one check and returns
// a function that opens another handle on it
// (storage.conformance.fresh_backend, storage.conformance.restart_checks).
type Backing func(t *testing.T) (open func() signin.Storage)

// Run runs every check of signin.Storage.
func Run(t *testing.T, backing Backing) {
	t.Run("node.accounts.invites", func(t *testing.T) { t.Parallel(); invites(t, backing(t)()) })
	t.Run("node.accounts.reset", func(t *testing.T) { t.Parallel(); reset(t, backing(t)()) })
	t.Run("node.accounts.browser_session", func(t *testing.T) { t.Parallel(); sessions(t, backing(t)()) })
	t.Run("node.accounts.standard_issuer", func(t *testing.T) { t.Parallel(); authRequests(t, backing(t)()) })
	t.Run("node.accounts.refresh_reuse", func(t *testing.T) { t.Parallel(); refresh(t, backing(t)()) })
	t.Run("node.accounts.one_client", func(t *testing.T) { t.Parallel(); devices(t, backing(t)()) })
	t.Run("node.accounts.signing_keys", func(t *testing.T) { t.Parallel(); signingKeys(t, backing(t)()) })
	t.Run("node.accounts.invites (expire)", func(t *testing.T) { t.Parallel(); expire(t, backing(t)()) })
	t.Run("node.accounts.lockout", func(t *testing.T) { t.Parallel(); lockout(t, backing(t)()) })
	t.Run("node.accounts.last_admin", func(t *testing.T) { t.Parallel(); accounts(t, backing(t)()) })
	t.Run("node.accounts.passkeys", func(t *testing.T) { t.Parallel(); passkeys(t, backing(t)()) })
	t.Run("sign_in.accounts.roles.last_administrator", func(t *testing.T) { t.Parallel(); declaredRoles(t, backing(t)()) })
	t.Run("sign_in.accounts.invites.first_administrator", func(t *testing.T) { t.Parallel(); firstAdministrator(t, backing(t)()) })
	t.Run("sign_in.accounts.invites.reset_unset", func(t *testing.T) { t.Parallel(); inviteAgain(t, backing(t)()) })
	t.Run("sign_in.accounts.life.import_keeps_subject", func(t *testing.T) { t.Parallel(); importAccount(t, backing(t)()) })
	t.Run("sign_in.accounts.life.unique_logins", func(t *testing.T) { t.Parallel(); uniqueSubjects(t, backing(t)()) })
	t.Run("storage.conformance.restart_checks", func(t *testing.T) { t.Parallel(); restart(t, backing(t)) })
}

// The roles the checks use; the storage does not know a list of them, only
// which one administers accounts.
const (
	admin  signin.Role = "admin"
	member signin.Role = "member"
)

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return c
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func is(t *testing.T, err, want error, what string) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("%s: got %v, want %v", what, err, want)
	}
}

func hash(s string) []byte { return []byte(s) }

func mustv[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

// newAccount makes an invited account with a password and answers it.
func newAccount(t *testing.T, s signin.Storage, login string, role signin.Role) signin.Account {
	t.Helper()
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	_, err := s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Name: "Ada", Email: login + "@example.test", Role: role,
		Principal: func(id [16]byte) string { return "user:" + login }, Hash: hash("invite-" + login), By: "user:root",
		Expires: now.Add(time.Hour)})
	must(t, err)
	_, a, err := s.Redeem(c, hash("invite-"+login), now, signin.Redemption{Name: "Ada", Login: login, PasswordHash: "pw-" + login})
	must(t, err)
	if !a.Active || a.Login != login {
		t.Fatalf("the redeemed account: %+v", a)
	}
	return a
}

// invites makes an account through an invite, once
// (storage.node.accounts.invites, storage.node.accounts.account_from_invite).
func invites(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a, err := s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Name: "Ada", Email: "ada@example.test", Role: member,
		Principal: func(id [16]byte) string { return "user:ada" }, Hash: hash("inv"), By: "user:root", Expires: now.Add(time.Hour)})
	must(t, err)
	if a.Active || a.Login != "" || a.Name != "Ada" || a.Email != "ada@example.test" || a.Role != member {
		t.Fatalf("the invited account: %+v", a)
	}
	kind, got, err := s.Invite(c, hash("inv"), now)
	must(t, err)
	if kind != signin.KindInvite || got.ID != a.ID {
		t.Fatalf("the invite: %v %+v", kind, got)
	}
	// An expired invite is not there.
	_, _, err = s.Invite(c, hash("inv"), now.Add(2*time.Hour))
	is(t, err, signin.ErrNotFound, "an expired invite")
	kind, got, err = s.Redeem(c, hash("inv"), now, signin.Redemption{Name: "Ada Lovelace", Login: "ada", PasswordHash: "pw"})
	must(t, err)
	if kind != signin.KindInvite || !got.Active || got.Login != "ada" || got.Name != "Ada Lovelace" {
		t.Fatalf("the redeemed account: %v %+v", kind, got)
	}
	// The invite is used once.
	_, _, err = s.Redeem(c, hash("inv"), now, signin.Redemption{Name: "x", Login: "x"})
	is(t, err, signin.ErrNotFound, "an invite used again")
	// The login signs in, with its password hash.
	byLogin, pw, err := s.AccountByLogin(c, "ada")
	must(t, err)
	if byLogin.ID != got.ID || pw != "pw" {
		t.Fatalf("by login: %+v %q", byLogin, pw)
	}
	if byLogin, pw, err = s.AccountByLogin(c, "ada@example.test"); err != nil || byLogin.ID != got.ID || pw != "pw" {
		t.Fatalf("by e-mail: %+v %q %v", byLogin, pw, err)
	}
	if taken, err := s.LoginTaken(c, "ada", [16]byte{}); err != nil || !taken {
		t.Fatalf("the taken login: %v %v", taken, err)
	}
	if taken, err := s.LoginTaken(c, "ada", got.ID); err != nil || taken {
		t.Fatalf("its own login: %v %v", taken, err)
	}
	// Another account may not take the login.
	_, err = s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Role: member, Principal: func(id [16]byte) string { return "user:bob" },
		Hash: hash("bob"), By: "user:root", Expires: now.Add(time.Hour)})
	must(t, err)
	_, _, err = s.Redeem(c, hash("bob"), now, signin.Redemption{Name: "Bob", Login: "ada", PasswordHash: "pw"})
	is(t, err, signin.ErrTaken, "a taken login")
}

// inviteAgain sets an account that was never set up up again with a new
// invite, which replaces the earlier one and activates the account
// (sign_in.accounts.invites.reset_unset).
func inviteAgain(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a, err := s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Name: "Ada", Email: "ada@example.test", Role: member,
		Principal: func(id [16]byte) string { return "user:ada" }, Hash: hash("first"), By: "user:root", Expires: now.Add(time.Hour)})
	must(t, err)
	again, err := s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Account: a.ID, Hash: hash("second"), By: "user:root", Expires: now.Add(time.Hour)})
	must(t, err)
	if again.ID != a.ID || again.Active || again.Name != "Ada" || again.Role != member {
		t.Fatalf("the account invited again: %+v", again)
	}
	_, _, err = s.Invite(c, hash("first"), now)
	is(t, err, signin.ErrNotFound, "the earlier invite")
	kind, got, err := s.Redeem(c, hash("second"), now, signin.Redemption{Name: "Ada Lovelace", Login: "ada", PasswordHash: "pw"})
	must(t, err)
	if kind != signin.KindInvite || got.ID != a.ID || !got.Active || got.Login != "ada" {
		t.Fatalf("the redeemed account: %v %+v", kind, got)
	}
	_, err = s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Account: ids.New(), Hash: hash("none"), By: "user:root", Expires: now.Add(time.Hour)})
	is(t, err, signin.ErrNotFound, "inviting an unknown account")
}

// reset replaces an account's credentials and ends its sessions
// (storage.node.accounts.reset).
func reset(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a := newAccount(t, s, "ada", member)
	must(t, s.CreateSession(c, hash("session"), a.ID, now, now.Add(time.Hour)))
	must(t, s.CreateRefresh(c, signin.RefreshToken{Hash: hash("refresh"), Family: [16]byte{1}, Account: a.ID, ClientID: "app", Scopes: []string{}, AMR: []string{},
		CreatedAt: now, Expires: now.Add(time.Hour)}, nil))
	_, err := s.CreateInvite(c, signin.NewInvite{Kind: signin.KindReset, Account: a.ID, Hash: hash("reset"), By: "user:root", Expires: now.Add(time.Hour)})
	must(t, err)
	_, got, err := s.Redeem(c, hash("reset"), now, signin.Redemption{Name: "Ada", Login: "ada", PasswordHash: "new-pw"})
	must(t, err)
	if got.ID != a.ID {
		t.Fatalf("the reset account: %+v", got)
	}
	// The old session and refresh token are gone.
	_, err = s.Session(c, hash("session"), now, time.Hour)
	is(t, err, signin.ErrNotFound, "a session ended by a reset")
	_, err = s.Refresh(c, hash("refresh"), now)
	is(t, err, signin.ErrNotFound, "a refresh token ended by a reset")
	// The new credential is the one there is.
	creds, err := s.Credentials(c, a.ID)
	must(t, err)
	if len(creds) != 1 || creds[0].Kind != "password" {
		t.Fatalf("the credentials after a reset: %+v", creds)
	}
	byLogin, pw, err := s.AccountByLogin(c, "ada")
	must(t, err)
	if byLogin.ID != a.ID || pw != "new-pw" {
		t.Fatalf("the new password: %q %v", pw, err)
	}
}

// sessions keeps, reads, marks seen and ends browser sessions
// (storage.node.accounts.browser_session).
func sessions(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a := newAccount(t, s, "ada", member)
	must(t, s.CreateSession(c, hash("session"), a.ID, now, now.Add(time.Hour)))
	got, err := s.Session(c, hash("session"), now.Add(10*time.Minute), 30*time.Minute)
	must(t, err)
	if got.ID != a.ID {
		t.Fatalf("the session's account: %+v", got)
	}
	// Idle for longer than the idle time ends it.
	_, err = s.Session(c, hash("session"), now.Add(2*time.Hour), 30*time.Minute)
	is(t, err, signin.ErrNotFound, "an idle session")
	// So does its expiry.
	must(t, s.CreateSession(c, hash("short"), a.ID, now, now.Add(5*time.Minute)))
	_, err = s.Session(c, hash("short"), now.Add(10*time.Minute), 30*time.Minute)
	is(t, err, signin.ErrNotFound, "an expired session")
	must(t, s.DeleteSession(c, hash("session")))
	_, err = s.Session(c, hash("session"), now, time.Hour)
	is(t, err, signin.ErrNotFound, "a deleted session")
	// A disabled or inactive account's sessions are not sessions.
	b := newAccount(t, s, "bob", member)
	must(t, s.CreateSession(c, hash("bob"), b.ID, now, now.Add(time.Hour)))
	mustv[signin.Account](t)(s.SetActive(c, b.ID, false, admin))
	_, err = s.Session(c, hash("bob"), now, time.Hour)
	is(t, err, signin.ErrNotFound, "an inactive account's session")
}

// authRequests keeps authorization requests and finds them by id and code
// (storage.node.accounts.standard_issuer).
func authRequests(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a := newAccount(t, s, "ada", member)
	id := [16]byte{7}
	must(t, s.SaveAuthRequest(c, id, []byte(`{"client_id":"app"}`), now.Add(time.Hour)))
	r, err := s.AuthRequest(c, id, now)
	must(t, err)
	if r.ID != id || !strings.Contains(string(r.Request), `"client_id"`) || r.Account != nil {
		t.Fatalf("the request: %+v", r)
	}
	must(t, s.CompleteAuthRequest(c, id, a.ID, now, []string{"pwd"}))
	r, err = s.AuthRequest(c, id, now)
	must(t, err)
	if r.Account == nil || *r.Account != a.ID || len(r.AMR) != 1 || r.AuthTime == nil {
		t.Fatalf("the completed request: %+v", r)
	}
	must(t, s.SetAuthCode(c, id, hash("code")))
	r, err = s.AuthRequestByCode(c, hash("code"), now)
	must(t, err)
	if r.ID != id {
		t.Fatalf("by code: %+v", r)
	}
	_, err = s.AuthRequest(c, id, now.Add(2*time.Hour))
	is(t, err, signin.ErrNotFound, "an expired request")
	must(t, s.DeleteAuthRequest(c, id))
	_, err = s.AuthRequest(c, id, now)
	is(t, err, signin.ErrNotFound, "a deleted request")
	// A code cannot be set before someone signed in.
	other := [16]byte{8}
	must(t, s.SaveAuthRequest(c, other, []byte(`{}`), now.Add(time.Hour)))
	is(t, s.SetAuthCode(c, other, hash("code2")), signin.ErrNotFound, "a code on an unsigned request")
}

// refresh keeps refresh tokens, and reusing one revokes its family
// (storage.node.accounts.refresh_reuse).
func refresh(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a := newAccount(t, s, "ada", member)
	family := [16]byte{9}
	first := signin.RefreshToken{Hash: hash("first"), Family: family, Account: a.ID, ClientID: "app", Scopes: []string{"openid"},
		AMR: []string{"pwd"}, AuthTime: now, CreatedAt: now, Expires: now.Add(time.Hour)}
	must(t, s.CreateRefresh(c, first, nil))
	got, err := s.Refresh(c, hash("first"), now.Add(time.Minute))
	must(t, err)
	if got.Family != family || got.Account != a.ID || got.ClientID != "app" || len(got.Scopes) != 1 {
		t.Fatalf("the refresh token: %+v", got)
	}
	second := first
	second.Hash, second.CreatedAt = hash("second"), now.Add(time.Minute)
	must(t, s.CreateRefresh(c, second, hash("first")))
	// The first was replaced: using it again revokes the family.
	_, err = s.Refresh(c, hash("first"), now.Add(2*time.Minute))
	is(t, err, signin.ErrReused, "a replaced refresh token")
	_, err = s.Refresh(c, hash("second"), now.Add(2*time.Minute))
	is(t, err, signin.ErrNotFound, "a family revoked after reuse")
	// An expired token is not there.
	third := first
	third.Hash, third.Family = hash("third"), [16]byte{10}
	must(t, s.CreateRefresh(c, third, nil))
	_, err = s.Refresh(c, hash("third"), now.Add(2*time.Hour))
	is(t, err, signin.ErrNotFound, "an expired refresh token")
}

// devices keeps device authorizations, their polling interval and their
// approval (storage.node.accounts.standard_issuer).
func devices(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a := newAccount(t, s, "ada", member)
	must(t, s.SaveDevice(c, "app", hash("device"), "ABCD-EFGH", now.Add(time.Hour), []string{"openid"}))
	is(t, s.SaveDevice(c, "app", hash("other"), "ABCD-EFGH", now.Add(time.Hour), []string{}), signin.ErrTaken, "a taken user code")
	d, err := s.PollDevice(c, "app", hash("device"), now, 5*time.Second)
	must(t, err)
	if d.ClientID != "app" || len(d.Scopes) != 1 || d.Account != nil || d.TooSoon {
		t.Fatalf("the first poll: %+v", d)
	}
	d, err = s.PollDevice(c, "app", hash("device"), now.Add(time.Second), 5*time.Second)
	must(t, err)
	if !d.TooSoon {
		t.Fatalf("a poll too soon: %+v", d)
	}
	byCode, err := s.DeviceByUserCode(c, "ABCD-EFGH", now)
	must(t, err)
	if byCode.ClientID != "app" {
		t.Fatalf("by user code: %+v", byCode)
	}
	must(t, s.CompleteDevice(c, "ABCD-EFGH", a.ID, now, false))
	d, err = s.PollDevice(c, "app", hash("device"), now.Add(10*time.Second), 5*time.Second)
	must(t, err)
	if d.Account == nil || *d.Account != a.ID || d.AuthTime == nil {
		t.Fatalf("the approved device: %+v", d)
	}
	_, err = s.DeviceByUserCode(c, "ABCD-EFGH", now)
	is(t, err, signin.ErrNotFound, "an approved device's user code")
	// A denied one says so.
	must(t, s.SaveDevice(c, "app", hash("denied"), "IJKL-MNOP", now.Add(time.Hour), []string{}))
	must(t, s.CompleteDevice(c, "IJKL-MNOP", a.ID, now, true))
	d, err = s.PollDevice(c, "app", hash("denied"), now, 5*time.Second)
	must(t, err)
	if !d.Denied || d.Account != nil {
		t.Fatalf("the denied device: %+v", d)
	}
}

// signingKeys keeps signing keys newest first and retires old ones
// (storage.node.accounts.signing_keys).
func signingKeys(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	if ks, err := s.SigningKeys(c); err != nil || len(ks) != 0 {
		t.Fatalf("a fresh backend: %v %v", ks, err)
	}
	for i, id := range []string{"a", "b", "c"} {
		must(t, s.AddSigningKey(c, signin.SigningKey{ID: id, Sealed: []byte{byte(i)}, CreatedAt: now.Add(time.Duration(i) * time.Hour)}, now))
	}
	ks, err := s.SigningKeys(c)
	must(t, err)
	if len(ks) != 3 || ks[0].ID != "c" || ks[2].ID != "a" {
		t.Fatalf("the keys: %+v", ks)
	}
	// A key whose successor came before retire drops the ones before it.
	must(t, s.AddSigningKey(c, signin.SigningKey{ID: "d", Sealed: []byte{3}, CreatedAt: now.Add(3 * time.Hour)}, now.Add(150*time.Minute)))
	ks, err = s.SigningKeys(c)
	must(t, err)
	if len(ks) != 2 || ks[0].ID != "d" || ks[1].ID != "c" {
		t.Fatalf("the keys after retiring: %+v", ks)
	}
}

// expire drops what has expired and keeps an invited account
// (storage.node.accounts.invites).
func expire(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a := newAccount(t, s, "ada", member)
	must(t, s.CreateSession(c, hash("gone"), a.ID, now, now.Add(-time.Minute)))
	must(t, s.CreateSession(c, hash("kept"), a.ID, now, now.Add(time.Hour)))
	invited, err := s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Role: member, Principal: func(id [16]byte) string { return "user:new" },
		Hash: hash("late"), By: "user:root", Expires: now.Add(-time.Minute)})
	must(t, err)
	must(t, s.Expire(c, now))
	_, err = s.Session(c, hash("gone"), now, time.Hour)
	is(t, err, signin.ErrNotFound, "an expired session")
	if _, err := s.Session(c, hash("kept"), now, time.Hour); err != nil {
		t.Fatalf("the session that has not expired: %v", err)
	}
	if _, err := s.Account(c, invited.ID); err != nil {
		t.Fatalf("the invited account went: %v", err)
	}
	_, _, err = s.Invite(c, hash("late"), now)
	is(t, err, signin.ErrNotFound, "the expired invite")
}

// lockout records failed passwords and pauses, and clears them
// (storage.node.accounts.lockout).
func lockout(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a := newAccount(t, s, "ada", member)
	until := now.Add(15 * time.Minute)
	must(t, s.SetFailures(c, a.ID, 5, &until))
	got, err := s.Account(c, a.ID)
	must(t, err)
	if got.Failures != 5 || got.LockedUntil == nil || !got.LockedUntil.Equal(until) {
		t.Fatalf("the pause: %+v", got)
	}
	must(t, s.SignedIn(c, a.ID, now))
	got, err = s.Account(c, a.ID)
	must(t, err)
	if got.Failures != 0 || got.LockedUntil != nil || got.LastSignIn == nil || !got.LastSignIn.Equal(now) {
		t.Fatalf("after signing in: %+v", got)
	}
	must(t, s.SetFailures(c, a.ID, 3, &until))
	mustv[signin.Account](t)(s.Unlock(c, a.ID))
	got, err = s.Account(c, a.ID)
	must(t, err)
	if got.Failures != 0 || got.LockedUntil != nil {
		t.Fatalf("after unlocking: %+v", got)
	}
}

// accounts lists accounts, changes their role and activation, and keeps
// the last administrator and the last credential
// (storage.node.accounts.last_admin, storage.node.accounts.last_credential,
// storage.node.accounts.remove_keeps_record).
func accounts(t *testing.T, s signin.Storage) {
	c := ctx(t)
	a := newAccount(t, s, "ada", admin)
	b := newAccount(t, s, "bob", member)
	list, next, err := s.Accounts(c, signin.AccountQuery{})
	must(t, err)
	if len(list) != 2 || next != "" || list[0].ID == list[1].ID {
		t.Fatalf("the accounts: %+v %q", list, next)
	}
	list, next, err = s.Accounts(c, signin.AccountQuery{Limit: 1, Text: "bo"})
	must(t, err)
	if len(list) != 1 || list[0].ID != b.ID || next != "" {
		t.Fatalf("a search: %+v %q", list, next)
	}
	page, cursor, err := s.Accounts(c, signin.AccountQuery{Limit: 1})
	must(t, err)
	if len(page) != 1 || cursor == "" {
		t.Fatalf("a page: %+v %q", page, cursor)
	}
	more, _, err := s.Accounts(c, signin.AccountQuery{Limit: 1, After: cursor})
	must(t, err)
	if len(more) != 1 || more[0].ID == page[0].ID {
		t.Fatalf("the next page: %+v", more)
	}
	// ada is the last administrator and stays one.
	_, err = s.SetRole(c, a.ID, member, admin)
	is(t, err, signin.ErrPrecondition, "demoting the last administrator")
	_, err = s.SetActive(c, a.ID, false, admin)
	is(t, err, signin.ErrPrecondition, "stopping the last administrator")
	// bob may become one.
	if got, err := s.SetRole(c, b.ID, admin, admin); err != nil || got.Role != admin {
		t.Fatalf("promoting bob: %+v %v", got, err)
	}
	if got, err := s.SetActive(c, a.ID, false, admin); err != nil || got.Active {
		t.Fatalf("stopping ada, now that bob is one: %+v %v", got, err)
	}
	// Activation needs a credential: an invited account has none.
	invited, err := s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Role: member, Principal: func(id [16]byte) string { return "user:new" },
		Hash: hash("inv"), By: "user:root", Expires: time.Now().Add(time.Hour)})
	must(t, err)
	_, err = s.SetActive(c, invited.ID, true, admin)
	is(t, err, signin.ErrPrecondition, "activating an account with no credential")
	// The last credential stays.
	err = s.RemoveCredential(c, b.ID, signin.PasswordID)
	is(t, err, signin.ErrPrecondition, "removing the last credential")
	if err := s.RemoveCredential(c, b.ID, "nosuch"); !errors.Is(err, signin.ErrNotFound) {
		t.Fatalf("removing a missing credential: %v", err)
	}
	// Removing an account keeps its user record, disabled. Ada is active
	// again first, so bob is not the last administrator.
	mustv[signin.Account](t)(s.SetActive(c, a.ID, true, admin))
	must(t, s.Remove(c, b.ID, admin))
	_, err = s.Account(c, b.ID)
	is(t, err, signin.ErrNotFound, "a removed account")
	err = s.Remove(c, b.ID, admin)
	is(t, err, signin.ErrNotFound, "an account removed twice")
}

// passkeys keeps passkeys and records their use
// (storage.node.accounts.passkeys).
func passkeys(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	invited, err := s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Name: "Ada", Role: member,
		Principal: func(id [16]byte) string { return "user:ada" }, Hash: hash("inv"), By: "user:root", Expires: now.Add(time.Hour)})
	must(t, err)
	cred := webauthn.Credential{ID: []byte("credential-one"), PublicKey: []byte("key")}
	_, a, err := s.Redeem(c, hash("inv"), now, signin.Redemption{Name: "Ada", Login: "ada", Passkey: &signin.Passkey{ID: []byte("credential-one"), Name: "Laptop", Credential: cred}})
	must(t, err)
	if a.ID != invited.ID {
		t.Fatalf("the account: %+v", a)
	}
	ps, err := s.Passkeys(c, a.ID)
	must(t, err)
	if len(ps) != 1 || ps[0].Name != "Laptop" || !bytes.Equal(ps[0].ID, []byte("credential-one")) {
		t.Fatalf("the passkeys: %+v", ps)
	}
	// Using it records the sign-in and the passkey's use.
	cred.Authenticator.SignCount = 4
	must(t, s.UsePasskey(c, a.ID, cred, now))
	ps, err = s.Passkeys(c, a.ID)
	must(t, err)
	if ps[0].LastUsed == nil || ps[0].Credential.Authenticator.SignCount != 4 {
		t.Fatalf("after using the passkey: %+v", ps[0])
	}
	creds, err := s.Credentials(c, a.ID)
	must(t, err)
	if len(creds) != 1 || creds[0].Kind != "passkey" || creds[0].Name != "Laptop" {
		t.Fatalf("the credentials: %+v", creds)
	}
	// A second way to sign in lets the first go.
	mustv[signin.Account](t)(s.CreateInvite(c, signin.NewInvite{Kind: signin.KindCredential, Account: a.ID, Hash: hash("more"),
		By: "user:root", Expires: now.Add(time.Hour)}))
	must(t, s.CreateSession(c, hash("session"), a.ID, now, now.Add(time.Hour)))
	_, _, err = s.Redeem(c, hash("more"), now, signin.Redemption{Passkey: &signin.Passkey{ID: []byte("credential-two"), Name: "Phone", Credential: webauthn.Credential{ID: []byte("credential-two")}}})
	must(t, err)
	must(t, s.RemoveCredential(c, a.ID, creds[0].ID))
	ps, err = s.Passkeys(c, a.ID)
	must(t, err)
	if len(ps) != 1 || ps[0].Name != "Phone" {
		t.Fatalf("after adding and removing: %+v", ps)
	}
}

// declaredRoles keeps the last active account of the administering role
// the caller names, whatever the role is called, and keeps any role the
// embedder declares (sign_in.accounts.roles.last_administrator).
func declaredRoles(t *testing.T, s signin.Storage) {
	c := ctx(t)
	const root, ops signin.Role = "root", "ops"
	a := newAccount(t, s, "ada", root)
	b := newAccount(t, s, "bob", ops)
	if a.Role != root || b.Role != ops {
		t.Fatalf("the roles kept: %q %q", a.Role, b.Role)
	}
	// ada is the last active root: she stays one.
	_, err := s.SetRole(c, a.ID, ops, root)
	is(t, err, signin.ErrPrecondition, "demoting the last root")
	_, err = s.SetActive(c, a.ID, false, root)
	is(t, err, signin.ErrPrecondition, "deactivating the last root")
	is(t, s.Remove(c, a.ID, root), signin.ErrPrecondition, "removing the last root")
	// Another role is free to go: the storage knows no role by itself.
	if got, err := s.SetActive(c, b.ID, false, root); err != nil || got.Active {
		t.Fatalf("deactivating an account of another role: %+v %v", got, err)
	}
	mustv[signin.Account](t)(s.SetActive(c, b.ID, true, root))
	// A second root lets the first go.
	if got, err := s.SetRole(c, b.ID, root, root); err != nil || got.Role != root {
		t.Fatalf("promoting bob: %+v %v", got, err)
	}
	if got, err := s.SetActive(c, a.ID, false, root); err != nil || got.Active {
		t.Fatalf("deactivating ada, now that bob is a root: %+v %v", got, err)
	}
	// An inactive root does not count: bob is the last active one.
	_, err = s.SetRole(c, b.ID, ops, root)
	is(t, err, signin.ErrPrecondition, "demoting the only active root")
	is(t, s.Remove(c, b.ID, root), signin.ErrPrecondition, "removing the only active root")
}

// firstAdministrator makes the invite of an administering account while
// none is active, and ends the earlier one
// (sign_in.accounts.invites.first_administrator,
// sign_in.accounts.invites.further_first_invite).
func firstAdministrator(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	first := func(h string) (signin.Account, error) {
		return s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Role: admin, First: true, Principal: func(id [16]byte) string { return "user:" + ids.Hex(id) },
			Hash: hash(h), By: "local", Expires: now.Add(time.Hour)})
	}
	one, err := first("first-1")
	must(t, err)
	if one.Active || one.Role != admin {
		t.Fatalf("the first administrator's account: %+v", one)
	}
	// An invite that is not the first administrator's stays.
	other := mustv[signin.Account](t)(s.CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Role: admin, Principal: func(id [16]byte) string { return "user:" + ids.Hex(id) },
		Hash: hash("other"), By: "user:root", Expires: now.Add(time.Hour)}))
	// Asking again ends the earlier invite with its account.
	two, err := first("first-2")
	must(t, err)
	_, _, err = s.Invite(c, hash("first-1"), now)
	is(t, err, signin.ErrNotFound, "the earlier first invite")
	_, err = s.Account(c, one.ID)
	is(t, err, signin.ErrNotFound, "the earlier first account")
	for _, h := range []string{"first-2", "other"} {
		if _, _, err := s.Invite(c, hash(h), now); err != nil {
			t.Fatalf("the invite %s: %v", h, err)
		}
	}
	list, _, err := s.Accounts(c, signin.AccountQuery{IncludeInactive: true})
	must(t, err)
	if len(list) != 2 {
		t.Fatalf("the accounts after the second ask: %+v", list)
	}
	// Redeeming it makes an active administrator, and then none is asked.
	_, got, err := s.Redeem(c, hash("first-2"), now, signin.Redemption{Name: "Ada", Login: "ada", PasswordHash: "pw"})
	must(t, err)
	if got.ID != two.ID || !got.Active || got.Role != admin {
		t.Fatalf("the redeemed administrator: %+v", got)
	}
	_, err = first("first-3")
	is(t, err, signin.ErrPrecondition, "asking while an administrator is active")
	if _, err := s.Account(c, other.ID); err != nil {
		t.Fatalf("an unrelated invite's account after a refused ask: %v", err)
	}
}

// importAccount keeps an account of another issuer with its subject,
// inactive, and lets its invite set its first credential
// (sign_in.accounts.life.import_keeps_subject).
func importAccount(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	const sub = "281474976710656"
	n := signin.NewImport{ID: ids.OfSubject(sub), ImportedSubject: sub, Principal: "user:" + sub, Name: "Ada Example", Login: "ada@example.test",
		Email: "ada@example.test", Role: "ops", Hash: hash("imp"), By: "local", Expires: now.Add(time.Hour)}
	a, err := s.ImportAccount(c, n)
	must(t, err)
	if a.ID != n.ID || a.Subject() != sub || a.Active || a.Name != "Ada Example" || a.Login != "ada@example.test" || a.Email != "ada@example.test" || a.Role != "ops" {
		t.Fatalf("the imported account: %+v", a)
	}
	// It reads back by its id, and has no credential: nobody signs in yet.
	got, err := s.Account(c, ids.OfSubject(sub))
	must(t, err)
	if got.Subject() != sub {
		t.Fatalf("the account read back: %+v", got)
	}
	if creds, err := s.Credentials(c, a.ID); err != nil || len(creds) != 0 {
		t.Fatalf("the credentials: %+v %v", creds, err)
	}
	_, _, err = s.AccountByLogin(c, "ada@example.test")
	is(t, err, signin.ErrNotFound, "signing in before the invite")
	_, err = s.SetActive(c, a.ID, true, admin)
	is(t, err, signin.ErrPrecondition, "activating an imported account with no credential")
	// Its invite sets the first credential, keeps the name and login, and
	// activates it.
	kind, inv, err := s.Invite(c, hash("imp"), now)
	must(t, err)
	if kind != signin.KindReset || inv.ID != a.ID {
		t.Fatalf("the import's invite: %v %+v", kind, inv)
	}
	_, done, err := s.Redeem(c, hash("imp"), now, signin.Redemption{Name: "Ada Example", Login: "ada@example.test", PasswordHash: "pw"})
	must(t, err)
	if !done.Active || done.Subject() != sub || done.Role != "ops" || done.Login != "ada@example.test" {
		t.Fatalf("the redeemed account: %+v", done)
	}
	byLogin, pw, err := s.AccountByLogin(c, "ada@example.test")
	must(t, err)
	if byLogin.ID != a.ID || byLogin.Subject() != sub || pw != "pw" {
		t.Fatalf("by login: %+v %q", byLogin, pw)
	}
	// A reset of an account that signed in before does not activate what an
	// administrator stopped.
	mustv[signin.Account](t)(s.SetActive(c, a.ID, false, admin))
	mustv[signin.Account](t)(s.CreateInvite(c, signin.NewInvite{Kind: signin.KindReset, Account: a.ID, Hash: hash("again"), By: "user:root", Expires: now.Add(time.Hour)}))
	_, again, err := s.Redeem(c, hash("again"), now, signin.Redemption{PasswordHash: "pw2"})
	must(t, err)
	if again.Active {
		t.Fatalf("a reset activated an account an administrator stopped: %+v", again)
	}
	// An imported account that an administrator stopped before its first
	// credential stays stopped when a reset gives it one; one they did not
	// stop is activated by the link that re-issues a lost invite.
	cy := signin.NewImport{ID: ids.OfSubject("1005"), ImportedSubject: "1005", Principal: "user:1005", Name: "Cy", Login: "cy", Role: member, Hash: hash("cy"), By: "local", Expires: now.Add(time.Hour)}
	di := signin.NewImport{ID: ids.OfSubject("1006"), ImportedSubject: "1006", Principal: "user:1006", Name: "Di", Login: "di", Role: member, Hash: hash("di"), By: "local", Expires: now.Add(time.Hour)}
	for _, n := range []signin.NewImport{cy, di} {
		mustv[signin.Account](t)(s.ImportAccount(c, n))
	}
	mustv[signin.Account](t)(s.SetActive(c, cy.ID, false, admin))
	for _, n := range []signin.NewImport{cy, di} {
		mustv[signin.Account](t)(s.CreateInvite(c, signin.NewInvite{Kind: signin.KindReset, Account: n.ID, Hash: hash("reissue-" + n.Login), By: "user:root", Expires: now.Add(time.Hour)}))
	}
	_, stopped, err := s.Redeem(c, hash("reissue-cy"), now, signin.Redemption{PasswordHash: "pw"})
	must(t, err)
	if stopped.Active {
		t.Fatalf("a reset activated an imported account an administrator stopped: %+v", stopped)
	}
	_, reissued, err := s.Redeem(c, hash("reissue-di"), now, signin.Redemption{PasswordHash: "pw"})
	must(t, err)
	if !reissued.Active {
		t.Fatalf("a reset did not activate an imported account that had no credential: %+v", reissued)
	}
	// A subject that is an id's hex needs no column: it is the id.
	const hexSub = "00112233445566778899aabbccddeeff"
	h := signin.NewImport{ID: ids.OfSubject(hexSub), Principal: "user:" + hexSub, Name: "Bo", Login: "bo", Role: member, Hash: hash("hex"), By: "local", Expires: now.Add(time.Hour)}
	b, err := s.ImportAccount(c, h)
	must(t, err)
	if b.Subject() != hexSub || b.ImportedSubject != "" {
		t.Fatalf("the account with a hex subject: %+v", b)
	}
	// A page that ends on an imported account has the next one: its cursor
	// is the account's id, not the subject it had at the earlier issuer.
	zed, err := s.ImportAccount(c, signin.NewImport{ID: ids.OfSubject("auth0|z"), ImportedSubject: "auth0|z", Principal: "user:auth0|z",
		Name: "Zed", Login: "zed", Role: member, Hash: hash("zed"), By: "local", Expires: now.Add(time.Hour)})
	must(t, err)
	first, seen := a, zed
	if bytes.Compare(seen.ID[:], first.ID[:]) < 0 {
		first, seen = seen, first
	}
	all, _, err := s.Accounts(c, signin.AccountQuery{IncludeInactive: true})
	must(t, err)
	before := ""
	for _, x := range all {
		if x.ID == first.ID {
			break
		}
		before = ids.Hex(x.ID)
	}
	_, next, err := s.Accounts(c, signin.AccountQuery{IncludeInactive: true, After: before, Limit: 1})
	must(t, err)
	if next == "" {
		t.Fatalf("no page after the imported account %+v, which %+v follows", first, seen)
	}
	if _, _, err := s.Accounts(c, signin.AccountQuery{IncludeInactive: true, After: next}); err != nil {
		t.Fatalf("the page after the imported account %s: %v", first.Subject(), err)
	}
}

// uniqueSubjects refuses a login that another account has and a subject
// that any account has had, removed ones too
// (sign_in.accounts.life.unique_logins).
func uniqueSubjects(t *testing.T, s signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	imp := func(sub, login, h string) signin.NewImport {
		return signin.NewImport{ID: ids.OfSubject(sub), ImportedSubject: sub, Principal: "user:" + sub, Name: "Ada", Login: login, Role: member,
			Hash: hash(h), By: "local", Expires: now.Add(time.Hour)}
	}
	adm := newAccount(t, s, "root", admin)
	a, err := s.ImportAccount(c, imp("1001", "ada", "i1"))
	must(t, err)
	// The same subject twice, with or without another login.
	_, err = s.ImportAccount(c, imp("1001", "ada", "i2"))
	is(t, err, signin.ErrSubjectTaken, "the subject twice")
	_, err = s.ImportAccount(c, imp("1001", "someone", "i3"))
	is(t, err, signin.ErrSubjectTaken, "the subject with another login")
	is(t, err, signin.ErrTaken, "a subject taken is a kind of taken")
	// The login of an account that is not removed.
	_, err = s.ImportAccount(c, imp("1002", "ada", "i4"))
	is(t, err, signin.ErrTaken, "the login of another account")
	if errors.Is(err, signin.ErrSubjectTaken) {
		t.Fatalf("a login taken is not a subject taken: %v", err)
	}
	_, err = s.ImportAccount(c, imp("1003", "root", "i5"))
	is(t, err, signin.ErrTaken, "the login of an invited account")
	// A subject that is the hex of an account's id is that account's.
	hexSub := ids.Hex(adm.ID)
	_, err = s.ImportAccount(c, signin.NewImport{ID: ids.OfSubject(hexSub), Principal: "user:" + hexSub, Name: "X", Login: "x", Role: member, Hash: hash("i6"), By: "local", Expires: now.Add(time.Hour)})
	is(t, err, signin.ErrSubjectTaken, "the hex of an account's id")
	// A removed account frees its login but keeps its subject.
	must(t, s.Remove(c, a.ID, admin))
	_, err = s.ImportAccount(c, imp("1001", "ada2", "i7"))
	is(t, err, signin.ErrSubjectTaken, "the subject of a removed account")
	if _, err := s.ImportAccount(c, imp("1004", "ada", "i8")); err != nil {
		t.Fatalf("the login of a removed account: %v", err)
	}
}

// restart keeps the accounts when the backend opens again
// (storage.conformance.restart_checks).
func restart(t *testing.T, open func() signin.Storage) {
	c := ctx(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a, err := open().CreateInvite(c, signin.NewInvite{Kind: signin.KindInvite, Role: member, Principal: func(id [16]byte) string { return "user:ada" },
		Hash: hash("inv"), By: "user:root", Expires: now.Add(time.Hour)})
	must(t, err)
	_, _, err = open().Redeem(c, hash("inv"), now, signin.Redemption{Name: "Ada", Login: "ada", PasswordHash: "pw"})
	must(t, err)
	got, pw, err := open().AccountByLogin(c, "ada")
	must(t, err)
	if got.ID != a.ID || pw != "pw" {
		t.Fatalf("after opening again: %+v %q", got, pw)
	}
	if err := open().Ping(c); err != nil {
		t.Fatalf("the backend does not answer: %v", err)
	}
}
