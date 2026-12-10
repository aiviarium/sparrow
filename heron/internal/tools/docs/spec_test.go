package docs

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// specSrc holds one of each kind std/spec gives a specification.
const specSrc = `import("std/doc@2", "std/spec@3", "std/types@3", "std/http@3", "std/site@2")

Status: enum {
  OPEN: Self
  SHUT: Self
}

@touch(refunds.never_twice, refunds.held)
Ticket: type {
  status: Status
}

desk: part {{ The support desk. }}

refunds: section {
  | Refunds of captured payments.

  capture_date: term {{ The day a payment was captured. }}

  window: rule(desk) {
    if {{ the capture date is past }}
    must {{ reject the request }}
    while {{ the payment is under no review }}
    then {{ the ticket stays open }}
    example {{ day 31 is rejected }}
  }

  never_twice: rule {
    must_not {{ refund a ticket twice }}
    instead {{ answer with the first refund }}
  }

  held: rule {
    must {{ hold }}
  }

  @see(refunds.quick)
  later: nongoal {{ Partial refunds. }}

  hints: guidance {{ Use the ledger client. }}

  quick: quality(measure = "Answers within two seconds.") {{ Refunds feel quick. }}

  fast_answers: scenario(refunds.quick) {
    stimulus =| a refund is requested
    environment =| production
    response =| the request is answered
    measure =| within two seconds at the 99th percentile
  }

  ticket_life: states(Ticket.status) {
    initial = Status.OPEN
    terminal = [Status.SHUT]

    shut: transition(Status.OPEN, Status.SHUT) {
      when {{ the refund is paid }}
    }
  }
}

desk_api: service {
  close(id: String): call(Ticket, refunds.ticket_life.shut)
}

which_days: spec.question(owner = "finance") {{ Business days or calendar days? }}
`

func TestSpecKindsRender(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(specSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	s := site(t, filepath.Join(dir, "index.heron"))
	render := func(path string) string {
		t.Helper()
		n := s.Tree.Find(path)
		if n == nil {
			t.Fatalf("no node %s", path)
		}
		f, err := s.RenderNode(n)
		if err != nil {
			t.Fatal(err)
		}
		return f.HTML
	}
	for path, wants := range map[string][]string{
		// Each condition is a line above the text, each consequence below.
		"refunds.window":       {"<span class=\"clause-label\">If</span> the capture date is past", "<span class=\"clause-label\">While</span> the payment is under no review", "<span class=\"badge strength\">MUST</span> reject the request", "<span class=\"clause-label\">Then</span> the ticket stays open", "<span class=\"clause-label\">Example</span> day 31 is rejected"},
		"refunds.never_twice":  {"<span class=\"badge strength\">MUST NOT</span> refund a ticket twice", "<span class=\"clause-label\">Instead</span> answer with the first refund"},
		"refunds.held":         {"<span class=\"badge strength\">MUST</span> hold", `Types <span class="derived-mark">derived</span></span> <a class="ref ref-type" href="Ticket.html" data-card="Ticket">Ticket</a>`},
		"refunds.capture_date": {`<dfn class="term-name">Capture date</dfn> — The day a payment was captured.`},
		"refunds.later":        {`<div class="goal-block nongoal-block" id="refunds.later"><div class="goal-head"><svg class="icon kind-mark nongoal-mark"`, `<path d="M2 2L22 22"/></svg><a class="anchor goal-name" href="#refunds.later">Non-goal</a></div>`, "Partial refunds."},
		"refunds.hints":        {"Guidance", "Use the ledger client."},
		"refunds.fast_answers": {`<dt>Measure</dt><dd>within two seconds at the 99th percentile</dd>`, `<dt>Measures</dt><dd><a class="ref" href="refunds.html#refunds.quick">Quick</a></dd>`},
		"refunds.quick":        {`<code class="chip chip-fact">Answers within two seconds.</code>`, `Scenarios <span class="derived-mark">derived</span></span> <a class="ref" href="refunds.html#refunds.fast_answers">Fast answers</a>`, `See also <span class="derived-mark">derived</span></span> <a class="ref" href="refunds.html#refunds.later">Later</a>`},
		// A lifecycle's transition is a defined node: its mark in the gutter.
		"refunds.ticket_life": {`<h2 class="h"><svg class="icon kind-mark"`, `<div class="rule transition" id="refunds.ticket_life.shut-detail"><p class="sentence"><a class="rule-link gutter-mark" href="#refunds.ticket_life.shut-detail" title="transition · Shut"`, "<code>shut</code>", "<code>OPEN</code>", "<code>SHUT</code>", ">close</code>"},
		"which_days":          {"Open question", `<span class="owner">finance</span>`, "Business days"},
	} {
		h := render(path)
		for _, want := range wants {
			if !strings.Contains(h, want) {
				t.Errorf("%s lacks %q in\n%s", path, want, h)
			}
		}
	}
}

// groupSrc has three rules of one part in a row, then a term and an example,
// then a fourth rule: what a subject group gathers and what ends it.
const groupSrc = `import("std/doc@2", "std/site@2", "std/spec@3")

desk: part {{ The support desk. }}

refunds: section {
  | Refunds of captured payments.

  first: rule(desk) {
    must {{ answer the customer }}
  }

  second: rule(desk) {
    must {{ keep the receipt }}
  }

  third: rule(desk) {
    must {{ close the ticket }}
  }

  late: term {{ A word written after the rules. }}

  mid: example {{ a refund of one order }}

  fourth: rule(desk) {
    must {{ write the ledger }}
  }
}
`

// groupLenses declares a lens that shows everything and one that hides the
// part the rules bind.
const groupLenses = `
user: lens {
  title = "User"
  default = true
  prefix = ""
}

hidden: lens {
  title = "Hidden"
  hide = [spec.part]
  prefix = "hidden"
}

site {
  lenses = [user, hidden]
}
`

// treeFiles renders every file of a tree written as one source.
func treeFiles(t *testing.T, src string) map[string]string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	s := site(t, filepath.Join(dir, "index.heron"))
	files, err := s.Files()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range files {
		out[f.Path] = string(f.Content)
	}
	return out
}

// Consecutive rules of one subject are one group with one header, and no
// rule repeats the subject's name or the strength's words.
func TestSubjectGroupsRender(t *testing.T) {
	h := treeFiles(t, groupSrc)["refunds.html"]
	start := strings.Index(h, `id="refunds.first.group"`)
	end := strings.Index(h, `id="refunds.fourth.group"`)
	if start < 0 || end < start {
		t.Fatalf("no group of the first three rules:\n%s", h)
	}
	g := h[start:end]
	if n := strings.Count(g, `class="rule"`); n != 3 {
		t.Errorf("the first group holds %d rules, want 3", n)
	}
	if n := strings.Count(g, `class="rule-group-head"`); n != 1 {
		t.Errorf("the first group has %d headers, want 1", n)
	}
	mustHave(t, "group header", g, `href="index.html#desk"`, ">Desk</a>")
	mustNotHave(t, "group rules", g, `class="ref subject"`, `<strong class="strength">`, "The desk")
}

// A node that isn't a rule ends the run: the rules after a term and an
// example are a group of their own.
func TestGroupRunEndsAtOtherNodes(t *testing.T) {
	h := treeFiles(t, groupSrc)["refunds.html"]
	order := []string{`id="refunds.third"`, `id="refunds.late"`, `id="refunds.mid"`, `id="refunds.fourth.group"`}
	for i := 1; i < len(order); i++ {
		a, b := strings.Index(h, order[i-1]), strings.Index(h, order[i])
		if a < 0 || b < 0 || a > b {
			t.Errorf("%s before %s, want the tree's order", order[i], order[i-1])
		}
	}
	if g := h[strings.Index(h, `id="refunds.fourth.group"`):]; strings.Count(g, `class="rule"`) != 1 {
		t.Errorf("the rule after the term and the example joins the run before them:\n%s", g)
	}
}

// The outline lists a headed subject group and an example under their
// section, at the anchors the page gives them.
func TestOutlineListsGroupsAndExamples(t *testing.T) {
	h := treeFiles(t, groupSrc)["refunds.html"]
	ol := regexp.MustCompile(`(?s)<nav class="outline".*?</nav>`).FindString(h)
	mustHave(t, "outline", ol, `href="#refunds.first.group"`, `>Desk</a>`, `href="#refunds.mid"`, `>Mid</a>`)
}

// A lens that hides a group's subject renders the group without a header,
// as a group without a subject.
func TestHiddenSubjectGroupIsHeadless(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(groupSrc+groupLenses), 0o644); err != nil {
		t.Fatal(err)
	}
	_, f := lensFiles(t, filepath.Join(dir, "index.heron"))
	mustHave(t, "user group", f["refunds.html"], `class="rule-group-head"`, ">Desk</a>")
	h, ok := f["hidden/refunds.html"]
	if !ok {
		t.Fatal("the hidden lens has no refunds page")
	}
	mustHave(t, "hidden group", h, `class="rule-group"`, `class="rule"`)
	mustNotHave(t, "hidden group", h, `class="rule-group-head"`, ">Desk</a>")
}

// A kind declared with `references` lists them by name: a category stays
// one name, linked where the site documents it and marked as a category,
// never expanded into its kinds; a Ref type names the category as written.
func TestReferenceCategoriesRender(t *testing.T) {
	dir := t.TempDir()
	src := `import("std/doc@2", "std/spec@3", "std/types@3", "std/schema@1", "std/site@2")

site {
  schema = ["std/spec"]
}

/// Who a team rule is for.
audience: category

/// A rule a team owns.
team_rule(refs<variadic>?: Ref(Any)): kind(in = [block], references = [spec.motivation, audience]) {
  accept(prose)
}

/// A crew.
crew: kind(in = [block, audience]) {
  accept(prose)
}

Note: type {
  about: Ref(audience)
}
`
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	s := site(t, filepath.Join(dir, "index.heron"))
	for path, want := range map[string]string{
		"team_rule": `<dt>References</dt><dd><a class="ref" href="_schema.html#spec.motivation"><code>motivation</code></a> <span class="kind">category</span><span class="sep">, </span><a class="ref" href="_schema.html#audience"><code>audience</code></a> <span class="kind">category</span></dd>`,
		"Note":      `<span class="tk-type">Ref</span><span class="tk-punct">(</span><a class="ref code-ref" href="_schema.html#audience"><span class="tk-name">audience</span></a><span class="tk-punct">)</span>`,
	} {
		f, err := s.RenderNode(s.Tree.Find(path))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(f.HTML, want) {
			t.Errorf("%s lacks %q in\n%s", path, want, f.HTML)
		}
		if strings.Contains(f.HTML, "crew") || strings.Contains(f.HTML, ">goal<") {
			t.Errorf("%s expands a category:\n%s", path, f.HTML)
		}
	}
}
