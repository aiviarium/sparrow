package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/check"
	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/fixtures"
	"github.com/aiviarium/sparrow/go/lang/project"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/specmodel"
	"github.com/aiviarium/sparrow/heron/internal/units"
)

// TestHelpIsTheSpec proves that `heron help <command>` prints, for every
// command the binary registers, the usage line the spec's declaration of
// the command derives from its parameters, and that every command the
// spec declares is registered, but `heron help`, which the command line
// answers itself. A command with subcommands shows theirs, joined by |.
func TestHelpIsTheSpec(t *testing.T) {
	r := registry.New()
	for _, register := range units.All {
		register(r)
	}
	entry, err := fixtures.SpecEntry(filepath.Join("..", ".."))
	if err != nil {
		t.Skip(err)
	}
	id, _ := resolve.Canonical(entry)
	res := check.NewSession().Check(id)
	cliNode := res.Tree.Find("sparrow.heron.tools.cli")
	if cliNode == nil {
		t.Fatal("the spec has no cli scope")
	}
	declared := map[string]bool{}
	for _, n := range cliNode.Children {
		if project.KindPath(res.Checker, n) != "spec.command" {
			continue
		}
		name := strings.TrimPrefix(specmodel.CommandName(n), "heron ")
		declared[name] = true
		if name == "help" {
			continue
		}
		c := r.Command(name)
		if c == nil {
			t.Errorf("the spec declares heron %s, which the binary doesn't register", name)
			continue
		}
		want := specmodel.CommandUsage(res.Checker, n)
		var subs []string
		for _, ch := range n.Children {
			if project.KindPath(res.Checker, ch) == "spec.command" {
				subs = append(subs, strings.TrimPrefix(specmodel.CommandUsage(res.Checker, ch), "heron "+name+" "))
			}
		}
		if len(subs) > 0 {
			want = "heron " + name + " " + strings.Join(subs, " | ")
		}
		var out, errb bytes.Buffer
		env := &registry.Env{Dir: t.TempDir(), Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb}
		if code := langcli.Main(r, []string{"help", name}, env); code != 0 {
			t.Errorf("heron help %s: exit %d", name, code)
		}
		if got := strings.SplitN(out.String(), "\n", 2)[0]; got != "usage: "+want {
			t.Errorf("heron help %s prints %q, and the spec derives %q", name, got, "usage: "+want)
		}
	}
	for _, c := range r.Commands() {
		if !declared[c.Name] {
			t.Errorf("the binary registers heron %s, which the spec doesn't declare", c.Name)
		}
	}
}
