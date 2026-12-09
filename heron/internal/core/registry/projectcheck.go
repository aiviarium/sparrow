package registry

import (
	"fmt"
	"sort"

	"github.com/aiviarium/sparrow/heron/internal/core/diag"
)

// ProjectCheck is a check over the working folder that a command runs after
// the tree checks, such as reporting files a generator left stale. It's for
// the command line alone: the language server reports the tree's
// diagnostics and never runs these.
type ProjectCheck struct {
	Name    string
	Summary string
	Run     func(env *Env) diag.List
}

// AddProjectCheck registers a project check by name.
func (r *Registry) AddProjectCheck(c ProjectCheck) error {
	if c.Name == "" || c.Run == nil {
		return fmt.Errorf("registry: a project check needs a name and a Run function")
	}
	if r.checks == nil {
		r.checks = map[string]*ProjectCheck{}
	}
	if _, dup := r.checks[c.Name]; dup {
		return fmt.Errorf("registry: project check %q is registered twice", c.Name)
	}
	r.checks[c.Name] = &c
	return nil
}

// MustAddProjectCheck is AddProjectCheck for registrations at start-up.
func (r *Registry) MustAddProjectCheck(c ProjectCheck) {
	if err := r.AddProjectCheck(c); err != nil {
		panic(err)
	}
}

// ProjectChecks returns every registered project check, sorted by name.
func (r *Registry) ProjectChecks() []*ProjectCheck {
	out := make([]*ProjectCheck, 0, len(r.checks))
	for _, c := range r.checks {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
