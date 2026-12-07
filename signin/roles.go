package signin

import (
	"fmt"
	"slices"
)

// RoleDef declares a role: its name, and the groups its accounts are in,
// which the groups claim of their tokens lists.
type RoleDef struct {
	Name   Role
	Groups []string
}

// Roles are the roles an embedder declares for its accounts
// (sign_in.accounts.roles.declared_roles).
type Roles struct {
	Defs []RoleDef
	// Administrator is the role that administers accounts: the last
	// active account of it stays (sign_in.accounts.roles.last_administrator).
	Administrator Role
	// Default is the role an invite gives unless it names another.
	Default Role
}

// check refuses roles that cannot work: none, a name twice, a role with no
// name or a group with none, or an administering or default role that is
// not declared.
func (r Roles) check() error {
	if len(r.Defs) == 0 {
		return fmt.Errorf("no roles are declared")
	}
	seen := map[Role]bool{}
	for _, d := range r.Defs {
		if d.Name == "" {
			return fmt.Errorf("a role has no name")
		}
		if seen[d.Name] {
			return fmt.Errorf("the role %q is declared twice", d.Name)
		}
		seen[d.Name] = true
		if slices.Contains(d.Groups, "") {
			return fmt.Errorf("the role %q has a group with no name", d.Name)
		}
	}
	if !seen[r.Administrator] {
		return fmt.Errorf("the administering role %q is not declared", r.Administrator)
	}
	if !seen[r.Default] {
		return fmt.Errorf("the default role %q is not declared", r.Default)
	}
	return nil
}

// has says whether role is declared.
func (r Roles) has(role Role) bool {
	return slices.ContainsFunc(r.Defs, func(d RoleDef) bool { return d.Name == role })
}

// Groups are what the groups claim says for role. A role that is not
// declared, such as one an embedder dropped after accounts had it, puts
// its accounts in no group.
func (r Roles) Groups(role Role) []string {
	for _, d := range r.Defs {
		if d.Name == role {
			return append([]string{}, d.Groups...)
		}
	}
	return []string{}
}
