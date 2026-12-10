package setup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/eval"
	"github.com/aiviarium/sparrow/heron/internal/core/gen"
	"github.com/aiviarium/sparrow/heron/internal/core/packages"
	"github.com/aiviarium/sparrow/heron/internal/core/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
)

func str(v any) string {
	s, _ := v.(string)
	return s
}

// source is a project with a source, checked out at its path.
type source struct {
	name string // the project's path in the tree, the lock's key
	url  string
	ref  string
	dir  string // relative to the root, slash-separated
}

// sources finds the projects of the tree that name a source.
func sources(ctx context.Context, m *eval.Machine) ([]source, error) {
	var out []source
	var err error
	m.Tree.Walk(func(n *resolve.Node) {
		if err != nil {
			return
		}
		k := m.Types.KindOf(n)
		if k == nil || !types.IsStd(k, "impl", "impl.project") {
			return
		}
		c := n.Child("source")
		if c == nil {
			return
		}
		v, e := m.Value(ctx, c)
		if e != nil {
			err = e
			return
		}
		fields, _ := eval.Plain(v).(map[string]any)
		s := source{name: n.Path(), url: str(fields["url"]), ref: str(fields["ref"])}
		p, ok, e := m.KindArg(ctx, n, "path")
		if e != nil {
			err = e
			return
		}
		s.dir, _ = p.(string)
		if !ok || s.url == "" || s.dir == "" || s.dir == "." {
			err = fail("%s names a source but no url, or no path of its own to check it out at", s.name)
			return
		}
		out = append(out, s)
	})
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out, err
}

var shaRE = regexp.MustCompile(`^[0-9a-f]{40}$`)

// resolveRef finds the commit a ref names at a url.
func resolveRef(ctx context.Context, m *eval.Machine, url, ref string) (string, error) {
	if shaRE.MatchString(ref) {
		return ref, nil
	}
	want := ref
	if want == "" {
		want = "HEAD"
	}
	// An annotated tag lists its own object and, peeled, the commit.
	exit, err := run(ctx, m, m.Dir, "git", "ls-remote", url, want, want+"^{}")
	if err != nil || exit.Code != 0 {
		return "", fail("can't read %s: %s", url, failure(exit, err))
	}
	commit := ""
	for _, line := range strings.Split(string(exit.Stdout), "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		if strings.HasSuffix(f[1], "^{}") || commit == "" {
			commit = f[0] // a peeled tag names the commit itself
		}
	}
	if commit == "" {
		return "", fail("%s has no ref %s", url, want)
	}
	return commit, nil
}

// checkout puts a source's commit at its path; it reports whether it
// changed anything.
func checkout(ctx context.Context, m *eval.Machine, s source, commit string) (bool, error) {
	dir := filepath.Join(m.Dir, filepath.FromSlash(s.dir))
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		if exit, err := run(ctx, m, dir, "git", "rev-parse", "HEAD"); err == nil && exit.Code == 0 {
			if strings.TrimSpace(string(exit.Stdout)) == commit {
				return false, nil
			}
			if exit, err := run(ctx, m, dir, "git", "checkout", "-q", "--detach", commit); err == nil && exit.Code == 0 {
				return true, nil
			}
			if exit, err := run(ctx, m, dir, "git", "fetch", "-q", s.url); err != nil || exit.Code != 0 {
				return false, fail("can't fetch %s into %s: %s", s.url, s.dir, failure(exit, err))
			}
			if exit, err := run(ctx, m, dir, "git", "checkout", "-q", "--detach", commit); err != nil || exit.Code != 0 {
				return false, fail("can't check out %s in %s: %s", commit, s.dir, failure(exit, err))
			}
			return true, nil
		}
		if ents, _ := os.ReadDir(dir); len(ents) > 0 {
			return false, fail("%s exists and isn't a checkout of %s; move it away to set up %s", s.dir, s.url, s.name)
		}
	}
	if exit, err := run(ctx, m, m.Dir, "git", "clone", "-q", "--no-checkout", s.url, dir); err != nil || exit.Code != 0 {
		return false, fail("can't clone %s: %s", s.url, failure(exit, err))
	}
	if exit, err := run(ctx, m, dir, "git", "checkout", "-q", "--detach", commit); err != nil || exit.Code != 0 {
		return false, fail("can't check out %s in %s: %s", commit, s.dir, failure(exit, err))
	}
	return true, nil
}

func installPackages(ctx context.Context, c *registry.FuncCall, r *registry.Registry) (any, error) {
	m, err := machine(ctx)
	if err != nil {
		return nil, err
	}
	update, _ := c.Args["update"].(bool)
	file := filepath.Join(m.Dir, packages.LockFile)
	old, err := packages.ReadLock(file)
	if err != nil {
		return nil, fail("%v", err)
	}
	lock := &packages.Lock{Packages: map[string]packages.Pin{}, Sources: map[string]packages.SourcePin{}, Tools: map[string]registry.ToolPin{}}
	pkgs := map[string]any{}
	for name, have := range packages.PackagePins(m.Tree) {
		pin, pinned := old.Packages[name]
		if have.Git() {
			// Installed from git before the tree checked, from the pin.
			if !pinned || pin.URL != have.URL || pin.Path != have.Path {
				return nil, fail("heron.lock doesn't pin %s from %s; run heron run setup to pin and install it", name, have.URL)
			}
			if pin.Checksum != have.Checksum {
				return nil, fail("heron.lock pins %s at %s (%s), but .heron/packages has %s; run heron run setup to install it again",
					name, pin.Commit, pin.Checksum, have.Checksum)
			}
			have.Ref, have.Commit = pin.Ref, pin.Commit
			switch {
			case pin.Version == "":
				pkgs[name] = "pinned " + have.Version
			case pin.Version != have.Version:
				pkgs[name] = fmt.Sprintf("moved %s to %s", pin.Version, have.Version)
			default:
				pkgs[name] = "ok " + have.Version
			}
			lock.Packages[name] = have
			continue
		}
		switch {
		case !pinned:
			pkgs[name] = "pinned " + have.Version
		case pin == have:
			pkgs[name] = "ok " + have.Version
		case update:
			pkgs[name] = fmt.Sprintf("moved %s to %s", pin.Version, have.Version)
		default:
			return nil, fail("heron.lock pins %s %s (%s), but this heron has %s (%s); update heron, or run setup with --update to move the pin",
				name, pin.Version, pin.Checksum, have.Version, have.Checksum)
		}
		lock.Packages[name] = have
	}
	srcs, err := sources(ctx, m)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	for _, s := range srcs {
		pin, ok := old.Sources[s.name]
		state := "ok"
		if !ok || pin.URL != s.url || pin.Ref != s.ref || pin.Commit == "" {
			// A new source, or one whose url or ref changed, is pinned again.
			commit, err := resolveRef(ctx, m, s.url, s.ref)
			if err != nil {
				return nil, err
			}
			pin, state = packages.SourcePin{URL: s.url, Ref: s.ref, Commit: commit}, "pinned"
		}
		changed, err := checkout(ctx, m, s, pin.Commit)
		if err != nil {
			return nil, err
		}
		if changed && state == "ok" {
			state = "checked out"
		}
		lock.Sources[s.name] = pin
		out[s.name] = map[string]any{"path": s.dir, "commit": pin.Commit, "state": state}
	}
	tools := map[string]any{}
	for _, st := range r.SetupSteps() {
		var was *registry.ToolPin
		if p, ok := old.Tools[st.Name]; ok {
			was = &p
		}
		pin, res, err := st.Run(ctx, m.Dir, was, update)
		if err != nil {
			return nil, fail("%s: %v", st.Name, err)
		}
		if pin != nil {
			lock.Tools[st.Name] = *pin
		}
		if res != nil {
			tools[st.Name] = res
		}
	}
	text := lock.Format()
	lockState := "unchanged"
	if b, err := os.ReadFile(file); err != nil || string(b) != text {
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			return nil, err
		}
		lockState = "written"
	}
	res := map[string]any{"packages": pkgs, "sources": out, "lock": lockState}
	if len(tools) > 0 {
		res["tools"] = tools
	}
	return res, nil
}

// generate runs every generation target, as `heron generate` without
// targets does, then writes setup's section of the managed ignore block. It
// returns the paths it wrote, relative to the root.
func generate(ctx context.Context, r *registry.Registry, o Options) (any, error) {
	m, err := machine(ctx)
	if err != nil {
		return nil, err
	}
	written := []any{}
	out, err := gen.Run(ctx, r, &gen.Input{Tree: m.Tree, Checker: m.Types, Dir: m.Dir}, nil)
	if out != nil {
		for _, w := range out.Written {
			written = append(written, w)
		}
	}
	if err != nil {
		return nil, fail("%v", err)
	}
	entries := []string{"/.heron/"}
	srcs, err := sources(ctx, m)
	if err != nil {
		return nil, err
	}
	for _, s := range srcs {
		entries = append(entries, "/"+strings.Trim(s.dir, "/")+"/")
	}
	changed, err := o.Ignore.WriteIgnore(m.Dir, entries)
	if err != nil {
		return nil, err
	}
	if changed {
		written = append(written, ".gitignore")
	}
	return written, nil
}
