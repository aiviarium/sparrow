package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/wire"
)

const workerPy = `import json, sys
for line in sys.stdin:
    r = json.loads(line)
    if r.get("method") == "cmd-tools/add":
        p = r["params"]
        print(json.dumps({"id": r["id"], "result": p["a"] + p["b"]}), flush=True)
    elif r.get("method") == "cmd-tools/count":
        for i in range(1, r["params"] + 1):
            print(json.dumps({"id": r["id"], "item": i}), flush=True)
        print(json.dumps({"id": r["id"], "result": None}), flush=True)
    else:
        print(json.dumps({"id": r["id"], "error": {"code": "not_found", "message": "no such method"}}), flush=True)
`

const toolsSpec = `{
  "id": "cmd-tools",
  "worker": ["python3", "worker.py"],
  "facets": [{
    "version": "1.0.0",
    "types": [{"name": "Pair", "fields": [{"name": "a", "type": "int"}, {"name": "b", "type": "int"}]}],
    "methods": [
      {"name": "echo", "input": "string", "output": "string", "exec": ["cat"]},
      {"name": "fail", "input": "unit", "output": "unit", "exec": ["sh", "-c", "echo broken >&2; exit 3"]},
      {"name": "add", "input": "Pair", "output": "int", "worker": true},
      {"name": "count", "input": "uint", "output": "stream uint", "worker": true}
    ]
  }]
}`

// sparrow node run enrolls with a token and serves exec and worker methods;
// sparrow call reaches them.
func TestNodeRunAndCall(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	st, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h, err := hub.New(hub.Options{Store: st, Bootstrap: []hub.Credential{{Token: "adm", Principal: "user:admin"}},
		Tokens: []hub.Credential{{Token: "alice", Principal: "user:alice"}}, Keys: true, Enroll: &hub.EnrollOptions{}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(time.Second)
	snap := h.Admin().Get()
	doc := snap.Config.Clone()
	doc.Grants = []admin.Grant{{Principal: "user:alice", Target: "cmd-tools", Level: admin.LevelUse}}
	if _, err := h.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h.WebSocketHandler(nil))
	defer srv.Close()
	ws := "ws" + strings.TrimPrefix(srv.URL, "http")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adm := node.New(node.Options{Auth: &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, "adm")}})
	if err := adm.Dial(ctx, ws, node.DialOptions{}); err != nil {
		t.Fatal(err)
	}
	defer adm.Close()
	out, err := adm.Call(ctx, hub.EnrollFacetName, "mintToken", value.Struct{0: "cmd-"})
	if err != nil {
		t.Fatal(err)
	}
	link := (&client.NodeLink{URL: ws, ID: "cmd-tools", Enroll: out.(value.Struct)[0].(string)}).String()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "worker.py"), []byte(workerPy), 0o644); err != nil {
		t.Fatal(err)
	}
	spec := filepath.Join(dir, "node.json")
	if err := os.WriteFile(spec, []byte(toolsSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := exec.Command(sparrowBin, "node", "check", spec).CombinedOutput(); err != nil {
		t.Fatalf("node check: %v\n%s", err, b)
	}
	p := testutil.StartProc(t, "node run", sparrowBin, "node", "run", "-join", link, spec)
	defer p.Stop()

	call := func(args ...string) (string, error) {
		cmd := exec.Command(sparrowBin, append([]string{"call", "-hub", ws, "-token", "alice", "-timeout", "10s"}, args...)...)
		b, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(b)), err
	}
	var got string
	testutil.Eventually(t, 15*time.Second, func() bool {
		got, err = call("cmd-tools", "echo", `"hi there"`)
		return err == nil
	}, "tools.echo never answered: %v %s\n%s", err, got, p.Log())
	if got != `"hi there"` {
		t.Fatalf("echo: %s", got)
	}
	if got, err = call("cmd-tools", "add", `{"a": 2, "b": 40}`); err != nil || got != "42" {
		t.Fatalf("add: %v %s", err, got)
	}
	if got, err = call("cmd-tools", "count", "3"); err != nil || got != "1\n2\n3" {
		t.Fatalf("count: %v %q", err, got)
	}
	// A method with a unit input takes no input, or the empty object; anything else is said plainly.
	for _, args := range [][]string{{"cmd-tools", "fail"}, {"cmd-tools", "fail", "{}"}, {"cmd-tools", "fail", "null"}} {
		if got, err = call(args...); err == nil || !strings.Contains(got, "broken") {
			t.Fatalf("%v: %v %s", args, err, got)
		}
	}
	if got, err = call("cmd-tools", "fail", `{"a": 1}`); err == nil || !strings.Contains(got, "cmd-tools.fail takes no input") {
		t.Fatalf("fail with input: %v %s", err, got)
	}
	// sparrow rpc serves the bridge's calls over standard input and output:
	// a unary call answers, a server stream isn't carried, a failure is an error object.
	rpc := exec.Command(sparrowBin, "rpc", "-hub", ws, "-token", "alice")
	rpc.Stdin = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"cmd-tools/add","params":{"a":1,"b":2}}` + "\n" +
		`{"jsonrpc":"2.0","id":2,"method":"cmd-tools/count","params":2}` + "\n" +
		`{"jsonrpc":"2.0","id":3,"method":"cmd-tools/fail"}` + "\n")
	b, err := rpc.Output()
	if err != nil {
		t.Fatalf("rpc: %v %s", err, b)
	}
	answers := map[float64]map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("rpc: %v %s", err, b)
		}
		answers[m["id"].(float64)] = m
	}
	code := func(id float64) any {
		e, _ := answers[id]["error"].(map[string]any)
		return e["code"]
	}
	if answers[1]["result"] != float64(3) || code(2) != float64(-32601) || code(3) == nil || !strings.Contains(string(b), "broken") {
		t.Fatalf("rpc: %s", b)
	}
	// The credential was stored for the next start.
	if _, err := os.Stat(filepath.Join(dir, ".sparrow-node", "cmd-tools", "credential")); err != nil {
		t.Fatal(err)
	}
}
