package main

import (
	"slices"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/heron/internal/units"
)

// The language server must check and render as the binary does: every lint,
// renderer and prose provider the binary registers, it registers too. What it
// leaves out runs only in commands: generators, funcs a task calls, record
// kinds, project checks and setup steps.
func TestChecksAsTheBinaryDoes(t *testing.T) {
	full, lean := registry.New(), registry.New()
	for _, register := range units.All {
		register(full)
	}
	for _, register := range languageUnits {
		register(lean)
	}
	same := func(what string, names func(*registry.Registry) []string) {
		t.Helper()
		if want, got := names(full), names(lean); !slices.Equal(want, got) {
			t.Errorf("%s: the binary registers %v, the language server %v", what, want, got)
		}
	}
	same("lints", func(r *registry.Registry) (out []string) {
		for _, l := range r.Lints() {
			out = append(out, l.Name)
		}
		return
	})
	same("renderers", func(r *registry.Registry) (out []string) {
		for _, x := range r.Renderers() {
			out = append(out, x.Kind)
		}
		return
	})
	same("prose providers", func(r *registry.Registry) (out []string) {
		for _, p := range r.ProseProviders() {
			out = append(out, p.Name)
		}
		return
	})
}
