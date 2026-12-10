package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/check"
	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/resolve"
)

func checkCommand(r *registry.Registry) registry.Command {
	return registry.Command{
		Name:    "check",
		Summary: "Parses, resolves and type-checks the tree from the entry point",
		Usage:   "[--json] [--watch] [--profile name] [entry points…]",
		Run:     func(env *registry.Env, args []string) int { return runCheck(env, args, nil, r) },
	}
}

// Entries turns arguments into entry points: a file, or a directory's
// index.heron, defaulting to index.heron in the working directory.
func Entries(env *registry.Env, args []string) ([]resolve.FileID, error) {
	if len(args) == 0 {
		args = []string{"."}
	}
	var out []resolve.FileID
	for _, a := range args {
		if !filepath.IsAbs(a) {
			a = filepath.Join(env.Dir, a)
		}
		if st, err := os.Stat(a); err == nil && st.IsDir() {
			a = filepath.Join(a, "index.heron")
		}
		if _, err := os.Stat(a); err != nil {
			return nil, fmt.Errorf("no entry point %s", a)
		}
		id, err := resolve.Canonical(a)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// PrintDiags writes diagnostics with paths relative to the working
// directory and returns how many are errors.
func PrintDiags(w io.Writer, env *registry.Env, s *check.Session, ds diag.List) int {
	errs := 0
	pos := func(file string, off int) (int, int) {
		line, col := s.Pos(file, off)
		if line == 0 && col == 0 {
			return 1, 1
		}
		return line, col
	}
	for _, d := range ds {
		if d.Severity == diag.Error {
			errs++
		}
		fmt.Fprintln(w, relPaths(env, diag.Format(d, pos)))
	}
	return errs
}

func relPaths(env *registry.Env, line string) string {
	dir := env.Dir
	if id, err := resolve.Canonical(dir); err == nil {
		dir = string(id)
	}
	return strings.ReplaceAll(line, dir+string(filepath.Separator), "")
}

// projectChecks runs the checks unit 2 registered for the working folder,
// such as the generator staleness check. The language server doesn't use
// them.
func projectChecks(r *registry.Registry, env *registry.Env) diag.List {
	if r == nil {
		return nil
	}
	var out diag.List
	for _, c := range r.ProjectChecks() {
		out = append(out, c.Run(env)...)
	}
	return out.Sort()
}

func runCheck(env *registry.Env, args []string, stop <-chan struct{}, r *registry.Registry) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	asJSON := fs.Bool("json", false, "print the diagnostics and the resolved tree as JSON")
	watch := fs.Bool("watch", false, "check again whenever a file of the tree changes")
	profile := fs.String("profile", "", "the profile to read the trees in, default when empty")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	ids, err := Entries(env, fs.Args())
	if err != nil {
		fmt.Fprintln(env.Stderr, r.Program()+" check:", err)
		return 2
	}
	s := check.NewSession()
	s.Resolver.Profile = *profile
	run := func() (int, []*check.Result) {
		errs := 0
		var results []*check.Result
		for _, id := range ids {
			res := s.Check(id)
			results = append(results, res)
			if *asJSON {
				continue
			}
			errs += PrintDiags(env.Stdout, env, s, res.Diags)
		}
		project := projectChecks(r, env)
		if *asJSON {
			var docs []jsonResult
			for _, r := range results {
				docs = append(docs, encodeResult(env, s, r))
				if r.Diags.HasErrors() {
					errs++
				}
			}
			if len(docs) > 0 {
				for _, d := range project {
					docs[0].Diagnostics = append(docs[0].Diagnostics, EncodeDiag(env, s, d))
					if d.Severity == diag.Error {
						errs++
					}
				}
			}
			enc := json.NewEncoder(env.Stdout)
			enc.SetIndent("", "  ")
			enc.Encode(docs)
		} else {
			errs += PrintDiags(env.Stdout, env, s, project)
		}
		return errs, results
	}
	errs, results := run()
	if !*watch {
		if errs > 0 {
			return 1
		}
		return 0
	}
	stamp := stamps(results)
	fmt.Fprintf(env.Stderr, "%s check: watching %d files\n", r.Program(), len(stamp))
	for {
		select {
		case <-stop:
			return 0
		case <-time.After(200 * time.Millisecond):
		}
		if next := stamps(results); !sameStamps(next, stamp) {
			before := s.Recomputed
			errs, results = run()
			stamp = stamps(results)
			fmt.Fprintf(env.Stderr, "%s check: %d errors, %d nodes rechecked\n", r.Program(), errs, s.Recomputed-before)
		}
	}
}

// stamps records the size and modification time of every file on disk the
// results read.
func stamps(results []*check.Result) map[string]string {
	out := map[string]string{}
	add := func(f *resolve.File) {
		if f.ID.IsStd() {
			return
		}
		if st, err := os.Stat(string(f.ID)); err == nil {
			out[string(f.ID)] = fmt.Sprint(st.Size(), st.ModTime().UnixNano())
		}
	}
	for _, r := range results {
		for _, f := range r.Tree.Files {
			add(f)
		}
		for _, p := range r.Tree.Imports {
			if p.Tree != nil {
				for _, f := range p.Tree.Files {
					add(f)
				}
			}
		}
	}
	return out
}

func sameStamps(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// --- JSON ---

type JSONDiag struct {
	diag.Diagnostic
	Line   int `json:"line"`
	Column int `json:"column"`
}

type jsonNode struct {
	Name     string      `json:"name,omitempty"`
	Path     string      `json:"path"`
	Kind     string      `json:"kind,omitempty"`
	Type     string      `json:"type,omitempty"`
	Value    any         `json:"value,omitempty"`
	File     string      `json:"file,omitempty"`
	Line     int         `json:"line,omitempty"`
	Children []*jsonNode `json:"children,omitempty"`
}

type jsonResult struct {
	Entry       string     `json:"entry"`
	Diagnostics []JSONDiag `json:"diagnostics"`
	Tree        *jsonNode  `json:"tree"`
}

func EncodeDiag(env *registry.Env, s *check.Session, d diag.Diagnostic) JSONDiag {
	l, c := s.Pos(d.File, d.Start)
	d.File = relPaths(env, d.File)
	return JSONDiag{Diagnostic: d, Line: l, Column: c}
}

func encodeResult(env *registry.Env, s *check.Session, r *check.Result) jsonResult {
	out := jsonResult{Entry: relPaths(env, string(r.Tree.Entry.ID)), Diagnostics: []JSONDiag{}}
	for _, d := range r.Diags {
		out.Diagnostics = append(out.Diagnostics, EncodeDiag(env, s, d))
	}
	var enc func(n *resolve.Node) *jsonNode
	enc = func(n *resolve.Node) *jsonNode {
		j := &jsonNode{Name: n.Name, Path: n.Path()}
		if k := r.Checker.KindOf(n); k != nil {
			j.Kind = k.Path()
		} else if t := r.Checker.TypeOf(n); t != nil {
			j.Type = t.Path()
		}
		if n.Decl.File != nil && n.Decl.N != nil {
			j.File = relPaths(env, string(n.Decl.File.ID))
			start, _ := n.Decl.Span()
			j.Line, _ = s.Pos(string(n.Decl.File.ID), start)
		}
		if n.Value != nil && len(n.Children) == 0 {
			j.Value = literal(n.Value)
		}
		for _, c := range n.Children {
			j.Children = append(j.Children, enc(c))
		}
		return j
	}
	out.Tree = enc(r.Tree.Root)
	return out
}

// literal returns a value as JSON where it's a literal, and its source text
// otherwise; evaluation comes with the interpreter.
func literal(e ast.Expr) any {
	switch e := e.(type) {
	case ast.Literal:
		switch {
		case e.KwTrue() != nil:
			return true
		case e.KwFalse() != nil:
			return false
		case e.Raw() != nil:
			return resolve.RawValue(e.Raw().Text)
		case e.Number() != nil:
			return json.Number(e.Number().Text)
		}
	case ast.StringLit:
		if s, ok := resolve.StringValue(e.N); ok {
			return s
		}
	case ast.ArrayExpr:
		out := []any{}
		for _, x := range e.Exprs() {
			out = append(out, literal(x))
		}
		return out
	default:
	}
	return map[string]string{"source": strings.TrimSpace(e.Syntax().Text())}
}
