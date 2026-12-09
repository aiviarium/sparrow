package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aiviarium/sparrow/heron/internal/tools/query"
)

func testEngine(t *testing.T, entry string) *query.Engine {
	t.Helper()
	if entry == "" {
		entry = filepath.Join("..", "query", "testdata", "tree", "index.heron")
	}
	eng, err := query.New(entry, "")
	if err != nil {
		t.Fatal(err)
	}
	return eng
}

// session connects a client to a server over the SDK's in-memory
// transport, as stdio connects them in production.
func session(t *testing.T, eng *query.Engine) *sdk.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := sdk.NewInMemoryTransports()
	srv := newServer(eng)
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	client := sdk.NewClient(&sdk.Implementation{Name: "heron-test", Version: "1"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func call[T any](t *testing.T, cs *sdk.ClientSession, name string, args any) (T, *sdk.CallToolResult) {
	t.Helper()
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: m})
	if err != nil {
		t.Fatal(err)
	}
	var out T
	if res.StructuredContent != nil {
		b, err := json.Marshal(res.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
	}
	return out, res
}

func textOf(res *sdk.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if t, ok := c.(*sdk.TextContent); ok {
			b.WriteString(t.Text)
		}
	}
	return b.String()
}

func TestToolsAndDescriptions(t *testing.T) {
	cs := session(t, testEngine(t, ""))
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"search":   "Find spec nodes by id, term, title or words, or the nodes a source file implements. Call it first to locate the rules for a task.",
		"read":     "Read one spec node as Markdown with its references and what references it; for a rule, an exact checklist to compare an implementation against.",
		"check":    "Check the spec tree and list its problems, errors first.",
		"term":     "Look up a domain term's definition and aliases.",
		"impact":   "List what a change to a node or file touches: referencing nodes, covering scenarios and tests, implementing projects and contract surfaces.",
		"workflow": "Call to read a Heron workflow's roles, steps and gates before running it.",
	}
	if len(res.Tools) != len(want) {
		t.Fatalf("tools: %v", res.Tools)
	}
	for _, tool := range res.Tools {
		if want[tool.Name] != tool.Description {
			t.Errorf("%s: description %q", tool.Name, tool.Description)
		}
		if tool.InputSchema == nil {
			t.Errorf("%s: no input schema", tool.Name)
		}
	}
}

// The workflow tool lists the workflows' names and descriptions, or one
// plan as structured content and one line per step.
func TestWorkflowTool(t *testing.T) {
	cs := session(t, testEngine(t, filepath.Join("..", "..", "..", "examples", "skills", "index.heron")))
	list, res := call[query.WorkflowOut](t, cs, "workflow", query.WorkflowIn{})
	if len(list.Workflows) != 1 || list.Workflows[0].Name != "review-then-fix" || list.Workflows[0].Description == "" {
		t.Fatalf("workflow list: %+v", list)
	}
	if text := textOf(res); !strings.Contains(text, "review-then-fix: Review a change") {
		t.Errorf("list text: %q", text)
	}
	one, res := call[query.WorkflowOut](t, cs, "workflow", query.WorkflowIn{Name: "review-then-fix"})
	if one.Plan == nil || len(one.Plan.Steps) != 3 || one.Plan.Steps[0].ID != "review" {
		t.Fatalf("workflow plan: %+v", one)
	}
	if text := textOf(res); !strings.Contains(text, "review (step, reviewer)") || !strings.Contains(text, "approve (gate)") {
		t.Errorf("plan text: %q", text)
	}
	_, res = call[query.WorkflowOut](t, cs, "workflow", query.WorkflowIn{Name: "nope"})
	if !strings.Contains(textOf(res), "not_found") {
		t.Errorf("a missing workflow: %q", textOf(res))
	}
}

func TestEveryTool(t *testing.T) {
	cs := session(t, testEngine(t, ""))

	search, res := call[query.SearchOut](t, cs, "search", query.SearchIn{Query: "checkout.pay_once", Limit: 2})
	if len(search.Hits) == 0 || search.Hits[0].ID != "checkout.pay_once" || !search.TreeChecks {
		t.Errorf("search: %+v", search)
	}
	if !strings.Contains(textOf(res), "checkout.pay_once") {
		t.Errorf("search text: %q", textOf(res))
	}

	read, res := call[query.ReadOut](t, cs, "read", map[string]string{"id": "checkout.pay_once"})
	if read.Kind != "rule" || len(read.Checklist) == 0 || !strings.Contains(read.Markdown, "charge the order once") {
		t.Errorf("read: %+v", read)
	}
	if !strings.Contains(textOf(res), "checklist:") {
		t.Errorf("read text: %q", textOf(res))
	}

	check, res := call[query.CheckOut](t, cs, "check", query.CheckIn{})
	if !check.TreeChecks || len(check.Diagnostics) != 0 || textOf(res) != "no diagnostics" {
		t.Errorf("check: %+v, text %q", check, textOf(res))
	}

	term, res := call[query.TermOut](t, cs, "term", map[string]string{"name": "sum"})
	if term.ID != "checkout.order_total" || !strings.Contains(term.Definition, "sum of an order's lines") {
		t.Errorf("term: %+v", term)
	}
	if !strings.Contains(textOf(res), "sum of an order's lines") {
		t.Errorf("term text: %q", textOf(res))
	}

	impact, res := call[query.ImpactOut](t, cs, "impact", query.ImpactIn{ID: "checkout.pay_once"})
	if !hasRef(impact.Surfaces, "double_charge") || !hasRef(impact.CoveredBy, "checkout.double_click") {
		t.Errorf("impact: %+v", impact)
	}
	if !strings.Contains(textOf(res), "surfaces:") {
		t.Errorf("impact text: %q", textOf(res))
	}
}

func hasRef(refs []query.Ref, id string) bool {
	for _, r := range refs {
		if r.ID == id {
			return true
		}
	}
	return false
}

func TestNotFoundAndSuggestions(t *testing.T) {
	cs := session(t, testEngine(t, ""))
	_, res := call[query.ReadOut](t, cs, "read", map[string]string{"id": "checkout.pay_onc"})
	if !res.IsError {
		t.Fatalf("read of no node isn't an error: %+v", res)
	}
	if !strings.Contains(textOf(res), "not_found") || !strings.Contains(textOf(res), "checkout.pay_once") {
		t.Errorf("not found text: %q", textOf(res))
	}
}

func TestRecheckAfterEdit(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join("..", "query", "testdata", "tree")
	if err := copyTree(src, dir); err != nil {
		t.Fatal(err)
	}
	cs := session(t, testEngine(t, filepath.Join(dir, "index.heron")))
	before, _ := call[query.CheckOut](t, cs, "check", query.CheckIn{})
	if !before.TreeChecks {
		t.Fatalf("fixture doesn't check: %+v", before.Diagnostics)
	}
	shop := filepath.Join(dir, "shop.heron")
	b, err := os.ReadFile(shop)
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, []byte("\nbroken { | See [nowhere](#no.such.node). }\n")...)
	if err := os.WriteFile(shop, b, 0o644); err != nil {
		t.Fatal(err)
	}
	after, _ := call[query.CheckOut](t, cs, "check", query.CheckIn{})
	if after.TreeChecks || len(after.Diagnostics) == 0 {
		t.Fatalf("after the edit: %+v", after)
	}
	search, _ := call[query.SearchOut](t, cs, "search", query.SearchIn{Query: "checkout"})
	if search.TreeChecks {
		t.Error("search after the edit says tree_checks true")
	}
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
}
