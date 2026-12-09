package query

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/registry"
)

// Register installs `heron query`.
func Register(r *registry.Registry) {
	r.MustAddCommand(registry.Command{
		Name:    "query",
		Summary: "Answers search, read, term and impact for agents",
		Usage:   "[--entry file] [--profile name] [--json] [--limit n] [--cursor c] [--kind kind] [--file file] <op> [args…]",
		Run:     func(env *registry.Env, args []string) int { return command(env, args) },
	})
}

func command(env *registry.Env, args []string) int {
	fs := flag.NewFlagSet("query", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	entry := fs.String("entry", ".", "the entry point: a file, or a folder's index.heron")
	profile := fs.String("profile", "", "the profile to read the tree in, default when empty")
	asJSON := fs.Bool("json", false, "print the result struct as JSON")
	limit := fs.Int("limit", 10, "the most items a paged operation returns")
	cursor := fs.Int("cursor", 0, "the offset of the first item a paged operation returns")
	kind := fs.String("kind", "", "keep search hits of this kind alone")
	file := fs.String("file", "", "a source file whose implemented spec nodes search returns")

	flags, pos := splitArgs(args)
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	op := ""
	rest := pos
	if len(pos) > 0 {
		op = pos[0]
		rest = pos[1:]
	}
	if op == "" {
		fmt.Fprintln(env.Stderr, "heron query: usage: search|read|term|impact [options] [args…]")
		return 2
	}

	e := *entry
	if !filepath.IsAbs(e) {
		e = filepath.Join(env.Dir, e)
	}
	eng, err := New(e, *profile)
	if err != nil {
		fmt.Fprintf(env.Stderr, "heron query: tree: %s\n", err)
		return 3
	}

	fail := func(err error) int {
		var nf *NotFound
		if asNotFound(err, &nf) {
			fmt.Fprintf(env.Stderr, "heron query: %s\n", nf.Error())
			return 1
		}
		var ue *UsageError
		if asUsage(err, &ue) {
			fmt.Fprintf(env.Stderr, "heron query: usage: %s\n", ue.Error())
			return 2
		}
		fmt.Fprintf(env.Stderr, "heron query: error: %s\n", err)
		return 1
	}
	arg := func() string {
		if len(rest) == 0 {
			return ""
		}
		return rest[0]
	}

	switch op {
	case "search":
		in := SearchIn{Query: arg(), Kind: *kind, File: *file, Limit: *limit, Cursor: *cursor}
		out, err := eng.Search(in)
		if err != nil {
			return fail(err)
		}
		print(env, *asJSON, out, out.Text())
		if len(out.Hits) == 0 {
			return 1
		}
		return 0
	case "read":
		if arg() == "" {
			return fail(&UsageError{Message: "read needs an id"})
		}
		out, err := eng.Read(arg())
		if err != nil {
			return fail(err)
		}
		print(env, *asJSON, out, out.Text())
		return 0
	case "term":
		if arg() == "" {
			return fail(&UsageError{Message: "term needs a name"})
		}
		out, err := eng.Term(arg())
		if err != nil {
			return fail(err)
		}
		print(env, *asJSON, out, out.Text())
		return 0
	case "impact":
		if arg() == "" {
			return fail(&UsageError{Message: "impact needs an id or a file"})
		}
		in := ImpactIn{ID: arg()}
		if looksLikeFile(env.Dir, arg()) {
			in = ImpactIn{File: arg()}
		}
		out, err := eng.Impact(in)
		if err != nil {
			return fail(err)
		}
		print(env, *asJSON, out, out.Text())
		return 0
	}
	fmt.Fprintf(env.Stderr, "heron query: usage: unknown operation %q\n", op)
	return 2
}

// splitArgs takes the options out of the arguments wherever they stand, so
// `heron query read id --json` reads as `--json read id`.
func splitArgs(args []string) (flags, pos []string) {
	values := map[string]bool{"entry": true, "profile": true, "limit": true, "cursor": true, "kind": true, "file": true}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") || a == "-" {
			pos = append(pos, a)
			continue
		}
		flags = append(flags, a)
		name := strings.TrimLeft(a, "-")
		if strings.Contains(name, "=") {
			continue
		}
		if values[name] && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return flags, pos
}

func print(env *registry.Env, asJSON bool, v any, text string) {
	if asJSON {
		enc := json.NewEncoder(env.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(v)
		return
	}
	fmt.Fprintln(env.Stdout, text)
}

// looksLikeFile reports whether an impact argument names a file on disk or
// a path, rather than a node id.
func looksLikeFile(dir, arg string) bool {
	if _, err := os.Stat(arg); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, arg)); err == nil {
		return true
	}
	return strings.ContainsAny(arg, `/\`)
}

func asNotFound(err error, out **NotFound) bool {
	v, ok := err.(*NotFound)
	if ok {
		*out = v
	}
	return ok
}

func asUsage(err error, out **UsageError) bool {
	v, ok := err.(*UsageError)
	if ok {
		*out = v
	}
	return ok
}
