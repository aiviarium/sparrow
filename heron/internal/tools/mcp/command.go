package mcp

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/aiviarium/sparrow/heron/internal/core/registry"
	"github.com/aiviarium/sparrow/heron/internal/tools/query"
)

// Register installs `heron mcp`.
func Register(r *registry.Registry) {
	r.MustAddCommand(registry.Command{
		Name:    "mcp",
		Summary: "Serves the spec to agents over the Model Context Protocol on stdio",
		Usage:   "[--entry file] [--profile name]",
		Run:     func(env *registry.Env, args []string) int { return command(env, args) },
	})
}

func command(env *registry.Env, args []string) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	entry := fs.String("entry", ".", "the entry point: a file, or a folder's index.heron")
	profile := fs.String("profile", "", "the profile to read the tree in, default when empty")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	e := *entry
	if !filepath.IsAbs(e) {
		e = filepath.Join(env.Dir, e)
	}
	eng, err := query.New(e, *profile)
	if err != nil {
		fmt.Fprintf(env.Stderr, "heron mcp: tree: %s\n", err)
		return 3
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := Serve(ctx, eng, env.Stdin, env.Stdout); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(env.Stderr, "heron mcp:", err)
		return 1
	}
	return 0
}
