package signintest_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/signin"
	"github.com/aiviarium/sparrow/signin/sqlitestore"
)

// signedIn redeems an invite in a browser, signs in with code and PKCE
// through Sparrow's client, and answers the client, its tokens and the hub's
// view of the access token, with its groups sorted.
func (e *env) signedIn(link, name, password string) (*client.OIDC, *client.Tokens, *web.Login) {
	e.t.Helper()
	b := e.browser()
	if res, body := b.redeem(link, name, password); res.StatusCode != 200 {
		e.t.Fatalf("redeeming the invite: %d %s", res.StatusCode, body)
	}
	c, errs := e.oidc(b)
	tok, err := c.AuthCode(e.ctx)
	if err != nil {
		e.t.Fatal(err)
	}
	if err := <-errs; err != nil {
		e.t.Fatal(err)
	}
	l, err := e.hubLogin(e.hubAuth(), tok.AccessToken)
	if err != nil {
		e.t.Fatalf("the hub refuses the token: %v", err)
	}
	slices.Sort(l.Groups)
	return c, tok, l
}

// groups are the hub's groups of the issuer's group names, in the order the
// hub gives them.
func groups(ns ...string) []string {
	var out []string
	for _, n := range ns {
		out = append(out, names.IssuerGroup(issuerID, n))
	}
	slices.Sort(out)
	return out
}

// The embedder declares the roles, each role puts its groups in the groups
// claim, and an invite gives the default role unless it names another
// (sign_in.accounts.roles.declared_roles, sign_in.protocol.tokens.groups_claim).
func TestDeclaredRoles(t *testing.T) {
	e := newEnv(t)
	for _, tc := range []struct {
		role signin.Role
		want []string
	}{
		{admin, groups("admin", "member")},
		{ops, groups("ops", "member")},
		{member, groups("member")},
	} {
		in, err := e.iss.Invite(e.ctx, signin.Invitation{Role: tc.role, Name: string(tc.role), By: "local"})
		if err != nil {
			t.Fatal(err)
		}
		if in.Account.Role != tc.role {
			t.Fatalf("the invited role: %q, want %q", in.Account.Role, tc.role)
		}
		_, _, l := e.signedIn(in.Link, "Person "+string(tc.role), "a long enough secret")
		if !slices.Equal(l.Groups, tc.want) {
			t.Errorf("the groups of %s: %v, want %v", tc.role, l.Groups, tc.want)
		}
	}

	// An invite without a role gives the default one.
	in, err := e.iss.Invite(e.ctx, signin.Invitation{By: "local"})
	if err != nil || in.Account.Role != member {
		t.Fatalf("an invite without a role: %+v %v", in.Account, err)
	}
	// Only declared roles are given.
	if _, err := e.iss.Invite(e.ctx, signin.Invitation{Role: "root", By: "local"}); !errors.Is(err, signin.ErrInvalid) {
		t.Fatalf("an invite of a role that is not declared: %v", err)
	}
	if _, err := e.iss.SetRole(e.ctx, in.Account.ID, "root"); !errors.Is(err, signin.ErrInvalid) {
		t.Fatalf("changing to a role that is not declared: %v", err)
	}
	if a, err := e.iss.SetRole(e.ctx, in.Account.ID, ops); err != nil || a.Role != ops {
		t.Fatalf("changing to ops: %+v %v", a, err)
	}
}

// The provider refuses roles that cannot work.
func TestRolesRefused(t *testing.T) {
	for name, roles := range map[string]signin.Roles{
		"none":                                  {},
		"a role with no name":                   {Defs: []signin.RoleDef{{Name: "", Groups: []string{"g"}}}},
		"the same role twice":                   {Defs: []signin.RoleDef{{Name: "a"}, {Name: "a"}}, Administrator: "a", Default: "a"},
		"an administrator that is not declared": {Defs: []signin.RoleDef{{Name: "a"}}, Administrator: "b", Default: "a"},
		"a default that is not declared":        {Defs: []signin.RoleDef{{Name: "a"}}, Administrator: "a", Default: "b"},
		"a group with no name":                  {Defs: []signin.RoleDef{{Name: "a", Groups: []string{""}}}, Administrator: "a", Default: "a"},
	} {
		t.Run(name, func(t *testing.T) {
			db := openDB(t)
			if err := sqlitestore.Migrate(t.Context(), db); err != nil {
				t.Fatal(err)
			}
			_, err := signin.New(t.Context(), signin.Options{Storage: sqlitestore.Storage{DB: db}, Sealer: newSealer(t), Issuer: "https://example.com:8443",
				IssuerID: issuerID, ClientID: clientID, Passwords: true, Roles: roles})
			if err == nil || !strings.Contains(err.Error(), "Options.Roles") {
				t.Fatalf("New with %s: %v", name, err)
			}
		})
	}
}

// The role the embedder says administers accounts is the one whose last
// active account stays, whatever it is called
// (sign_in.accounts.roles.last_administrator).
func TestLastAdministratorIsDeclared(t *testing.T) {
	e := newEnvWith(t, func(o *signin.Options) { o.Roles.Administrator = ops })
	boss := e.account(ops, "Bo Boss", "a long enough secret")
	// Accounts of the role admin administer nothing here, so they come and go.
	other := e.account(admin, "Ad Other", "a long enough secret")
	if _, err := e.iss.SetRole(e.ctx, boss.ID, member); !errors.Is(err, signin.ErrPrecondition) {
		t.Fatalf("demoting the last administrator: %v", err)
	}
	if _, err := e.iss.SetActive(e.ctx, boss.ID, false); !errors.Is(err, signin.ErrPrecondition) {
		t.Fatalf("deactivating the last administrator: %v", err)
	}
	if err := e.iss.Remove(e.ctx, boss.ID); !errors.Is(err, signin.ErrPrecondition) {
		t.Fatalf("removing the last administrator: %v", err)
	}
	if _, err := e.iss.SetActive(e.ctx, other.ID, false); err != nil {
		t.Fatalf("deactivating an account of another role: %v", err)
	}
	if err := e.iss.Remove(e.ctx, other.ID); err != nil {
		t.Fatalf("removing an account of another role: %v", err)
	}
}

// The embedder asks for the first administrator's invite while none is
// active. Asking again ends the earlier invite, and asking once an
// administrator is active is refused
// (sign_in.accounts.invites.first_administrator).
func TestFirstAdministrator(t *testing.T) {
	e := newEnv(t)
	first, err := e.iss.FirstAdministrator(e.ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := e.iss.FirstAdministrator(e.ctx, "ada@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if first == second || !strings.HasPrefix(second, e.base+"/invite#") {
		t.Fatalf("the links: %q %q", first, second)
	}
	// The earlier invite is ended, with its account.
	if res, _ := e.browser().redeem(first, "Ada Example", "a long enough secret"); res.StatusCode != 404 {
		t.Fatalf("redeeming the earlier invite: %d", res.StatusCode)
	}
	list, _, err := e.iss.Accounts(e.ctx, signin.AccountQuery{IncludeInactive: true})
	if err != nil || len(list) != 1 || list[0].Role != admin || list[0].Active {
		t.Fatalf("the accounts after asking twice: %+v %v", list, err)
	}
	// The latest makes an administrator, who signs in with the hub's admin group.
	_, _, l := e.signedIn(second, "Ada Example", "a long enough secret")
	if !slices.Contains(l.Groups, names.IssuerGroup(issuerID, "admin")) {
		t.Fatalf("the first administrator's groups: %v", l.Groups)
	}
	// The e-mail address the embedder gave signs in as the login does.
	if list, _, _ := e.iss.Accounts(e.ctx, signin.AccountQuery{}); len(list) != 1 || list[0].Email != "ada@example.test" {
		t.Fatalf("the first administrator: %+v", list)
	}
	if _, body := signInPost(e.browser(), "ada@example.test", "a long enough secret"); !strings.Contains(body, "Signed in") {
		t.Fatalf("signing in with the e-mail address: %s", body)
	}
	if _, err := e.iss.FirstAdministrator(e.ctx, ""); !errors.Is(err, signin.ErrPrecondition) {
		t.Fatalf("asking while an administrator is active: %v", err)
	}
	if list, _, _ := e.iss.Accounts(e.ctx, signin.AccountQuery{IncludeInactive: true}); len(list) != 1 {
		t.Fatalf("the accounts after a refused ask: %+v", list)
	}
}

// An imported account keeps the subject it had, so the hub's principal of
// the person stays, and its invite sets its first credential
// (sign_in.accounts.life.import_keeps_subject).
func TestImport(t *testing.T) {
	e := newEnv(t)
	const sub = "281474976710656"
	in, err := e.iss.Import(e.ctx, signin.ImportedAccount{Subject: sub, Name: "Ada Example", Login: " Ada@Example.test ", Email: "ada@example.test", Role: ops, By: "local"})
	if err != nil {
		t.Fatal(err)
	}
	a := in.Account
	if a.Active || a.Subject() != sub || a.Login != "ada@example.test" || a.Name != "Ada Example" || a.Role != ops || a.Email != "ada@example.test" {
		t.Fatalf("the imported account: %+v", a)
	}
	principal := names.PersonPrincipal(issuerID, sub)
	if e.iss.Principal(a) != principal {
		t.Fatalf("the principal: %q, want %q", e.iss.Principal(a), principal)
	}
	if id, ok := e.iss.AccountOf(principal); !ok || id != a.ID {
		t.Fatalf("the account of the principal: %x %v", id, ok)
	}
	store := sqlitestore.Storage{DB: e.db}
	if _, _, err := store.AccountByLogin(e.ctx, "ada@example.test"); !errors.Is(err, signin.ErrNotFound) {
		t.Fatalf("signing in before the invite: %v", err)
	}
	if creds, err := e.iss.Credentials(e.ctx, a.ID); err != nil || len(creds) != 0 {
		t.Fatalf("the credentials before the invite: %+v %v", creds, err)
	}

	// The invite sets the first credential and activates; the name the form
	// would take is the account's own.
	c, tok, l := e.signedIn(in.Link, "Somebody Else", "a long enough secret")
	if l.Principal != principal || !slices.Equal(l.Groups, groups("ops", "member")) {
		t.Fatalf("the hub's login: %+v, want %s", l, principal)
	}
	got, err := e.iss.Account(e.ctx, a.ID)
	if err != nil || !got.Active || got.Name != "Ada Example" || got.Login != "ada@example.test" || got.Subject() != sub {
		t.Fatalf("the redeemed account: %+v %v", got, err)
	}
	// A refreshed token is the same person.
	next, err := c.Refresh(e.ctx, tok)
	if err != nil {
		t.Fatal(err)
	}
	if l2, err := e.hubLogin(e.hubAuth(), next.AccessToken); err != nil || l2.Principal != principal {
		t.Fatalf("the refreshed login: %+v %v", l2, err)
	}
	// And the person signs in with the password the invite set.
	b := e.browser()
	if res, body := signInPost(b, "ada@example.test", "a long enough secret"); res.StatusCode != 200 {
		t.Fatalf("signing in with the password: %d %s", res.StatusCode, body)
	}

	// The audit has the import.
	if !slices.Contains(e.audit.actions(), "signin.import") {
		t.Errorf("the audit has no signin.import: %v", e.audit.actions())
	}

	// A subject that is an id's hex is that id, and one with characters a
	// principal encodes is found again from its principal.
	for _, sub := range []string{"00112233445566778899aabbccddeeff", "auth0|a/b c"} {
		in, err := e.iss.Import(e.ctx, signin.ImportedAccount{Subject: sub, Login: "login-" + sub[:3], Role: member, By: "local"})
		if err != nil {
			t.Fatal(err)
		}
		if in.Account.Subject() != sub || in.Account.Name != "login-"+sub[:3] {
			t.Fatalf("the account imported with %q: %+v", sub, in.Account)
		}
		if id, ok := e.iss.AccountOf(names.PersonPrincipal(issuerID, sub)); !ok || id != in.Account.ID {
			t.Fatalf("the account of %q: %x %v", sub, id, ok)
		}
	}
}

// An import refuses a login another account has and a subject any account
// has had, and values that cannot be kept
// (sign_in.accounts.life.unique_logins).
func TestImportRefusals(t *testing.T) {
	e := newEnv(t)
	imp := func(sub, login string, role signin.Role) (signin.Invited, error) {
		return e.iss.Import(e.ctx, signin.ImportedAccount{Subject: sub, Name: "Ada", Login: login, Role: role, By: "local"})
	}
	first, err := imp("1001", "ada", member)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := imp("1001", "ada-2", member); !errors.Is(err, signin.ErrSubjectTaken) || !errors.Is(err, signin.ErrTaken) {
		t.Fatalf("the subject twice: %v", err)
	}
	if _, err := imp("1002", "ada", member); !errors.Is(err, signin.ErrTaken) || errors.Is(err, signin.ErrSubjectTaken) {
		t.Fatalf("the login of another account: %v", err)
	}
	// A login that an invited account took.
	e.account(admin, "Root Person", "a long enough secret")
	if _, err := imp("1003", "root person", member); !errors.Is(err, signin.ErrTaken) {
		t.Fatalf("the login of an account that signed up: %v", err)
	}
	// A removed account frees its login and keeps its subject.
	if err := e.iss.Remove(e.ctx, first.Account.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := imp("1001", "ada-3", member); !errors.Is(err, signin.ErrSubjectTaken) {
		t.Fatalf("the subject of a removed account: %v", err)
	}
	if _, err := imp("1004", "ada", member); err != nil {
		t.Fatalf("the login of a removed account: %v", err)
	}
	for name, in := range map[string]signin.ImportedAccount{
		"no subject":                  {Login: "x", Role: member},
		"a subject with a control":    {Subject: "a\nb", Login: "x", Role: member},
		"no login":                    {Subject: "2001", Role: member},
		"a role that is not declared": {Subject: "2002", Login: "y", Role: "root"},
		"a name that is too long":     {Subject: "2003", Login: "z", Name: strings.Repeat("n", 101), Role: member},
	} {
		if _, err := e.iss.Import(e.ctx, in); !errors.Is(err, signin.ErrInvalid) {
			t.Errorf("an import with %s: %v", name, err)
		}
	}
}

// An administrator's reset of an imported account's sign-in, which was
// never set, sets the first credential too, for an operator who lost the
// import's invite.
func TestResetOfAnImportedAccount(t *testing.T) {
	e := newEnv(t)
	in, err := e.iss.Import(e.ctx, signin.ImportedAccount{Subject: "3001", Name: "Cy Example", Login: "cy", Role: member, By: "local"})
	if err != nil {
		t.Fatal(err)
	}
	reset, err := e.iss.Reset(e.ctx, in.Account.ID, "local")
	if err != nil {
		t.Fatal(err)
	}
	if res, _ := e.browser().redeem(in.Link, "", "a long enough secret"); res.StatusCode != 404 {
		t.Fatalf("the import's link after the reset: %d", res.StatusCode)
	}
	_, _, l := e.signedIn(reset.Link, "", "another long secret")
	if l.Principal != names.PersonPrincipal(issuerID, "3001") {
		t.Fatalf("the login after the reset: %+v", l)
	}
}

// Roles answers the groups of a role, none for a role it does not declare.
func TestRolesGroups(t *testing.T) {
	if got := testRoles.Groups(ops); !slices.Equal(got, []string{"ops", "member"}) {
		t.Fatalf("the groups of ops: %v", got)
	}
	got := testRoles.Groups("root")
	if got == nil || len(got) != 0 {
		t.Fatalf("the groups of a role that is not declared: %#v", got)
	}
	testRoles.Groups(ops)[0] = "changed"
	if testRoles.Groups(ops)[0] != "ops" {
		t.Fatal("the groups share the declaration's memory")
	}
}
