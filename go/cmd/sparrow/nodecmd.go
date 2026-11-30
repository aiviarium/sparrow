package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// A node spec describes a node made of commands: its facets, their types
// and methods, and how each method is answered. JSON:
//
//	{
//	  "id": "printer",
//	  "join": "sparrow://node?url=wss://hub.example.com/sparrow/ws&id=printer&enroll=sen_...",
//	  "worker": ["python3", "worker.py"],
//	  "facets": [{
//	    "version": "1.0.0",
//	    "types": [
//	      {"name": "Job", "fields": [{"name": "text", "type": "string"}, {"name": "copies", "type": "uint?"}]},
//	      {"name": "State", "enum": ["idle", "printing"]}
//	    ],
//	    "methods": [
//	      {"name": "print", "input": "Job", "output": "uint", "exec": ["lp", "-"]},
//	      {"name": "state", "input": "unit", "output": "State", "worker": true},
//	      {"name": "watch", "input": "unit", "output": "stream State", "worker": true}
//	    ]
//	  }]
//	}
//
// A facet's name is relative to the node ID, as the hub requires facets to
// be named after their node: "" or the ID itself is the ID, "notes" is
// "<id>.notes".
//
// Types: unit, bool, int, uint, float32, float64, string, bytes, timestamp,
// uuid, a type of the facet by name, [T] (list), {K: V} (map), T? (an
// optional field or value), and "stream T" as a whole method input or
// output.
//
// "exec" runs a command per call: the input as JSON on standard input, the
// output as JSON on standard output (one line per item for a stream), a
// non-zero exit an error carrying its standard error. "worker": true sends
// the call to the long-running worker over its standard input and output,
// one JSON object per line:
//
//	-> {"id": 1, "method": "printer/state", "params": <input>, "principal": "user:alice"}
//	<- {"id": 1, "result": <output>}       or {"id": 1, "error": {"code": "not_found", "message": "..."}}
//	<- {"id": 1, "item": <item>} ...       for a stream output, then {"id": 1, "result": null}
//
// For a stream input the worker gets {"id": 1, "item": ...} lines and then
// {"id": 1, "end": true}. The node joins its hub with the link in "join"
// (or SPARROW_NODE), or without one the desktop app's hub on this computer
// (client.ReadLocalHub): enrollment with a key on first start, the stored
// link credential afterwards (client.Join).
type nodeSpec struct {
	ID     string      `json:"id"`
	Join   string      `json:"join,omitempty"`
	Worker []string    `json:"worker,omitempty"`
	Facets []facetSpec `json:"facets"`
	// State is the directory for the key and the credential (default
	// beside the spec file, in .sparrow-node/).
	State string `json:"state,omitempty"`
}

type facetSpec struct {
	Name    string       `json:"name"`
	Version string       `json:"version"`
	Types   []typeSpec   `json:"types,omitempty"`
	Methods []methodSpec `json:"methods"`
}

type typeSpec struct {
	Name     string      `json:"name"`
	Fields   []fieldSpec `json:"fields,omitempty"`
	Variants []fieldSpec `json:"variants,omitempty"`
	Enum     []string    `json:"enum,omitempty"`
	Alias    string      `json:"alias,omitempty"`
}

type fieldSpec struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type methodSpec struct {
	Name        string   `json:"name"`
	Service     string   `json:"service,omitempty"`
	Input       string   `json:"input"`
	Output      string   `json:"output"`
	Exec        []string `json:"exec,omitempty"`
	Worker      bool     `json:"worker,omitempty"`
	Notify      bool     `json:"notification,omitempty"`
	Description string   `json:"description,omitempty"`
}

var specBuiltins = map[string]schema.TypeRef{
	"unit": nd.Unit, "bool": nd.Bool, "int": nd.Int, "uint": nd.Uint, "float32": schema.Named(schema.TypeFloat32),
	"float64": schema.Named(schema.TypeFloat64), "float": schema.Named(schema.TypeFloat64), "string": nd.String,
	"bytes": nd.Bytes, "timestamp": nd.Timestamp, "uuid": schema.Named(schema.TypeUUID),
}

// parseType reads a type expression; optional reports a trailing "?".
func parseType(s string, named map[string]schema.TypeRef) (t schema.TypeRef, optional bool, err error) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "?") {
		t, _, err = parseType(strings.TrimSuffix(s, "?"), named)
		return t, true, err
	}
	switch {
	case strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]"):
		e, opt, err := parseType(s[1:len(s)-1], named)
		if opt {
			e = schema.Optional(e)
		}
		return nd.List(e), false, err
	case strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}"):
		k, v, ok := strings.Cut(s[1:len(s)-1], ":")
		if !ok {
			return t, false, fmt.Errorf("a map is {K: V}, not %s", s)
		}
		kt, _, err := parseType(k, named)
		if err != nil {
			return t, false, err
		}
		vt, opt, err := parseType(v, named)
		if opt {
			vt = schema.Optional(vt)
		}
		return nd.Map(kt, vt), false, err
	}
	if b, ok := specBuiltins[s]; ok {
		return b, false, nil
	}
	if n, ok := named[s]; ok {
		return n, false, nil
	}
	return t, false, fmt.Errorf("unknown type %q", s)
}

func methodType(s string, named map[string]schema.TypeRef) (schema.TypeRef, bool, error) {
	if rest, ok := strings.CutPrefix(strings.TrimSpace(s), "stream "); ok {
		t, _, err := parseType(rest, named)
		return nd.Stream(t), true, err
	}
	if s == "" {
		s = "unit"
	}
	t, opt, err := parseType(s, named)
	if opt {
		t = schema.Optional(t)
	}
	return t, false, err
}

// facetName returns the full name of a facet of node id.
func facetName(id, name string) string {
	if name == "" || name == id || strings.HasPrefix(name, id+".") || id == "" {
		if name == "" {
			return id
		}
		return name
	}
	return id + "." + name
}

// buildFacet turns a facet spec into a facet whose methods call answer.
func buildFacet(fs facetSpec, answer func(ms methodSpec, f *schema.Facet) session.HandlerFunc) (*nd.Facet, error) {
	if fs.Version == "" {
		fs.Version = "1.0.0"
	}
	b := nd.NewFacet(fs.Name, fs.Version)
	named := map[string]schema.TypeRef{}
	// Types may refer to each other in order of definition.
	for _, ts := range fs.Types {
		fields := func(l []fieldSpec) ([]nd.FieldDef, error) {
			var out []nd.FieldDef
			for _, f := range l {
				t, opt, err := parseType(f.Type, named)
				if err != nil {
					return nil, fmt.Errorf("type %s, field %s: %w", ts.Name, f.Name, err)
				}
				if opt {
					out = append(out, nd.OptionalField(f.Name, t))
				} else {
					out = append(out, nd.Field(f.Name, t))
				}
			}
			return out, nil
		}
		switch {
		case len(ts.Enum) > 0:
			t, _ := b.Enum(ts.Name, ts.Enum...)
			named[ts.Name] = t
		case len(ts.Variants) > 0:
			v, err := fields(ts.Variants)
			if err != nil {
				return nil, err
			}
			named[ts.Name] = b.Union(ts.Name, v...)
		case ts.Alias != "":
			t, _, err := parseType(ts.Alias, named)
			if err != nil {
				return nil, err
			}
			named[ts.Name] = b.Alias(ts.Name, t)
		default:
			f, err := fields(ts.Fields)
			if err != nil {
				return nil, err
			}
			named[ts.Name] = b.Struct(ts.Name, f...)
		}
	}
	services := map[string]*nd.ServiceBuilder{}
	type pending struct {
		ms methodSpec
		h  *session.HandlerFunc
	}
	var ps []pending
	for _, ms := range fs.Methods {
		svcName := ms.Service
		if svcName == "" {
			svcName = "Service"
		}
		svc := services[svcName]
		if svc == nil {
			svc = b.Service(svcName)
			services[svcName] = svc
		}
		in, _, err := methodType(ms.Input, named)
		if err != nil {
			return nil, fmt.Errorf("method %s input: %w", ms.Name, err)
		}
		out, _, err := methodType(ms.Output, named)
		if err != nil {
			return nil, fmt.Errorf("method %s output: %w", ms.Name, err)
		}
		if len(ms.Exec) == 0 && !ms.Worker {
			return nil, fmt.Errorf("method %s needs exec or worker", ms.Name)
		}
		h := new(session.HandlerFunc)
		hf := func(ctx context.Context, c *session.ServerCall) (any, error) { return (*h)(ctx, c) }
		var opts []nd.MethodOption
		if ms.Description != "" {
			opts = append(opts, nd.Annotate("doc", cbor.AppendText(nil, ms.Description)))
		}
		if ms.Notify {
			svc.Notification(ms.Name, in, func(ctx context.Context, c *session.ServerCall) error { _, err := hf(ctx, c); return err }, opts...)
		} else {
			svc.Method(ms.Name, in, out, hf, opts...)
		}
		ps = append(ps, pending{ms, h})
	}
	f, err := b.Build()
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		*p.h = answer(p.ms, &f.Def)
	}
	return f, nil
}

// execHandler answers a method by running a command per call.
func execHandler(ms methodSpec, f *schema.Facet, dir string) session.HandlerFunc {
	return func(ctx context.Context, c *session.ServerCall) (any, error) {
		m, _ := nd.MethodByName(f, ms.Name)
		var stdin bytes.Buffer
		if m.Input.IsStream() {
			for {
				it, err := c.Recv(ctx)
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					return nil, err
				}
				b, _ := json.Marshal(value.ToJSON(f, m.Input, it))
				stdin.Write(append(b, '\n'))
			}
		} else {
			in, err := c.Input()
			if err != nil {
				return nil, err
			}
			b, _ := json.Marshal(value.ToJSON(f, m.Input, in))
			stdin.Write(b)
		}
		cmd := exec.CommandContext(ctx, ms.Exec[0], ms.Exec[1:]...)
		cmd.Dir = dir
		cmd.Stdin = &stdin
		cmd.Env = append(os.Environ(), "SPARROW_METHOD="+f.Name+"/"+ms.Name, "SPARROW_PRINCIPAL="+principalOf(c))
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		if err := cmd.Start(); err != nil {
			return nil, &session.Error{Code: status.Unavailable, Message: err.Error()}
		}
		var result any
		var outErr error
		if m.Output.IsStream() {
			sc := bufio.NewScanner(stdout)
			sc.Buffer(make([]byte, 64<<10), 16<<20)
			for sc.Scan() {
				line := bytes.TrimSpace(sc.Bytes())
				if len(line) == 0 {
					continue
				}
				v, err := decodeOut(f, m.Output, line)
				if err == nil {
					err = c.Send(ctx, v)
				}
				if err != nil {
					outErr = err
					break
				}
			}
		} else {
			b, _ := io.ReadAll(stdout)
			if !m.IsNotification() {
				result, outErr = decodeOut(f, m.Output, b)
			}
		}
		werr := cmd.Wait()
		if werr != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = werr.Error()
			}
			return nil, &session.Error{Code: status.Unknown, Message: msg}
		}
		return result, outErr
	}
}

func decodeOut(f *schema.Facet, t schema.TypeRef, b []byte) (any, error) {
	b = bytes.TrimSpace(b)
	var j any
	if len(b) > 0 {
		d := json.NewDecoder(bytes.NewReader(b))
		d.UseNumber()
		if err := d.Decode(&j); err != nil {
			// Plain text is a string.
			j = string(b)
		}
	}
	v, err := value.FromJSON(f, t, j)
	if err != nil {
		return nil, &session.Error{Code: status.Internal, Message: "the command's output: " + err.Error()}
	}
	return v, nil
}

var principalNode *nd.Node

func principalOf(c *session.ServerCall) string {
	if principalNode == nil {
		return ""
	}
	p, _ := principalNode.Principal(c)
	return p
}

// worker is the long-running process that answers "worker" methods.
type worker struct {
	cmd  *exec.Cmd
	in   io.WriteCloser
	mu   sync.Mutex // writes
	cmu  sync.Mutex
	next int64
	subs map[int64]chan json.RawMessage
	done chan struct{}
	err  error
}

func startWorker(argv []string, dir string, log *slog.Logger) (*worker, error) {
	w := &worker{subs: map[int64]chan json.RawMessage{}, done: make(chan struct{})}
	w.cmd = exec.Command(argv[0], argv[1:]...)
	w.cmd.Dir = dir
	w.cmd.Stderr = os.Stderr
	var err error
	if w.in, err = w.cmd.StdinPipe(); err != nil {
		return nil, err
	}
	out, err := w.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := w.cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 64<<10), 16<<20)
		for sc.Scan() {
			var head struct {
				ID int64 `json:"id"`
			}
			line := append([]byte(nil), sc.Bytes()...)
			if json.Unmarshal(line, &head) != nil {
				log.Warn("the worker wrote a line that is not JSON", "line", string(line))
				continue
			}
			w.cmu.Lock()
			ch := w.subs[head.ID]
			w.cmu.Unlock()
			if ch != nil {
				ch <- line
			}
		}
		w.err = w.cmd.Wait()
		close(w.done)
	}()
	return w, nil
}

func (w *worker) send(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	_, err = w.in.Write(append(b, '\n'))
	return err
}

func (w *worker) handler(ms methodSpec, f *schema.Facet) session.HandlerFunc {
	return func(ctx context.Context, c *session.ServerCall) (any, error) {
		m, _ := nd.MethodByName(f, ms.Name)
		w.cmu.Lock()
		w.next++
		id := w.next
		ch := make(chan json.RawMessage, 16)
		w.subs[id] = ch
		w.cmu.Unlock()
		defer func() { w.cmu.Lock(); delete(w.subs, id); w.cmu.Unlock() }()
		req := map[string]any{"id": id, "method": f.Name + "/" + ms.Name, "principal": principalOf(c)}
		if !m.Input.IsStream() {
			in, err := c.Input()
			if err != nil {
				return nil, err
			}
			req["params"] = value.ToJSON(f, m.Input, in)
		}
		if err := w.send(req); err != nil {
			return nil, &session.Error{Code: status.Unavailable, Message: "the worker: " + err.Error()}
		}
		if m.Input.IsStream() {
			go func() {
				for {
					it, err := c.Recv(ctx)
					if err != nil {
						_ = w.send(map[string]any{"id": id, "end": true})
						return
					}
					_ = w.send(map[string]any{"id": id, "item": value.ToJSON(f, m.Input, it)})
				}
			}()
		}
		if m.IsNotification() {
			return nil, nil
		}
		for {
			select {
			case <-ctx.Done():
				_ = w.send(map[string]any{"id": id, "cancel": true})
				return nil, ctx.Err()
			case <-w.done:
				return nil, &session.Error{Code: status.Unavailable, Message: "the worker exited"}
			case line := <-ch:
				var r struct {
					Result json.RawMessage `json:"result"`
					Item   json.RawMessage `json:"item"`
					Error  *struct {
						Code    string `json:"code"`
						Message string `json:"message"`
					} `json:"error"`
				}
				if err := json.Unmarshal(line, &r); err != nil {
					return nil, &session.Error{Code: status.Internal, Message: "the worker: " + err.Error()}
				}
				switch {
				case r.Error != nil:
					return nil, &session.Error{Code: codeFromName(r.Error.Code), Message: r.Error.Message}
				case r.Item != nil:
					v, err := decodeOut(f, m.Output, r.Item)
					if err != nil {
						return nil, err
					}
					if err := c.Send(ctx, v); err != nil {
						return nil, err
					}
				default:
					if m.Output.IsStream() {
						return nil, nil
					}
					return decodeOut(f, m.Output, r.Result)
				}
			}
		}
	}
}

func codeFromName(n string) status.Code {
	for c := status.Code(0); c <= status.MaxCore; c++ {
		s := c.String()
		var b strings.Builder
		for i, r := range s {
			if r >= 'A' && r <= 'Z' {
				if i > 0 {
					b.WriteByte('_')
				}
				r += 'a' - 'A'
			}
			b.WriteRune(r)
		}
		if b.String() == n || s == n {
			return c
		}
	}
	return status.Unknown
}

const specTemplate = `{
  "id": %q,
  "join": "sparrow://node?url=wss://hub.example.com/sparrow/ws&id=%s",
  "facets": [{
    "version": "1.0.0",
    "types": [
      {"name": "Greeting", "fields": [{"name": "name", "type": "string"}, {"name": "excited", "type": "bool?"}]}
    ],
    "methods": [
      {"name": "hello", "input": "Greeting", "output": "string",
       "exec": ["sh", "-c", "jq -r '\"hello \" + .name'"],
       "description": "Greets someone"},
      {"name": "uptime", "input": "unit", "output": "string", "exec": ["uptime"]}
    ]
  }]
}
`

// nodeMain is "sparrow node init|run".
func nodeMain(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: sparrow node init [ID] > node.json | sparrow node run node.json | sparrow node check node.json")
		os.Exit(2)
	}
	switch args[0] {
	case "init":
		id := "my-node"
		if len(args) > 1 {
			id = args[1]
		}
		fmt.Printf(specTemplate, id, id)
	case "check":
		if len(args) != 2 {
			die(errors.New("usage: sparrow node check node.json"))
		}
		spec, _, err := loadSpec(args[1])
		if err != nil {
			die(err)
		}
		for _, fs := range spec.Facets {
			fs.Name = facetName(spec.ID, fs.Name)
			if _, err := buildFacet(fs, func(methodSpec, *schema.Facet) session.HandlerFunc { return nil }); err != nil {
				die(fmt.Errorf("facet %s: %w", fs.Name, err))
			}
		}
		fmt.Println("ok")
	case "run":
		runNode(args[1:])
	default:
		die(fmt.Errorf("unknown node command %q", args[0]))
	}
}

func loadSpec(path string) (*nodeSpec, string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	var s nodeSpec
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&s); err != nil {
		return nil, "", fmt.Errorf("%s: %w", path, err)
	}
	dir, _ := filepath.Abs(filepath.Dir(path))
	if len(s.Facets) == 0 {
		return nil, "", fmt.Errorf("%s lists no facets", path)
	}
	return &s, dir, nil
}

func runNode(args []string) {
	fs := flag.NewFlagSet("sparrow node run", flag.ExitOnError)
	join := fs.String("join", os.Getenv("SPARROW_NODE"), "the sparrow://node link (overrides the spec's join)")
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		die(errors.New("usage: sparrow node run [-join sparrow://node?...] node.json"))
	}
	spec, dir, err := loadSpec(fs.Arg(0))
	if err != nil {
		die(err)
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	linkText := spec.Join
	if *join != "" {
		linkText = *join
	}
	var link *client.NodeLink
	if linkText == "" {
		// The desktop app's hub on this computer.
		lh, err := client.ReadLocalHub()
		if err != nil {
			die(fmt.Errorf("the node needs a sparrow://node link (\"join\" in the spec, -join or SPARROW_NODE): %w", err))
		}
		if spec.ID == "" {
			die(errors.New("the spec needs an id to join the local hub"))
		}
		link = lh.NodeLink(spec.ID)
		log.Info("joining the hub of this computer", "url", lh.WebSocket)
	} else if link, err = client.ParseNodeLink(linkText); err != nil {
		die(err)
	}
	if spec.ID != "" && link.ID != spec.ID {
		log.Warn("the link names another node ID than the spec", "spec", spec.ID, "link", link.ID)
	}
	var w *worker
	if len(spec.Worker) > 0 {
		if w, err = startWorker(spec.Worker, dir, log); err != nil {
			die(fmt.Errorf("starting the worker: %w", err))
		}
	}
	var facets []*nd.Facet
	var names []string
	for _, fsp := range spec.Facets {
		fsp.Name = facetName(link.ID, fsp.Name)
		f, err := buildFacet(fsp, func(ms methodSpec, f *schema.Facet) session.HandlerFunc {
			if ms.Worker {
				if w == nil {
					return func(context.Context, *session.ServerCall) (any, error) {
						return nil, &session.Error{Code: status.Unimplemented, Message: "the spec names no worker"}
					}
				}
				return w.handler(ms, f)
			}
			return execHandler(ms, f, dir)
		})
		if err != nil {
			die(fmt.Errorf("facet %s: %w", fsp.Name, err))
		}
		facets = append(facets, f)
		names = append(names, fsp.Name)
	}
	state := spec.State
	if state == "" {
		state = filepath.Join(dir, ".sparrow-node", link.ID)
	} else if !filepath.IsAbs(state) {
		state = filepath.Join(dir, state)
	}
	ctx, cancel := cmdContext(0)
	defer cancel()
	j := &client.Join{Link: link, KeyPath: filepath.Join(state, "key"), CredentialPath: filepath.Join(state, "credential"),
		Facets: names, Description: "sparrow node run " + filepath.Base(fs.Arg(0)), Out: os.Stderr}
	auth, err := j.Auth(ctx)
	if err != nil {
		die(err)
	}
	n := nd.New(nd.Options{ID: link.ID, Auth: auth, Logger: log})
	principalNode = n
	for _, f := range facets {
		if _, err := n.Add(ctx, f); err != nil {
			die(err)
		}
	}
	log.Info("node running", "id", link.ID, "hub", link.URL, "facets", strings.Join(names, ","))
	err = n.RunDial(ctx, link.URL, link.DialOptions())
	sctx, scancel := context.WithTimeout(context.Background(), 5*time.Second)
	n.Shutdown(sctx)
	scancel()
	if w != nil {
		_ = w.in.Close()
		select {
		case <-w.done:
		case <-time.After(3 * time.Second):
			_ = w.cmd.Process.Kill()
		}
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		die(err)
	}
}
