package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/keyauth"
	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// hubFlags are the flags every client command takes.
type hubFlags struct {
	hub     string
	token   string
	keyFile string
	timeout time.Duration
}

func (h *hubFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&h.hub, "hub", os.Getenv("SPARROW_HUB"), "the hub: its web address (https://hub.example.com), or a session endpoint (wss://.../sparrow/ws)")
	fs.StringVar(&h.token, "token", os.Getenv("SPARROW_TOKEN"), "a bearer token instead of the saved sign-in")
	fs.StringVar(&h.keyFile, "key", os.Getenv("SPARROW_KEY"), "sign in with the key in this file (made if missing) instead")
	fs.DurationVar(&h.timeout, "timeout", 60*time.Second, "how long the command may take (0: no limit)")
}

// loginStore keeps sign-ins by hub, in the user's config directory.
type loginStore struct {
	path string
	mu   sync.Mutex
}

type savedLogin struct {
	Issuer   string         `json:"issuer,omitempty"`
	ClientID string         `json:"clientId,omitempty"`
	Scopes   []string       `json:"scopes,omitempty"`
	Tokens   *client.Tokens `json:"tokens,omitempty"`
	Token    string         `json:"token,omitempty"`
}

func defaultLogins() *loginStore {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return &loginStore{path: filepath.Join(dir, "sparrow", "logins.json")}
}

func (s *loginStore) all() map[string]*savedLogin {
	m := map[string]*savedLogin{}
	b, err := os.ReadFile(s.path)
	if err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func (s *loginStore) get(base string) *savedLogin {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.all()[base]
}

func (s *loginStore) put(base string, l *savedLogin) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.all()
	if l == nil {
		delete(m, base)
	} else {
		m[base] = l
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// webBase returns the hub's web origin for a hub address, or "" for a
// session endpoint.
func webBase(hub string) string {
	u, err := url.Parse(hub)
	if err != nil {
		return ""
	}
	if (u.Scheme == "http" || u.Scheme == "https") && !strings.HasPrefix(u.Path, "/sparrow/") {
		return strings.TrimRight(u.Scheme+"://"+u.Host+u.Path, "/")
	}
	return ""
}

// wsEndpoint returns the WebSocket endpoint for a hub address.
func wsEndpoint(hub string) string {
	if b := webBase(hub); b != "" {
		return "ws" + strings.TrimPrefix(b, "http") + "/sparrow/ws"
	}
	return hub
}

func discoverAuth(ctx context.Context, base string) (*web.AuthDiscovery, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/sparrow/auth", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &web.AuthDiscovery{Modes: []string{"bearer"}}, nil
	}
	var d web.AuthDiscovery
	return &d, json.NewDecoder(resp.Body).Decode(&d)
}

// tokens returns the token source for a hub: -token, else the saved
// sign-in (renewed as needed), else none.
func (h *hubFlags) tokens(base string) client.TokenSource {
	if h.token != "" {
		return client.StaticToken(h.token)
	}
	store := defaultLogins()
	l := store.get(base)
	if l == nil {
		return nil
	}
	if l.Token != "" {
		return client.StaticToken(l.Token)
	}
	if l.Tokens == nil {
		return nil
	}
	return &client.OIDCSource{
		OIDC: &client.OIDC{Issuer: l.Issuer, ClientID: l.ClientID, Scopes: l.Scopes},
		Load: func() (*client.Tokens, error) {
			if cur := store.get(base); cur != nil && cur.Tokens != nil {
				return cur.Tokens, nil
			}
			return nil, client.ErrSignedOut
		},
		Save: func(t *client.Tokens) error {
			cur := store.get(base)
			if cur == nil {
				cur = l
			}
			cur.Tokens = t
			return store.put(base, cur)
		},
	}
}

// conn is a client session with a hub.
type conn struct {
	s     *session.Session
	close func()
}

// connect opens a client session: with a key straight to the session
// endpoint, otherwise through the hub's Web Profile with the token (or
// straight to a session endpoint with it as a bearer credential).
func (h *hubFlags) connect(ctx context.Context) (*conn, error) { return h.connectWith(ctx, nil) }

// connectWith is connect with a session configuration of the caller's, such
// as a hook on the hub's schema updates.
func (h *hubFlags) connectWith(ctx context.Context, cfg func(*session.Config)) (*conn, error) {
	if h.hub == "" && h.token == "" && h.keyFile == "" {
		return connectLocal(ctx, cfg)
	}
	if h.hub == "" {
		return nil, errors.New("which hub? Give -hub or set SPARROW_HUB")
	}
	if h.keyFile != "" {
		k, err := keyauth.LoadOrCreate(h.keyFile)
		if err != nil {
			return nil, err
		}
		ep := wsEndpoint(h.hub)
		c, err := dialDirect(ctx, ep, k.Auth(keyauth.Audience(ep), time.Now()), cfg, node.DialOptions{})
		return c, explainKeyRefusal(k, err)
	}
	base := webBase(h.hub)
	if base == "" {
		var auth *wire.Auth
		if h.token != "" {
			auth = &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, h.token)}
		}
		return dialDirect(ctx, h.hub, auth, cfg, node.DialOptions{})
	}
	o := client.Options{Base: base, Tokens: h.tokens(base), Client: web.ClientInfo{Name: "sparrow", Version: buildVersion()}}
	if cfg != nil {
		cfg(&o.Session)
	}
	c, err := client.Connect(ctx, o)
	if err != nil {
		if client.IsAuth(err) {
			return nil, fmt.Errorf("%w (sign in with: sparrow login %s)", err, base)
		}
		return nil, err
	}
	return &conn{s: c.Session, close: c.Close}, nil
}

func dialDirect(ctx context.Context, endpoint string, auth *wire.Auth, cfg func(*session.Config), do node.DialOptions) (*conn, error) {
	n := node.New(node.Options{Auth: auth, Session: cfg})
	if err := n.Dial(ctx, endpoint, do); err != nil {
		return nil, err
	}
	return &conn{s: n.Session(), close: n.Close}, nil
}

func (c *conn) schema() *schema.Schema {
	if st := c.s.PeerSchema(); st != nil {
		return st.Schema()
	}
	return &schema.Schema{}
}

func (c *conn) facet(name string) (*schema.Facet, error) {
	sc := c.schema()
	for i := range sc.Facets {
		if sc.Facets[i].Name == name {
			return &sc.Facets[i], nil
		}
	}
	return nil, fmt.Errorf("the hub lists no facet %q for you (see: sparrow facets)", name)
}

func cmdContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	if timeout <= 0 {
		return ctx, stop
	}
	tctx, cancel := context.WithTimeout(ctx, timeout)
	return tctx, func() { cancel(); stop() }
}

func die(err error) {
	fmt.Fprintln(os.Stderr, "sparrow:", err)
	os.Exit(1)
}

// loginMain is "sparrow login URL": signs in to a hub and keeps the
// sign-in for the other commands.
func loginMain(args []string) {
	fs := flag.NewFlagSet("sparrow login", flag.ExitOnError)
	token := fs.String("token", "", "keep this bearer token instead of signing in with OIDC (read from standard input with -)")
	device := fs.Bool("device", false, "sign in with a code on another device instead of opening a browser here")
	issuer := fs.String("issuer", "", "the ID of the issuer to sign in with (default: the first the hub lists)")
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: sparrow login [-token TOKEN|-] [-device] [-issuer ID] https://hub.example.com")
		os.Exit(2)
	}
	base := webBase(fs.Arg(0))
	if base == "" {
		die(errors.New("give the hub's web address, such as https://hub.example.com"))
	}
	store := defaultLogins()
	if *token != "" {
		t := *token
		if t == "-" {
			b, err := io.ReadAll(os.Stdin)
			if err != nil {
				die(err)
			}
			t = strings.TrimSpace(string(b))
		}
		if err := store.put(base, &savedLogin{Token: t}); err != nil {
			die(err)
		}
		fmt.Fprintln(os.Stderr, "kept the token for", base)
		return
	}
	ctx, cancel := cmdContext(10 * time.Minute)
	defer cancel()
	d, err := discoverAuth(ctx, base)
	if err != nil {
		die(err)
	}
	is, err := pickIssuer(d, *issuer)
	if err != nil {
		die(fmt.Errorf("%s: %w", base, err))
	}
	o := &client.OIDC{Issuer: is.Issuer, ClientID: is.ClientID, Scopes: is.Scopes, Out: os.Stderr, Command: "sparrow login"}
	var t *client.Tokens
	if *device {
		t, err = o.Device(ctx)
	} else {
		t, err = o.AuthCode(ctx)
	}
	if err != nil {
		die(err)
	}
	if err := store.put(base, &savedLogin{Issuer: o.Issuer, ClientID: o.ClientID, Scopes: o.Scopes, Tokens: t}); err != nil {
		die(err)
	}
	fmt.Fprintln(os.Stderr, "signed in to", base)
}

// pickIssuer chooses the issuer to sign in with from a hub's discovery: the
// one with the given ID, else the first. A hub that lists no issuers but an
// oidc entry offers that one.
func pickIssuer(d *web.AuthDiscovery, id string) (*web.OIDCDiscoveryInfo, error) {
	list := d.Issuers
	if len(list) == 0 && d.OIDC != nil {
		list = []web.OIDCDiscoveryInfo{*d.OIDC}
	}
	var ids []string
	for i := range list {
		if list[i].Issuer == "" {
			continue
		}
		if id == "" || list[i].ID == id {
			return &list[i], nil
		}
		ids = append(ids, list[i].ID)
	}
	if len(ids) == 0 {
		return nil, errors.New("offers no OIDC sign-in; use -token")
	}
	return nil, fmt.Errorf("no issuer %q; it offers %s", id, strings.Join(ids, ", "))
}

// logoutMain is "sparrow logout URL".
func logoutMain(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: sparrow logout https://hub.example.com")
		os.Exit(2)
	}
	if err := defaultLogins().put(webBase(args[0]), nil); err != nil {
		die(err)
	}
}

// facetsMain is "sparrow facets": the facets the hub lists for you.
func facetsMain(args []string) {
	fs := flag.NewFlagSet("sparrow facets", flag.ExitOnError)
	var h hubFlags
	h.register(fs)
	asJSON := fs.Bool("json", false, "print JSON")
	_ = fs.Parse(args)
	ctx, cancel := cmdContext(h.timeout)
	defer cancel()
	c, err := h.connect(ctx)
	if err != nil {
		die(err)
	}
	defer c.close()
	sc := c.schema()
	type row struct {
		Name    string   `json:"name"`
		Version string   `json:"version"`
		Methods []string `json:"methods"`
	}
	var rows []row
	for _, f := range sc.Facets {
		r := row{Name: f.Name, Version: f.Version}
		for _, s := range f.Services {
			for _, m := range s.Methods {
				r.Methods = append(r.Methods, s.Name+"."+m.Name)
			}
		}
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	if *asJSON {
		_ = json.NewEncoder(os.Stdout).Encode(rows)
		return
	}
	for _, r := range rows {
		fmt.Printf("%-32s %-10s %d methods\n", r.Name, r.Version, len(r.Methods))
	}
}

// typeName writes a type reference for people.
func typeName(f *schema.Facet, t schema.TypeRef) string {
	switch t.Kind {
	case schema.RefList:
		return "[" + typeName(f, *t.Elem) + "]"
	case schema.RefMap:
		return "{" + typeName(f, *t.Key) + ": " + typeName(f, *t.Elem) + "}"
	case schema.RefOptional:
		return typeName(f, *t.Elem) + "?"
	case schema.RefStream:
		return "stream " + typeName(f, *t.Elem)
	case schema.RefByteStream:
		return "bytes stream"
	}
	if n, ok := builtinNames[t.ID]; ok {
		return n
	}
	if td := f.Type(t.ID); td != nil {
		return td.Name
	}
	return fmt.Sprintf("#%d", t.ID)
}

var builtinNames = map[uint64]string{
	schema.TypeUnit: "unit", schema.TypeBool: "bool", schema.TypeInt: "int", schema.TypeUint: "uint",
	schema.TypeFloat32: "float32", schema.TypeFloat64: "float64", schema.TypeString: "string", schema.TypeBytes: "bytes",
	schema.TypeTimestamp: "timestamp", schema.TypeUUID: "uuid", schema.TypeDynamic: "dynamic", schema.TypeSymbol: "symbol",
}

// describeMain is "sparrow describe FACET": its methods and types.
func describeMain(args []string) {
	fs := flag.NewFlagSet("sparrow describe", flag.ExitOnError)
	var h hubFlags
	h.register(fs)
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: sparrow describe [-hub URL] FACET")
		os.Exit(2)
	}
	ctx, cancel := cmdContext(h.timeout)
	defer cancel()
	c, err := h.connect(ctx)
	if err != nil {
		die(err)
	}
	defer c.close()
	f, err := c.facet(fs.Arg(0))
	if err != nil {
		die(err)
	}
	fmt.Printf("facet %s %s\n", f.Name, f.Version)
	for _, s := range f.Services {
		fmt.Printf("\nservice %s\n", s.Name)
		for _, m := range s.Methods {
			kind := ""
			if m.IsNotification() {
				kind = "  (notification)"
			}
			fmt.Printf("  %s(%s) -> %s%s\n", m.Name, typeName(f, m.Input), typeName(f, m.Output), kind)
		}
	}
	for _, td := range f.Types {
		switch td.Kind {
		case schema.KindStruct, schema.KindUnion:
			word := "struct"
			if td.Kind == schema.KindUnion {
				word = "union"
			}
			fmt.Printf("\n%s %s\n", word, td.Name)
			for _, fd := range td.Fields {
				if fd.Removed() {
					continue
				}
				opt := ""
				if fd.Optional() {
					opt = "?"
				}
				fmt.Printf("  %s%s: %s\n", fd.Name, opt, typeName(f, fd.Type))
			}
		case schema.KindEnum:
			var vs []string
			for _, id := range td.Values {
				if sg := f.Sigil(id); sg != nil {
					vs = append(vs, sg.Name)
				}
			}
			fmt.Printf("\nenum %s: %s\n", td.Name, strings.Join(vs, " | "))
		case schema.KindAlias:
			fmt.Printf("\nalias %s = %s\n", td.Name, typeName(f, td.Target))
		}
	}
}

func parseJSONArg(s string) (any, error) {
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		// A bare word is a string.
		return s, nil
	}
	return v, nil
}

// invoke makes one call with JSON input; out gets each output (one for a
// unary method, each item of a stream).
func invoke(ctx context.Context, c *conn, facetName, method string, input any, items <-chan any, out func(any) error) error {
	f, err := c.facet(facetName)
	if err != nil {
		return err
	}
	m, err := node.MethodByName(f, method)
	if err != nil {
		return err
	}
	if m.Input.Kind == schema.RefByteStream || m.Output.Kind == schema.RefByteStream {
		return fmt.Errorf("%s.%s carries a byte stream, which the sparrow command does not handle", facetName, method)
	}
	var in any
	if !m.Input.IsStream() {
		if in, err = value.FromJSON(f, m.Input, input); err != nil {
			return &session.Error{Code: status.InvalidArgument, Message: err.Error()}
		}
	}
	if m.IsNotification() {
		return c.s.Notify(ctx, f.ID, m.ID, in)
	}
	cc, err := c.s.Call(ctx, f.ID, m.ID, in, nil)
	if err != nil {
		return err
	}
	if m.Input.IsStream() {
		for it := range items {
			v, err := value.FromJSON(f, m.Input, it)
			if err != nil {
				_ = cc.Cancel(status.InvalidArgument)
				return &session.Error{Code: status.InvalidArgument, Message: err.Error()}
			}
			if err := cc.Send(ctx, v); err != nil {
				return err
			}
		}
		if err := cc.CloseSend(nil); err != nil {
			return err
		}
	}
	if !m.Output.IsStream() {
		v, err := cc.Response(ctx)
		if err != nil {
			return err
		}
		return out(value.ToJSON(f, m.Output, v))
	}
	for {
		v, err := cc.Recv(ctx)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := out(value.ToJSON(f, m.Output, v)); err != nil {
			return err
		}
	}
}

// callMain is "sparrow call FACET METHOD [INPUT]": INPUT is JSON (a bare
// word is a string); for a stream input, standard input holds one JSON
// value per line. Output is JSON, one line per stream item, printed as it
// comes: -timeout bounds connecting, and a stream is followed until it ends
// or is interrupted.
func callMain(args []string) {
	fs := flag.NewFlagSet("sparrow call", flag.ExitOnError)
	var h hubFlags
	h.register(fs)
	_ = fs.Parse(args)
	if fs.NArg() < 2 || fs.NArg() > 3 {
		fmt.Fprintln(os.Stderr, "usage: sparrow call [-hub URL] FACET METHOD [INPUT-JSON]")
		os.Exit(2)
	}
	var input any
	if fs.NArg() == 3 {
		input, _ = parseJSONArg(fs.Arg(2))
	}
	ctx, cancel := cmdContext(0)
	defer cancel()
	dctx, dcancel := context.WithCancel(ctx)
	if h.timeout > 0 {
		dctx, dcancel = context.WithTimeout(ctx, h.timeout)
	}
	defer dcancel()
	c, err := h.connect(dctx)
	if err != nil {
		die(err)
	}
	defer c.close()
	if f, err := c.facet(fs.Arg(0)); err == nil {
		if m, err := node.MethodByName(f, fs.Arg(1)); err == nil && !m.Output.IsStream() {
			ctx = dctx
		}
	}
	items := make(chan any)
	go func() {
		defer close(items)
		sc := bufio.NewScanner(os.Stdin)
		sc.Buffer(make([]byte, 64<<10), 16<<20)
		for sc.Scan() {
			if line := strings.TrimSpace(sc.Text()); line != "" {
				v, _ := parseJSONArg(line)
				items <- v
			}
		}
	}()
	enc := json.NewEncoder(os.Stdout)
	err = invoke(ctx, c, fs.Arg(0), fs.Arg(1), input, items, func(v any) error { return enc.Encode(v) })
	if err != nil {
		die(err)
	}
}

// rpcMain is "sparrow rpc": JSON-RPC 2.0 over standard input and output,
// one message per line, on one session. The method is "<facet>/<method>",
// params the input; a stream input takes params as an array of items, and
// a stream output answers with an array of items.
func rpcMain(args []string) {
	fs := flag.NewFlagSet("sparrow rpc", flag.ExitOnError)
	var h hubFlags
	h.register(fs)
	_ = fs.Parse(args)
	ctx, cancel := cmdContext(0)
	defer cancel()
	cctx, ccancel := context.WithTimeout(ctx, 30*time.Second)
	c, err := h.connect(cctx)
	ccancel()
	if err != nil {
		die(err)
	}
	defer c.close()
	var wmu sync.Mutex
	enc := json.NewEncoder(os.Stdout)
	reply := func(v any) {
		wmu.Lock()
		defer wmu.Unlock()
		_ = enc.Encode(v)
	}
	var wg sync.WaitGroup
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			reply(map[string]any{"jsonrpc": "2.0", "id": nil, "error": map[string]any{"code": -32700, "message": err.Error()}})
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			var params any
			if len(req.Params) > 0 {
				d := json.NewDecoder(strings.NewReader(string(req.Params)))
				d.UseNumber()
				_ = d.Decode(&params)
			}
			i := strings.LastIndex(req.Method, "/")
			if i <= 0 {
				reply(map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32601, "message": "the method is <facet>/<method>"}})
				return
			}
			items := make(chan any)
			go func() {
				defer close(items)
				if l, ok := params.([]any); ok {
					for _, it := range l {
						items <- it
					}
				}
			}()
			var outs []any
			stream := false
			callCtx, cancel := context.WithTimeout(ctx, h.timeout)
			defer cancel()
			err := invoke(callCtx, c, req.Method[:i], req.Method[i+1:], params, items, func(v any) error {
				outs = append(outs, v)
				return nil
			})
			if f, ferr := c.facet(req.Method[:i]); ferr == nil {
				if m, merr := node.MethodByName(f, req.Method[i+1:]); merr == nil {
					stream = m.Output.IsStream()
				}
			}
			if len(req.ID) == 0 {
				return // a notification
			}
			if err != nil {
				code := session.Code(err)
				reply(map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32000 - int(code), "message": err.Error(), "data": map[string]any{"status": code.String()}}})
				return
			}
			var result any
			if stream {
				if outs == nil {
					outs = []any{}
				}
				result = outs
			} else if len(outs) > 0 {
				result = outs[0]
			}
			reply(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
		}()
	}
	wg.Wait()
}
