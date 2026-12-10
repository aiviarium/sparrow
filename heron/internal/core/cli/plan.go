package cli

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/check"
	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/resolve"
)

func planCommand() registry.Command {
	return registry.Command{
		Name:    "plan",
		Summary: "Prints the tasks a change affects",
		Usage:   "[--base ref] [--head ref] [--tier name] [--all] [--explain] [--entry file]",
		Run:     planRun,
	}
}

type planOpts struct {
	base, head, tier, entry string
	all, explain            bool
}

func parsePlanArgs(args []string) (planOpts, error) {
	o := planOpts{head: "HEAD"}
	for i := 0; i < len(args); i++ {
		a := strings.TrimPrefix(args[i], "-")
		name, val, hasVal := strings.Cut(strings.TrimPrefix(a, "-"), "=")
		takes := func() (string, error) {
			if hasVal {
				return val, nil
			}
			if i+1 >= len(args) {
				return "", fmt.Errorf("--%s needs a value", name)
			}
			i++
			return args[i], nil
		}
		var err error
		switch {
		case !strings.HasPrefix(args[i], "-"):
			return o, fmt.Errorf("unexpected argument %s", args[i])
		case name == "base":
			o.base, err = takes()
		case name == "head":
			o.head, err = takes()
		case name == "tier":
			o.tier, err = takes()
		case name == "entry":
			o.entry, err = takes()
		case name == "all" && !hasVal:
			o.all = true
		case name == "explain" && !hasVal:
			o.explain = true
		default:
			return o, fmt.Errorf("unknown option %s", args[i])
		}
		if err != nil {
			return o, err
		}
	}
	if o.base == "" && !o.all {
		return o, fmt.Errorf("give --base, the commit the change starts from, or --all")
	}
	return o, nil
}

func planRun(env *registry.Env, args []string) int {
	fail := func(code int, format string, a ...any) int {
		fmt.Fprintf(env.Stderr, "heron plan: "+format+"\n", a...)
		return code
	}
	o, err := parsePlanArgs(args)
	if err != nil {
		return fail(exitUsage, "%v", err)
	}
	var entryArgs []string
	if o.entry != "" {
		entryArgs = []string{o.entry}
	}
	ids, err := langcli.Entries(env, entryArgs)
	if err != nil {
		return fail(exitUsage, "%v", err)
	}
	s := check.NewSession()
	res := s.Check(ids[0])
	if res.Diags.HasErrors() {
		var errs diag.List
		for _, d := range res.Diags {
			if d.Severity == diag.Error {
				errs = append(errs, d)
			}
		}
		langcli.PrintDiags(env.Stderr, env, s, errs)
		return fail(exitFailed, "the tree doesn't check")
	}
	base := o.base
	if o.all {
		base = ""
	}
	sel, err := planTasks(res, filepath.Dir(string(ids[0])), base, o.head, o.tier, env.Stderr)
	if err != nil {
		return fail(exitFailed, "%v", err)
	}
	for _, p := range sel {
		if o.explain {
			fmt.Fprintf(env.Stdout, "%s  %s\n", p.node.Path(), p.why)
		} else {
			fmt.Fprintln(env.Stdout, p.node.Path())
		}
	}
	return 0
}

// planned is a task a change affects and why.
type planned struct {
	node *resolve.Node
	why  string
}

// planTasks selects the tasks of the tree with @paths that the change from
// base to head affects, or all of them when base is empty, keeping those of
// tier (and those without @tier) when tier is given, and adds the tasks that
// need a selected one, transitively. root is the tree's root folder, which
// the globs and the changed files are read from.
func planTasks(res *check.Result, root, base, head, tier string, warn io.Writer) ([]planned, error) {
	var changed []string
	all := "every task with @paths"
	everything := treeStrings(res, "ci.plan.everything")
	ignore := treeStrings(res, "ci.plan.ignore")
	if base != "" {
		if !gitCommit(root, base) {
			fmt.Fprintf(warn, "heron plan: %s names no commit here; every task with @paths is selected\n", base)
			all = base + " names no commit"
			base = ""
		}
	}
	if base != "" {
		// The change since the commit both share, as git diff base...head;
		// two commits without one (a pull request's merge commit against an
		// unrelated base) compare as they are.
		from := base
		if mb, err := gitOut(root, "merge-base", base, head); err == nil {
			from = strings.TrimSpace(mb)
		}
		out, err := gitOut(root, "diff", "--name-only", "--relative", from, head)
		if err != nil {
			return nil, fmt.Errorf("git can't compare %s and %s: %v", base, head, err)
		}
	lines:
		for _, l := range strings.Split(out, "\n") {
			l = filepath.ToSlash(strings.TrimSpace(l))
			if l == "" {
				continue
			}
			for _, g := range ignore {
				if globMatch(g, l) {
					continue lines
				}
			}
			for _, g := range everything {
				if globMatch(g, l) {
					all = "every task: " + l
					base = ""
					changed = nil
					break lines
				}
			}
			changed = append(changed, l)
		}
	}
	var tasks []*resolve.Node
	res.Tree.Walk(func(n *resolve.Node) {
		if isTask(res.Checker, n) {
			tasks = append(tasks, n)
		}
	})
	inTier := func(n *resolve.Node) bool {
		if tier == "" {
			return true
		}
		tiers := annotationStrings(n, "tier")
		if len(tiers) == 0 {
			return true
		}
		for _, t := range tiers {
			if t == tier {
				return true
			}
		}
		return false
	}
	why := map[*resolve.Node]string{}
	for _, n := range tasks {
		globs := annotationStrings(n, "paths")
		if len(globs) == 0 || !inTier(n) {
			continue
		}
		if base == "" {
			why[n] = all
			continue
		}
	files:
		for _, f := range changed {
			for _, g := range globs {
				if globMatch(g, f) {
					why[n] = f
					break files
				}
			}
		}
	}
	// The tasks that need a selected one, until nothing more is added.
	for grew := true; grew; {
		grew = false
		for _, n := range tasks {
			if _, ok := why[n]; ok || !inTier(n) {
				continue
			}
			for _, d := range annotationRefs(n, "needs") {
				if _, ok := why[d]; ok {
					why[n] = "needs " + d.Path()
					grew = true
					break
				}
			}
		}
	}
	out := make([]planned, 0, len(why))
	for n, w := range why {
		out = append(out, planned{n, w})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].node.Path() < out[j].node.Path() })
	return out, nil
}

// annotationStrings returns the string arguments of a node's annotations
// of a name, such as @paths("a/**", "b").
func annotationStrings(n *resolve.Node, name string) []string {
	var out []string
	for _, s := range n.Annotations {
		a := ast.Annotation{N: s.N}
		if resolve.PathText(a.Path().N) != name {
			continue
		}
		for _, arg := range a.Args().Args() {
			var e ast.Expr
			switch x := arg.(type) {
			case ast.PositionalArg:
				e = x.Expr()
			case ast.NamedArg:
				e = x.Expr()
			}
			exprs := []ast.Expr{e}
			if arr, ok := e.(ast.ArrayExpr); ok {
				exprs = arr.Exprs()
			}
			for _, x := range exprs {
				if x == nil {
					continue
				}
				if v, ok := resolve.StringValue(x.Syntax()); ok {
					out = append(out, v)
				}
			}
		}
	}
	return out
}

// globMatch matches a slash-separated path against a glob where `*`, `?`
// and `[…]` match within one folder, as path.Match does, and a `**`
// segment matches any number of folders.
func globMatch(glob, name string) bool {
	return matchSegs(strings.Split(glob, "/"), strings.Split(name, "/"))
}

func matchSegs(g, n []string) bool {
	for len(g) > 0 {
		if g[0] == "**" {
			for i := 0; i <= len(n); i++ {
				if matchSegs(g[1:], n[i:]) {
					return true
				}
			}
			return false
		}
		if len(n) == 0 {
			return false
		}
		if ok, err := path.Match(g[0], n[0]); err != nil || !ok {
			return false
		}
		g, n = g[1:], n[1:]
	}
	return len(n) == 0
}

// gitOut runs git in root and returns its standard output, or an error with
// what it said on standard error.
func gitOut(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s", strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// gitCommit reports whether ref names a commit of the repository at root.
func gitCommit(root, ref string) bool {
	_, err := gitOut(root, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	return err == nil
}

// treeStrings reads a list of strings the tree sets at a dotted path, such
// as ci.plan.ignore, or nil when it sets none.
func treeStrings(res *check.Result, path string) []string {
	n := res.Tree.Find(path)
	var e ast.Expr
	if n != nil && n.Value != nil {
		e = n.Value
	} else if i := strings.LastIndex(path, "."); i > 0 {
		e = fieldValue(res.Tree.Find(path[:i]), path[i+1:])
	}
	arr, ok := e.(ast.ArrayExpr)
	if !ok {
		return nil
	}
	var out []string
	for _, x := range arr.Exprs() {
		if v, ok := resolve.StringValue(x.Syntax()); ok {
			out = append(out, v)
		}
	}
	return out
}
