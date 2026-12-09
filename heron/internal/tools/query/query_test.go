package query

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/heron/internal/core/registry"
)

func testEngine(t *testing.T) *Engine {
	t.Helper()
	eng, err := New(filepath.Join("testdata", "tree", "index.heron"), "")
	if err != nil {
		t.Fatal(err)
	}
	return eng
}

func copyTree(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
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
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func ids(hits []Hit) []string {
	var out []string
	for _, h := range hits {
		out = append(out, h.ID)
	}
	return out
}

func contains(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

func TestSearchRanking(t *testing.T) {
	eng := testEngine(t)
	cases := []struct {
		query string
		first string
	}{
		{"checkout.pay_once", "checkout.pay_once"},
		{"pay_once", "checkout.pay_once"},
		{"total", "checkout.order_total"},
		{"sum", "checkout.order_total"},
		{"double click", "checkout.double_click"},
		{"refunds.late_refund", "refunds.late_refund"},
	}
	for _, c := range cases {
		out, err := eng.Search(SearchIn{Query: c.query})
		if err != nil {
			t.Fatalf("%s: %v", c.query, err)
		}
		if len(out.Hits) == 0 || out.Hits[0].ID != c.first {
			t.Errorf("%s: first hit %v, want %s", c.query, ids(out.Hits), c.first)
		}
		if !out.TreeChecks {
			t.Errorf("%s: tree_checks false", c.query)
		}
	}
	out, err := eng.Search(SearchIn{Query: "charge", Kind: "rule"})
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range out.Hits {
		if h.Kind != "rule" {
			t.Errorf("kind filter returned %s of %s", h.ID, h.Kind)
		}
	}
	if len(out.Hits) == 0 {
		t.Error("kind filter returned no rules")
	}
}

func TestSearchFile(t *testing.T) {
	eng := testEngine(t)
	out, err := eng.Search(SearchIn{File: "services/shop/src/checkout/cart.go"})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(ids(out.Hits), "checkout") {
		t.Errorf("file lookup found %v, want checkout", ids(out.Hits))
	}
	out, err = eng.Search(SearchIn{File: "services/shop/src/other/thing.go"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Hits) != 0 {
		t.Errorf("a path outside the project's patterns found %v", ids(out.Hits))
	}
	out, err = eng.Search(SearchIn{File: "packages/types/src/total.go"})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(ids(out.Hits), "checkout.order_total") {
		t.Errorf("file lookup found %v, want checkout.order_total", ids(out.Hits))
	}
}

func TestPaging(t *testing.T) {
	eng := testEngine(t)
	first, err := eng.Search(SearchIn{Query: "order", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Hits) != 1 || first.NextCursor == "" {
		t.Fatalf("first page: %v, next %q", ids(first.Hits), first.NextCursor)
	}
	cursor, err := strconv.Atoi(first.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	second, err := eng.Search(SearchIn{Query: "order", Limit: 1, Cursor: cursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Hits) != 1 {
		t.Fatalf("second page: %v", ids(second.Hits))
	}
	if second.Hits[0].ID == first.Hits[0].ID {
		t.Errorf("paging repeated %s", first.Hits[0].ID)
	}
}

func TestReadContainerAndRule(t *testing.T) {
	eng := testEngine(t)
	pack, err := eng.Read("checkout")
	if err != nil {
		t.Fatal(err)
	}
	if pack.Kind != "feature" || !strings.Contains(pack.Markdown, "Context pack") || !strings.Contains(pack.Markdown, "order_total") {
		t.Errorf("feature read: kind %q, markdown %q", pack.Kind, pack.Markdown)
	}
	rule, err := eng.Read("checkout.pay_once")
	if err != nil {
		t.Fatal(err)
	}
	if rule.Kind != "rule" || !strings.Contains(rule.Markdown, "charge the order once") {
		t.Errorf("rule read: kind %q, markdown %q", rule.Kind, rule.Markdown)
	}
	want := []string{
		"when: a shopper confirms an order",
		"while: the payment provider answers",
		"must: charge the order once",
		"then: the order is paid",
		"example: a double click charges once",
	}
	for _, w := range want {
		if !contains(rule.Checklist, w) {
			t.Errorf("checklist %v lacks %q", rule.Checklist, w)
		}
	}
	if !hasRef(rule.Refs, "checkout") {
		t.Errorf("refs %v lack the subject checkout", rule.Refs)
	}
	if !hasRef(rule.ReferencedBy, "checkout.double_click") {
		t.Errorf("referenced_by %v lacks the scenario", rule.ReferencedBy)
	}
}

func hasRef(refs []Ref, id string) bool {
	for _, r := range refs {
		if r.ID == id {
			return true
		}
	}
	return false
}

func TestTerm(t *testing.T) {
	eng := testEngine(t)
	tm, err := eng.Term("total")
	if err != nil {
		t.Fatal(err)
	}
	if tm.ID != "checkout.order_total" || tm.Term != "total" {
		t.Errorf("term: %+v", tm)
	}
	if !contains(tm.Aliases, "sum") {
		t.Errorf("aliases %v lack sum", tm.Aliases)
	}
	if !strings.Contains(tm.Definition, "sum of an order's lines") {
		t.Errorf("definition %q", tm.Definition)
	}
	if _, err := eng.Term("order_total"); err != nil {
		t.Errorf("the identifier doesn't find the term: %v", err)
	}
	if _, err := eng.Term("sum"); err != nil {
		t.Errorf("an alias doesn't find the term: %v", err)
	}
}

func TestNotFound(t *testing.T) {
	eng := testEngine(t)
	_, err := eng.Read("checkout.pay_onc")
	nf, ok := err.(*NotFound)
	if !ok {
		t.Fatalf("read of no node: %v", err)
	}
	if !contains(nf.Suggestions, "checkout.pay_once") {
		t.Errorf("suggestions %v lack checkout.pay_once", nf.Suggestions)
	}
	_, err = eng.Term("totl")
	nf, ok = err.(*NotFound)
	if !ok {
		t.Fatalf("term of no name: %v", err)
	}
	if len(nf.Suggestions) == 0 || len(nf.Suggestions) > 5 {
		t.Errorf("term suggestions %v", nf.Suggestions)
	}
}

func TestImpact(t *testing.T) {
	eng := testEngine(t)
	out, err := eng.Impact(ImpactIn{ID: "checkout.pay_once"})
	if err != nil {
		t.Fatal(err)
	}
	if !hasRef(out.ReferencedBy, "checkout.double_click") || !hasRef(out.ReferencedBy, "double_charge") {
		t.Errorf("referenced_by %v", out.ReferencedBy)
	}
	if !hasRef(out.CoveredBy, "checkout.double_click") {
		t.Errorf("covered_by %v", out.CoveredBy)
	}
	if !hasRef(out.ImplementedBy, "svc") {
		t.Errorf("implemented_by %v", out.ImplementedBy)
	}
	if !hasRef(out.Surfaces, "double_charge") {
		t.Errorf("surfaces %v", out.Surfaces)
	}
	term, err := eng.Impact(ImpactIn{ID: "checkout.order_total"})
	if err != nil {
		t.Fatal(err)
	}
	if !hasRef(term.ImplementedBy, "types") || !hasRef(term.ImplementedBy, "svc") {
		t.Errorf("the term's implemented_by: %v", term.ImplementedBy)
	}
	file, err := eng.Impact(ImpactIn{File: "services/shop/src/checkout/cart.go"})
	if err != nil {
		t.Fatal(err)
	}
	if !hasRef(file.ImplementedBy, "svc") {
		t.Errorf("file impact implemented_by %v", file.ImplementedBy)
	}
}

func TestCheckAndRecheck(t *testing.T) {
	dir := copyTree(t, filepath.Join("testdata", "tree"))
	eng, err := New(filepath.Join(dir, "index.heron"), "")
	if err != nil {
		t.Fatal(err)
	}
	before, err := eng.Check(CheckIn{})
	if err != nil {
		t.Fatal(err)
	}
	if len(before.Diagnostics) != 0 || !before.TreeChecks {
		t.Fatalf("fixture diagnostics: %+v", before.Diagnostics)
	}
	shop := filepath.Join(dir, "shop.heron")
	src, err := os.ReadFile(shop)
	if err != nil {
		t.Fatal(err)
	}
	src = append(src, []byte("\nbroken { | See [nowhere](#no.such.node). }\n")...)
	if err := os.WriteFile(shop, src, 0o644); err != nil {
		t.Fatal(err)
	}
	after, err := eng.Check(CheckIn{Paths: []string{"shop.heron"}})
	if err != nil {
		t.Fatal(err)
	}
	if after.TreeChecks || len(after.Diagnostics) == 0 {
		t.Fatalf("after the edit: %+v, tree_checks %v", after.Diagnostics, after.TreeChecks)
	}
	if !strings.HasSuffix(after.Diagnostics[0].File, "shop.heron") {
		t.Errorf("diagnostic file %q", after.Diagnostics[0].File)
	}
	other, err := eng.Check(CheckIn{Paths: []string{"impl.heron"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(other.Diagnostics) != 0 {
		t.Errorf("paths filter returned %+v", other.Diagnostics)
	}
	found, err := eng.Search(SearchIn{Query: "checkout"})
	if err != nil {
		t.Fatal(err)
	}
	if found.TreeChecks {
		t.Error("search after the edit says tree_checks true")
	}
}

func TestCLI(t *testing.T) {
	dir := filepath.Join("testdata", "tree")
	r := registry.New()
	Register(r)
	run := func(args ...string) (string, string, int) {
		var out, errb strings.Builder
		env := &registry.Env{Dir: dir, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb}
		code := r.Command("query").Run(env, args)
		return out.String(), errb.String(), code
	}
	stdout, stderr, code := run("search", "checkout.pay_once", "--json")
	if code != 0 {
		t.Fatalf("search exit %d: %s", code, stderr)
	}
	var search SearchOut
	if err := json.Unmarshal([]byte(stdout), &search); err != nil {
		t.Fatalf("search JSON: %v stdout=%q stderr=%q", err, stdout, stderr)
	}
	if len(search.Hits) == 0 || search.Hits[0].ID != "checkout.pay_once" {
		t.Errorf("search hits %v", ids(search.Hits))
	}
	if _, stderr, code = run("read", "checkout.pay_once", "--json"); code != 0 {
		t.Errorf("read exit %d: %s", code, stderr)
	}
	if stdout, stderr, code = run("read", "checkout.pay_onc"); code != 1 || !strings.HasPrefix(stderr, "heron query: not_found:") {
		t.Errorf("read of no node: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if stdout, stderr, code = run("search", "nothingmatchesthis"); code != 1 {
		t.Errorf("empty search: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if _, _, code = run("read"); code != 2 {
		t.Errorf("read without an id: exit %d", code)
	}
	if _, _, code = run("nope", "x"); code != 2 {
		t.Errorf("unknown op: exit %d", code)
	}
	if _, stderr, code = run("--entry", filepath.Join(dir, "nope.heron"), "term", "x"); code != 3 {
		t.Errorf("missing entry: exit %d, stderr %q", code, stderr)
	}
	stdout, stderr, code = run("impact", "checkout.pay_once", "--json")
	if code != 0 {
		t.Fatalf("impact exit %d: %s", code, stderr)
	}
	var impact ImpactOut
	if err := json.Unmarshal([]byte(stdout), &impact); err != nil {
		t.Fatalf("impact JSON: %v\n%s", err, stdout)
	}
	if len(impact.Surfaces) == 0 {
		t.Error("impact has no surfaces")
	}
}
