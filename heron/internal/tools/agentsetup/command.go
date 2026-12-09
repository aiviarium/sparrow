package agentsetup

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/check"
	"github.com/aiviarium/sparrow/heron/internal/core/diag"
	"github.com/aiviarium/sparrow/heron/internal/core/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/tools/agents"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
)

// Register installs `heron agents` and the `heron check` staleness hook.
func Register(r *registry.Registry) {
	r.MustAddCommand(registry.Command{
		Name:    "agents",
		Summary: "Writes the AGENTS.md, skills, context and MCP files coding agents read",
		Usage:   "[--entry file] [--profile name] [--agent list] [--level name] [--pack ids] [--yes] [--check]",
		Run:     func(env *registry.Env, args []string) int { return command(env, args) },
	})
	r.MustAddProjectCheck(registry.ProjectCheck{
		Name:    "agents",
		Summary: "Reports files heron agents generated that are stale or edited by hand",
		Run:     func(env *registry.Env) diag.List { return StaleDiagnostics(env.Dir) },
	})
}

func command(env *registry.Env, args []string) int {
	fs := flag.NewFlagSet("agents", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	entry := fs.String("entry", ".", "the entry point: a file, or a folder's index.heron")
	profile := fs.String("profile", "", "the profile to read the tree in, default when empty")
	agentList := fs.String("agent", "", "the agents to set up, comma-separated")
	level := fs.String("level", "", "the guidance level of the projection")
	pack := fs.String("pack", "", "the stable ids of the nodes whose context packs to write, comma-separated")
	yes := fs.Bool("yes", false, "write the committed files without asking")
	checkOnly := fs.Bool("check", false, "write nothing and exit 1 when a file would change")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(env.Stderr, "heron agents: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	levelSet, packSet, profileSet := false, false, false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "level":
			levelSet = true
		case "pack":
			packSet = true
		case "profile":
			profileSet = true
		}
	})
	if *level != "" {
		if _, err := agents.ParseLevel(*level); err != nil {
			fmt.Fprintln(env.Stderr, "heron agents:", err)
			return 2
		}
	}
	old, _, err := ReadManifest(env.Dir)
	if err != nil {
		fmt.Fprintln(env.Stderr, "heron agents:", err)
		return 1
	}
	term := isTerminal(env)
	reader := bufio.NewScanner(env.Stdin)
	chosen, err := chooseAgents(env, reader, term, *agentList, old)
	if err != nil {
		fmt.Fprintln(env.Stderr, "heron agents:", err)
		return 2
	}
	if !profileSet && old != nil {
		*profile = old.Profile
	}
	in, session, diags, err := loadTree(env.Dir, *entry, *profile)
	if err != nil {
		fmt.Fprintln(env.Stderr, "heron agents:", err)
		return 3
	}
	if diags.HasErrors() {
		for _, d := range diags {
			if d.Severity == diag.Error {
				fmt.Fprintln(env.Stderr, "heron agents:", diag.Format(d, session.Pos))
			}
		}
		return 3
	}
	in.Agents = chosen
	in.CopyLinks = runtime.GOOS == "windows"
	in.Level = *level
	if !levelSet && old != nil {
		in.Level = old.Level
	}
	in.Packs = splitList(*pack)
	if !packSet && old != nil {
		in.Packs = old.Packs
	}
	in.Warn = func(msg string) { fmt.Fprintln(env.Stderr, "heron agents: "+msg) }

	p, err := compute(*in)
	if err != nil {
		fmt.Fprintln(env.Stderr, "heron agents:", err)
		var noNode *docs.NoNodeError
		if errors.As(err, &noNode) {
			if !packSet && len(in.Packs) > 0 {
				fmt.Fprintf(env.Stderr, "heron agents: the saved pack %s comes from %s; choose another with --pack, or drop it with --pack \"\"\n", strings.Join(in.Packs, ","), ManifestPath)
			}
			return 2
		}
		return 1
	}
	for _, f := range p.tracked(env.Dir) {
		fmt.Fprintf(env.Stderr, "heron agents: agents-tracked: %s is generated; untrack it with git rm --cached %s\n", f, f)
	}

	var managed, generated []Change
	var manifest *Change
	for _, c := range p.changes {
		switch {
		case c.Managed():
			managed = append(managed, c)
		case c.Kind == KindManifest:
			manifest = &c
		default:
			generated = append(generated, c)
		}
	}
	if *checkOnly {
		for _, c := range managed {
			env.Stdout.Write(UnifiedDiff(c.Path, c.Old, c.New))
		}
		for _, c := range generated {
			fmt.Fprintln(env.Stdout, c.Path)
		}
		if manifest != nil {
			fmt.Fprintln(env.Stdout, manifest.Path, "(manifest)")
		}
		if len(p.changes) == 0 {
			fmt.Fprintln(env.Stdout, "up to date")
			return 0
		}
		return 1
	}
	written := 0
	for _, c := range generated {
		if err := apply(env.Dir, c); err != nil {
			fmt.Fprintln(env.Stderr, "heron agents:", err)
			return 1
		}
		written++
	}
	if written > 0 {
		fmt.Fprintf(env.Stdout, "wrote %d generated files\n", written)
	}
	var deletes []string
	for _, c := range generated {
		if c.Kind == KindDelete {
			deletes = append(deletes, c.Path)
		}
	}
	prune(env.Dir, deletes)
	if len(managed) > 0 {
		for _, c := range managed {
			env.Stdout.Write(UnifiedDiff(c.Path, c.Old, c.New))
		}
		write := *yes
		if !write {
			if !term || !confirm(env, reader) {
				p.keepUnwritten(managed)
				if code := p.writeManifest(env); code != 0 {
					return code
				}
				return 1
			}
			write = true
		}
		if write {
			for _, c := range managed {
				if err := apply(env.Dir, c); err != nil {
					fmt.Fprintln(env.Stderr, "heron agents:", err)
					return 1
				}
			}
		}
	}
	if code := p.writeManifest(env); code != 0 {
		return code
	}
	if len(p.changes) == 0 {
		fmt.Fprintln(env.Stdout, "up to date")
	}
	return 0
}

// tracked are the generated paths git tracks, sorted. Without git, none.
func (p *planState) tracked(dir string) []string {
	cmd := exec.Command("git", "-C", dir, "ls-files", "-z")
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	have := map[string]bool{}
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			have[f] = true
		}
	}
	var found []string
	for f := range p.generated {
		if have[f] {
			found = append(found, f)
		}
	}
	sort.Strings(found)
	return found
}

// writeManifest writes the manifest as it now stands, and is the command's
// last step when it leaves managed entries unchanged.
func (p *planState) writeManifest(env *registry.Env) int {
	data, err := p.manifest.Marshal()
	if err != nil {
		fmt.Fprintln(env.Stderr, "heron agents:", err)
		return 1
	}
	full := filepath.Join(p.in.Dir, filepath.FromSlash(ManifestPath))
	old, _ := os.ReadFile(full)
	if bytes.Equal(old, data) {
		return 0
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		fmt.Fprintln(env.Stderr, "heron agents:", err)
		return 1
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		fmt.Fprintln(env.Stderr, "heron agents:", err)
		return 1
	}
	return 0
}

// splitList splits a comma-separated list of ids, dropping empty entries.
func splitList(list string) []string {
	var out []string
	for _, f := range strings.Split(list, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// isTerminal reports whether the command's input is a terminal.
func isTerminal(env *registry.Env) bool {
	f, ok := env.Stdin.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// chooseAgents reads --agent, else the manifest's agents, else prompts in a
// terminal, else the detected agents, else the default pair.
func chooseAgents(env *registry.Env, in *bufio.Scanner, term bool, flagValue string, m *Manifest) ([]string, error) {
	if flagValue != "" {
		return ParseAgents(flagValue)
	}
	if m != nil && len(m.Agents) > 0 {
		return append([]string(nil), m.Agents...), nil
	}
	if !term {
		if detected := Detect(env.Dir); len(detected) > 0 {
			return detected, nil
		}
		return append([]string(nil), DefaultAgents...), nil
	}
	preselected := Detect(env.Dir)
	if len(preselected) == 0 {
		preselected = DefaultAgents
	}
	return promptAgents(env, in, preselected)
}

// promptAgents lists the targets and toggles the numbers a person types.
func promptAgents(env *registry.Env, in *bufio.Scanner, preselected []string) ([]string, error) {
	selected := map[string]bool{}
	for _, name := range preselected {
		selected[name] = true
	}
	fmt.Fprintln(env.Stderr, "Agents:")
	for i, t := range Targets {
		mark := " "
		if selected[t.Name] {
			mark = "x"
		}
		fmt.Fprintf(env.Stderr, "  %d. [%s] %s\n", i+1, mark, t.Name)
	}
	fmt.Fprintln(env.Stderr, "Numbers to toggle, Enter to accept.")
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "" {
			break
		}
		n, err := strconv.Atoi(line)
		if err != nil || n < 1 || n > len(Targets) {
			fmt.Fprintln(env.Stderr, "heron agents: type a number from 1 to 4, or Enter")
			continue
		}
		name := Targets[n-1].Name
		selected[name] = !selected[name]
	}
	var out []string
	for _, t := range Targets {
		if selected[t.Name] {
			out = append(out, t.Name)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no agent selected")
	}
	return out, nil
}

// confirm asks whether to write the changes.
func confirm(env *registry.Env, in *bufio.Scanner) bool {
	fmt.Fprint(env.Stderr, "Apply these changes? [y/N] ")
	if !in.Scan() {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(in.Text())) {
	case "y", "yes":
		return true
	}
	return false
}

// loadTree checks the entry point and returns the input a plan reads.
func loadTree(dir, entry, profile string) (*Input, *check.Session, diag.List, error) {
	if entry == "" {
		entry = "."
	}
	p := entry
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	if st, err := os.Stat(p); err == nil && st.IsDir() {
		p = filepath.Join(p, "index.heron")
	}
	if _, err := os.Stat(p); err != nil {
		return nil, nil, nil, fmt.Errorf("no entry point %s", entry)
	}
	id, err := resolve.Canonical(p)
	if err != nil {
		return nil, nil, nil, err
	}
	s := check.NewSession()
	s.Resolver.Profile = profile
	res := s.Check(id)
	if res.Tree == nil || res.Tree.Entry == nil {
		return nil, s, res.Diags, fmt.Errorf("can't load %s", entry)
	}
	res.Complete()
	display := entry
	if st, err := os.Stat(p); err == nil && !st.IsDir() {
		if rel, err := filepath.Rel(dir, p); err == nil {
			display = filepath.ToSlash(rel)
		}
	} else if entry == "." || entry == "" {
		display = "index.heron"
	} else {
		display = filepath.ToSlash(filepath.Join(entry, "index.heron"))
	}
	return &Input{Dir: dir, Entry: display, Profile: profile, Tree: res.Tree, Checker: res.Checker}, s, res.Diags, nil
}
