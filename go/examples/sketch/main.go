// Sketch is a node with one facet, acme.sketch: whiteboards kept in memory.
// The facet is written in the Sparrow language (heron/index.spar) and brings
// code (sparrow.views.code): board.html, the editor its board view embeds,
// and commands.js, a module that adds a command and a status bar item to
// VS Code. A host serves the assets; sketch writes them, with their manifest,
// to the directory -assets names, which a standalone hub serves as its
// assetsDir.
//
//	go run ./examples/sketch -join 'sparrow://node?...' -assets /path/to/assets
package main

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

var (
	//go:embed acme.sketch.sparrow
	facetDoc []byte
	//go:embed board.html
	boardHTML []byte
	//go:embed commands.js
	commandsJS []byte
)

func main() {
	join := flag.String("join", os.Getenv("SPARROW_NODE"), "the sparrow://node link of the node acme")
	dir := flag.String("assets", "", "the directory to write the facet's assets to, the hub's assetsDir")
	state := flag.String("state", ".sketch", "where the node keeps its key and credential")
	flag.Parse()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(*join, *dir, *state, log); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "sketch:", err)
		os.Exit(1)
	}
}

func run(join, dir, state string, log *slog.Logger) error {
	if join == "" || dir == "" {
		return errors.New("usage: sketch -join sparrow://node?... -assets DIR")
	}
	link, err := client.ParseNodeLink(join)
	if err != nil {
		return err
	}
	manifest, err := writeAssets(dir)
	if err != nil {
		return err
	}
	f, err := facet(newBoards(), manifest)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	j := &client.Join{Link: link, KeyPath: filepath.Join(state, "key"), CredentialPath: filepath.Join(state, "credential"),
		Facets: []string{f.Def.Name}, Description: "the sketch example", Out: os.Stderr}
	auth, err := j.Auth(ctx)
	if err != nil {
		return err
	}
	n := node.New(node.Options{ID: link.ID, Auth: auth, Logger: log})
	if _, err := n.Add(ctx, f); err != nil {
		return err
	}
	log.Info("sketch running", "hub", link.URL, "facet", f.Def.Name)
	return n.RunDial(ctx, link.URL, link.DialOptions())
}

// writeAssets writes the facet's assets and their manifest to dir and
// returns the manifest's hash.
func writeAssets(dir string) ([]byte, error) {
	meta := cbor.AppendText(cbor.AppendMapHead(nil, 1), "hosts")
	meta = cbor.AppendText(cbor.AppendArrayHead(meta, 1), "vscode")
	m := assets.Encode(&assets.Manifest{Assets: []assets.Entry{
		{Hash: assets.Hash(boardHTML), Kind: viewsiface.WebKind, MediaType: viewsiface.WebMediaType, Size: uint64(len(boardHTML)), Name: "board"},
		{Hash: assets.Hash(commandsJS), Kind: viewsiface.ModuleKind, MediaType: viewsiface.ModuleMedia, Size: uint64(len(commandsJS)), Meta: meta},
	}})
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	for name, b := range map[string][]byte{"sketch-board.html": boardHTML, "sketch-commands.js": commandsJS, "sketch-manifest.cbor": m} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			return nil, err
		}
	}
	return assets.Hash(m), nil
}

// facet is acme.sketch with its manifest and its methods over boards.
func facet(b *boards, manifest []byte) (*node.Facet, error) {
	def, err := schema.DecodeFacet(facetDoc)
	if err != nil {
		return nil, err
	}
	f := node.Defined(def)
	f.Def.Annotations[assets.Annotation] = cbor.AppendBytes(nil, manifest)
	handlers := map[string]session.HandlerFunc{
		"listBoards": func(context.Context, *session.ServerCall) (any, error) { return b.list(), nil },
		"getBoard": func(_ context.Context, c *session.ServerCall) (any, error) {
			in, err := c.Input()
			if err != nil {
				return nil, err
			}
			return b.get(in.(value.Struct)[0].(string))
		},
		"createBoard": func(_ context.Context, c *session.ServerCall) (any, error) {
			in, err := c.Input()
			if err != nil {
				return nil, err
			}
			return b.create(in.(value.Struct)[0].(string)), nil
		},
		"saveBoard": func(_ context.Context, c *session.ServerCall) (any, error) {
			in, err := c.Input()
			if err != nil {
				return nil, err
			}
			s := in.(value.Struct)
			strokes, _ := s[1].([]any)
			return b.save(s[0].(string), strokes)
		},
		"deleteBoard": func(_ context.Context, c *session.ServerCall) (any, error) {
			in, err := c.Input()
			if err != nil {
				return nil, err
			}
			return nil, b.remove(in.(value.Struct)[0].(string))
		},
	}
	for name, h := range handlers {
		if err := f.Handle(name, h); err != nil {
			return nil, err
		}
	}
	return f, nil
}

// boards are the boards in memory, in the order they were made.
type boards struct {
	mu    sync.Mutex
	next  int
	order []string
	byID  map[string]value.Struct
}

func newBoards() *boards {
	b := &boards{byID: map[string]value.Struct{}}
	b.create("Garden plan")
	b.create("Release flow")
	return b
}

// A Board's tags: id, title, strokes, updatedAt.
func (b *boards) create(title string) value.Struct {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.next++
	id := fmt.Sprintf("b%d", b.next)
	s := value.Struct{0: id, 1: title, 2: []any{}, 3: cbor.FromTime(time.Now())}
	b.byID[id] = s
	b.order = append(b.order, id)
	return s
}

func (b *boards) list() []any {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]any, 0, len(b.order))
	for _, id := range b.order {
		out = append(out, b.byID[id])
	}
	return out
}

func (b *boards) get(id string) (value.Struct, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	s, ok := b.byID[id]
	if !ok {
		return nil, notFound(id)
	}
	return s, nil
}

func (b *boards) save(id string, strokes []any) (value.Struct, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	s, ok := b.byID[id]
	if !ok {
		return nil, notFound(id)
	}
	s = value.Struct{0: id, 1: s[1], 2: strokes, 3: cbor.FromTime(time.Now())}
	b.byID[id] = s
	return s, nil
}

func (b *boards) remove(id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.byID[id]; !ok {
		return notFound(id)
	}
	delete(b.byID, id)
	b.order = slices.DeleteFunc(b.order, func(x string) bool { return x == id })
	return nil
}

func notFound(id string) error {
	return &session.Error{Code: status.NotFound, Message: "no board has the id " + id}
}
