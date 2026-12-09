package docs

import (
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/ast"
	"github.com/aiviarium/sparrow/heron/internal/core/lens"
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
)

var (
	strengthKinds = map[string]bool{"spec.must": true, "spec.should": true, "spec.may": true, "spec.must_not": true, "spec.should_not": true}
	// Conditions that open the sentence, in the order std/spec declares
	// them; unless closes it.
	leadConditions = []string{"spec.while", "spec.when", "spec.if"}
)

// ruleStrength returns the kind name of a rule's or quality's strength
// node, such as "must_not", or "".
func (s *Site) ruleStrength(n *resolve.Node) string {
	switch s.kindPath(n) {
	case "spec.rule", "spec.quality":
	default:
		return ""
	}
	for _, ch := range n.Children {
		if k := s.kindPath(ch); strengthKinds[k] {
			return strings.TrimPrefix(k, "spec.")
		}
	}
	return ""
}

func (s *Site) childOfKind(n *resolve.Node, kind string) *resolve.Node {
	for _, ch := range n.Children {
		if s.kindPath(ch) == kind {
			return ch
		}
	}
	return nil
}

func (s *Site) childrenOfKind(n *resolve.Node, kind string) []*resolve.Node {
	var out []*resolve.Node
	for _, ch := range n.Children {
		if s.kindPath(ch) == kind {
			out = append(out, ch)
		}
	}
	return out
}

// subjectOf is the node whose behaviour a requirement states: the part or
// actor its references name first, else the one type or interface whose
// `@touch` names it, else nil for a requirement that binds the system.
func (s *Site) subjectOf(n *resolve.Node) *resolve.Node {
	if by := s.ruleBy(n); by != nil {
		return by
	}
	var match *resolve.Node
	count := 0
	for _, x := range s.specLinks()[n]["hard"] {
		if !s.isTypeDecl(x) || !s.touchNames(x, n) {
			continue
		}
		match, count = x, count+1
	}
	if count == 1 {
		return match
	}
	return nil
}

// touchNames reports whether a node's `@touch` names the node.
func (s *Site) touchNames(x, n *resolve.Node) bool {
	for _, a := range project.Touches(x) {
		if project.RefTarget(s.Checker, a.Expr.Syntax(), a.Site) == n {
			return true
		}
	}
	return false
}

// subject is who a requirement binds, in words: the actor or part it
// references, as "the parser", the one type or interface that realizes it,
// as "a parser", or the system.
func (s *Site) subject(n *resolve.Node) string {
	if by := s.ruleBy(n); by != nil {
		return strings.Replace(esc(label("docs.rule.subject_named", "name", "\x00")), "\x00", s.linkHTML(by, esc(subjectWords(s, by)), "subject"), 1)
	}
	if t := s.subjectOf(n); t != nil {
		w := kindWords(t.Name)
		key := "docs.rule.subject_type_a"
		if strings.ContainsRune("aeiou", rune(w[0])) {
			key = "docs.rule.subject_type_an"
		}
		return esc(label(key, "type", w))
	}
	return esc(label("docs.rule.subject"))
}

// ruleBy is a rule's subject: the actor or part it references, or nil.
func (s *Site) ruleBy(n *resolve.Node) *resolve.Node { return project.Subject(s.Checker, n) }

// groupSubject is the subject a run of rules groups under, nil where the
// lens leaves it out or no rule of the run has one.
func (s *Site) groupSubject(rules []*resolve.Node) *resolve.Node {
	subject := s.subjectOf(rules[0])
	if subject == nil || !s.shown(subject) {
		return nil
	}
	return subject
}

// sameSubject reports whether two requirements of one section group
// together: the same subject, or none for both.
func (s *Site) sameSubject(a, b *resolve.Node) bool {
	return s.subjectOf(a) == s.subjectOf(b)
}

// reportedBy is who reports an error, where it's worth saying: derived
// from the subject of a rule its prose links, or else an op or api whose
// `@throws` names it. An error inside a command needs no such line, and
// an error never names its raiser itself.
func (s *Site) reportedBy(n *resolve.Node) *resolve.Node {
	for a := n.Parent; a != nil; a = a.Parent {
		if s.kindPath(a) == "spec.command" {
			return nil
		}
	}
	if by := project.ErrorRaiser(s.Checker, n); by != nil {
		return by
	}
	if s.throwers == nil {
		s.throwers = map[*resolve.Node]*resolve.Node{}
		s.walk(func(x *resolve.Node) {
			for _, t := range s.annRefs(x, "throws") {
				if s.throwers[t] == nil {
					s.throwers[t] = x
				}
			}
		})
	}
	return s.throwers[n]
}

// personSubject reports whether a requirement's subject is an actor or a
// persona: a person, whose behaviour no test proves.
func (s *Site) personSubject(n *resolve.Node) bool {
	by := s.ruleBy(n)
	if by == nil {
		return false
	}
	k := s.kindPath(by)
	return k == "spec.actor" || k == "spec.persona"
}

// subjectWords is how a subject reads inside a sentence: an actor or a
// component by its display name in lower case, as "language server".
func subjectWords(s *Site, n *resolve.Node) string {
	if a := annotation(s, n, "display"); a != nil {
		return displayName(s, n)
	}
	if s.kindPath(n) == "spec.term" {
		return termName(s, n)
	}
	return kindWords(n.Name)
}

// sentence joins a requirement's strength and conditions into one EARS
// sentence, as the agent export and the lists away from a rule's place
// write it: each `while` joined with "and", then `when` or `if`, in that
// order, then the subject and the strength's words with the behaviour, and
// unless closes it.
func (s *Site) sentence(n *resolve.Node) string {
	strength := ""
	var behaviour string
	for _, ch := range n.Children {
		if k := s.kindPath(ch); strengthKinds[k] {
			strength = strings.TrimPrefix(k, "spec.")
			behaviour = s.inlineHTML(ch)
		}
	}
	if strength == "" {
		return ""
	}
	var whiles, lead []string
	for _, ch := range s.childrenOfKind(n, "spec.while") {
		whiles = append(whiles, esc(kindWords("while"))+" "+s.inlineHTML(ch))
	}
	if len(whiles) > 0 {
		lead = append(lead, strings.Join(whiles, " and "))
	}
	for _, k := range []string{"spec.when", "spec.if"} {
		if ch := s.childOfKind(n, k); ch != nil {
			lead = append(lead, esc(kindWords(strings.TrimPrefix(k, "spec.")))+" "+s.inlineHTML(ch))
		}
	}
	var b strings.Builder
	subj := s.subject(n)
	if len(lead) > 0 {
		b.WriteString(capitalise(strings.Join(lead, ", ")))
		b.WriteString(", ")
		b.WriteString(subj)
	} else {
		b.WriteString(capitalise(subj))
	}
	b.WriteString(` <strong class="strength">` + esc(kindWords(strength)) + `</strong> `)
	b.WriteString(behaviour)
	out := strings.TrimRight(b.String(), " ")
	if !strings.HasSuffix(stripTags(out), ".") {
		out += "."
	}
	return out
}

func capitalise(h string) string {
	// Capitalise the first letter outside a tag, unless it's code, which
	// keeps its case.
	in := false
	for i, r := range h {
		switch {
		case r == '<':
			if strings.HasPrefix(h[i:], "<code") {
				return h
			}
			in = true
		case r == '>':
			in = false
		case !in && r != ' ':
			if r >= 'a' && r <= 'z' {
				return h[:i] + string(r-32) + h[i+1:]
			}
			return h
		}
	}
	return h
}

// fullSentence is a requirement's sentence with its consequence woven
// in: ", so <then>" or " and instead <instead>".
func (s *Site) fullSentence(n *resolve.Node) string {
	sent := s.sentence(n)
	if sent == "" {
		return ""
	}
	// A clause that already holds the connective it would be joined with
	// becomes the next sentence, so no sentence repeats it.
	tail, next := "", ""
	for _, c := range []struct{ kind, key string }{{"spec.then", "docs.rule.so"}, {"spec.instead", "docs.rule.instead"}} {
		t := s.childOfKind(n, c.kind)
		if t == nil {
			continue
		}
		join := label(c.key)
		h := s.inlineHTML(t)
		if holdsWords(stripTags(h), join) {
			next += " " + capitalise(strings.TrimSpace(h))
			if !strings.HasSuffix(stripTags(next), ".") {
				next += "."
			}
			continue
		}
		tail += ", " + esc(join) + " " + h
	}
	out := sent
	if tail != "" {
		out = strings.TrimRight(strings.TrimSuffix(sent, ".")+tail, " ")
		if !strings.HasSuffix(stripTags(out), ".") {
			out += "."
		}
	}
	return out + next
}

// holdsWords reports whether text holds a phrase's last word as a word of
// its own, as "and must instead" is held by a clause with "instead".
func holdsWords(text, phrase string) bool {
	f := strings.Fields(phrase)
	if len(f) == 0 {
		return false
	}
	w := strings.ToLower(f[len(f)-1])
	for _, x := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r == '\'')
	}) {
		if x == w {
			return true
		}
	}
	return false
}

// clause is one labelled line of a requirement: a condition above its
// text or a consequence below it, carrying its anchor where it has one of
// its own, as a rule's example does.
type clause struct {
	id    string
	label string
	html  string
	cons  bool
}

// ruleClauses are a requirement's conditions and consequences, each a
// labelled line in the order the tree writes them: its conditions above
// its text, its `then`, `instead` and examples below it.
func (s *Site) ruleClauses(n *resolve.Node) (conds, cons []clause) {
	for _, ch := range n.Children {
		k := s.kindPath(ch)
		switch {
		case strengthKinds[k], k == "spec.rationale":
			continue
		case k == "spec.while", k == "spec.when", k == "spec.if":
			conds = append(conds, clause{label: sentenceCase(strings.TrimPrefix(k, "spec.")), html: s.inlineHTML(ch)})
		case k == "spec.then", k == "spec.instead":
			cons = append(cons, clause{label: sentenceCase(strings.TrimPrefix(k, "spec.")), html: s.inlineHTML(ch), cons: true})
		case k == "spec.example":
			cons = append(cons, clause{id: Anchor(ch), label: label("docs.label.example"), html: s.inlineHTML(ch), cons: true})
		case s.isConditionKind(ch):
			// A condition another package adds, by its kind's display name.
			conds = append(conds, clause{label: displayName(s, ch), html: s.inlineHTML(ch)})
		}
	}
	return conds, cons
}

// isConditionKind reports whether a node's kind is in the condition
// category, as std's `while` and `when` are.
func (s *Site) isConditionKind(n *resolve.Node) bool {
	k := s.Checker.KindOf(n)
	if k == nil {
		return false
	}
	for _, cat := range s.Checker.Categories(k) {
		if cat.Path() == "spec.condition" {
			return true
		}
	}
	return false
}

// clauseLine writes one labelled line of a requirement, the lead, a rule's
// gutter mark, at its first line.
func (c *Ctx) clauseLine(cl clause, lead string) {
	id := ""
	if cl.id != "" {
		id = ` id="` + attr(cl.id) + `"`
	}
	kind := "cond"
	if cl.cons {
		kind = "cons"
	}
	c.W(`<div class="rule-clause `, kind, `"`, id, `>`, lead, `<span class="clause-label">`, esc(cl.label), `</span> `, cl.html, `</div>`)
}

// ruleBadges are a requirement's strength and priority as badges before
// its text: MUST, then CRITICAL or HIGH where a priority flag says so, LOW
// muted.
func (s *Site) ruleBadges(n *resolve.Node) string {
	st := s.ruleStrength(n)
	if st == "" {
		return ""
	}
	out := `<span class="badge strength">` + esc(label("docs.badge."+st)) + `</span>`
	switch f := s.Checker.GroupFlag(n, "priority"); f {
	case "critical", "high", "low":
		out += `<span class="badge priority ` + f + `">` + esc(label("docs.badge."+f)) + `</span>`
	}
	return out
}

// requirementText is a requirement's text: the text of its strength node
// as written, or its prose when it has none, and whether it was the prose.
func (s *Site) requirementText(n *resolve.Node) (string, bool) {
	for _, ch := range n.Children {
		if k := s.kindPath(ch); strengthKinds[k] {
			return s.inlineHTML(ch), false
		}
	}
	h := s.inlineHTML(n)
	return h, h != ""
}

// ruleMeta is a requirement's formal parts: its name, who it binds, its
// strength and what it references. Explore shows them under the
// sentence; the other lenses on hover.
func (c *Ctx) ruleMeta(n *resolve.Node) string {
	s := c.Site
	var parts []string
	if n.Name != "" {
		parts = append(parts, `<code class="meta-name">`+esc(relPathOf(n))+`</code>`)
	}
	if k := s.Checker.KindOf(n); k != nil {
		parts = append(parts, `<code class="meta-kind">`+esc(k.Name)+`</code>`)
	}
	short := func(t *resolve.Node) string {
		// A target or subject on this page reads by its path below it.
		if r := c.refText(t); r != t.Path() {
			return r
		}
		return relPathOf(t)
	}
	if by := s.subjectOf(n); by != nil {
		parts = append(parts, s.linkHTML(by, `<code>`+esc(short(by))+`</code>`, ""))
	}
	if st := s.ruleStrength(n); st != "" {
		parts = append(parts, `<code class="meta-strength">`+esc(st)+`</code>`)
	}
	if f := s.fromFragment(n); f != "" {
		parts = append(parts, f)
	}
	for _, l := range []struct {
		ts  []*resolve.Node
		key string
	}{{project.Served(s.Checker, n), "docs.label.serves"}, {project.ReliedOn(s.Checker, n), "docs.label.relies"}} {
		if len(l.ts) > 0 {
			parts = append(parts, esc(label(l.key))+` `+c.refLinks(l.ts))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return `<span class="rule-meta">` + strings.Join(parts, `<span class="dot"> · </span>`) + s.markTags(lens.Restriction(s.Checker, n)) + `</span>`
}

// ruleRest writes what follows a requirement's paragraph: its rationale,
// its prose and its derived lists.
func (c *Ctx) ruleRest(n *resolve.Node) { c.ruleRestAfter(n, true) }

// ruleRestAfter is ruleRest with the prose optional: a requirement whose text
// already is its prose doesn't write it twice.
func (c *Ctx) ruleRestAfter(n *resolve.Node, prose bool) {
	if r := project.Rationale(c.Site.Checker, n); r != nil {
		if h := c.Site.inlineHTML(r); h != "" {
			c.W(`<p class="rationale"><span class="field-label">`, esc(label("docs.label.rationale")), `</span> `, h, `</p>`)
		}
	}
	if v, ok := argString(kindArgs(n), -1, "reason"); ok && v != "" {
		c.W(`<p class="rationale"><span class="field-label">`, esc(label("docs.label.reason")), `</span> `, esc(v), `</p>`)
	}
	if prose {
		c.Prose(n)
	}
	c.W(c.derivedLists(n))
}

// renderRule writes a requirement as its badges followed by the text of
// its strength node, its conditions as labelled lines above and its
// consequences below, with its formal parts under them in explore and on
// hover elsewhere; a lens that sums requirements up shows the badges and
// the text alone, the rest behind them.
func renderRule(c *Ctx) error {
	n := c.Node
	s := c.Site
	cls := "rule"
	if s.kindPath(n) == "spec.quality" {
		cls += " quality"
	}
	conds, cons := s.ruleClauses(n)
	text, prose := s.requirementText(n)
	head := s.ruleBadges(n)
	if head != "" {
		head += " "
	}
	head += text + c.qualityFacts(n) + s.exampleLinksHTML(n)
	if strings.TrimSpace(head) == "" {
		head = `<strong>` + esc(displayName(s, n)) + `</strong>`
	}
	// The gutter mark leads the requirement's first line, a condition's
	// where there is one.
	lead := c.leadHTML(n)
	if s.summarized(n) {
		rest := c.at(n, c.Level)
		rest.out = &strings.Builder{}
		rest.clauseLines(n)
		rest.ruleRestAfter(n, !prose)
		if rest.out.Len() == 0 {
			c.W(`<div class="`, cls, ` rule-summary" id="`, attr(Anchor(n)), `"><p class="sentence">`, lead, head, `</p></div>`)
			return nil
		}
		c.W(`<details class="`, cls, ` rule-summary" id="`, attr(Anchor(n)), `"><summary class="sentence">`, lead, head, `</summary>`, rest.out.String(), `</details>`)
		return nil
	}
	c.W(`<div class="`, cls, `" id="`, attr(Anchor(n)), `">`)
	for _, cl := range conds {
		c.clauseLine(cl, lead)
		lead = ""
	}
	c.W(`<p class="sentence">`, lead, head, `</p>`)
	for _, cl := range cons {
		c.clauseLine(cl, "")
	}
	c.W(c.ruleMeta(n))
	c.ruleRestAfter(n, !prose)
	c.W(`</div>`)
	return nil
}

// clauseLines writes a requirement's conditions, each a labelled line,
// and its consequences below.
func (c *Ctx) clauseLines(n *resolve.Node) {
	conds, cons := c.Site.ruleClauses(n)
	for _, cl := range conds {
		c.clauseLine(cl, "")
	}
	for _, cl := range cons {
		c.clauseLine(cl, "")
	}
}

// leadHTML is the mark that leads a requirement's first line: the link to
// its anchor in the gutter.
func (c *Ctx) leadHTML(n *resolve.Node) string {
	if n.Name == "" {
		return ""
	}
	return c.Site.gutterLink(n, "#"+Anchor(n)+c.anchorSuffix)
}

// qualityFacts is a quality's metric and bound, as one chip.
func (c *Ctx) qualityFacts(n *resolve.Node) string {
	s := c.Site
	if s.kindPath(n) != "spec.quality" {
		return ""
	}
	var parts []string
	if m, ok := argString(kindArgs(n), -1, "measure"); ok && m != "" {
		parts = append(parts, esc(m))
	}
	if m := n.Child("metric"); m != nil && m.Value != nil {
		parts = append(parts, s.exprHTML(m.Value, m.ValueSite))
	}
	for _, f := range []struct{ name, op string }{{"at_least", "≥"}, {"at_most", "≤"}} {
		if ch := n.Child(f.name); ch != nil && ch.Value != nil {
			parts = append(parts, f.op+" "+s.factHTML(ch.Value, ch.ValueSite))
		}
	}
	if p := n.Child("percentile"); p != nil && p.Value != nil {
		parts = append(parts, "p"+s.exprHTML(p.Value, p.ValueSite))
	}
	if len(parts) == 0 {
		return ""
	}
	return ` <code class="chip chip-fact">` + strings.Join(parts, " ") + `</code>`
}

// consequences writes a transition's consequences, each a labelled line,
// and what follows it.
func (c *Ctx) consequences(n *resolve.Node) {
	_, cons := c.Site.ruleClauses(n)
	for _, cl := range cons {
		c.clauseLine(cl, "")
	}
	c.ruleRest(n)
}

func renderMetric(c *Ctx) error {
	n := c.Node
	extra := ""
	if es := argExprs(kindArgs(n)); len(es) > 0 {
		extra = ` <code class="type">` + c.Site.exprHTML(es[0], n.Decl) + `</code>`
	}
	c.W(`<section class="node metric" id="`, attr(Anchor(n)), `">`)
	c.title(extra)
	c.Prose(n)
	c.W(`</section>`)
	return nil
}

// --- lifecycles ---

// lifecycle is a states node read for drawing: its states, the initial
// and terminal ones, and its transitions with the ops that perform them.
type lifecycle struct {
	node        *resolve.Node
	field       *resolve.Node
	states      []string
	initial     string
	terminal    map[string]bool
	transitions []transition
}

type transition struct {
	node     *resolve.Node
	name     string
	from, to string
	ops      []*resolve.Node
}

func variantName(e ast.Expr) string {
	if e == nil {
		return ""
	}
	t := strings.TrimSpace(e.Syntax().Text())
	if i := strings.LastIndex(t, "."); i >= 0 {
		return t[i+1:]
	}
	return t
}

func (s *Site) readLifecycle(n *resolve.Node) *lifecycle {
	l := &lifecycle{node: n, terminal: map[string]bool{}}
	seen := map[string]bool{}
	addState := func(v string) {
		if v != "" && !seen[v] {
			seen[v] = true
			l.states = append(l.states, v)
		}
	}
	if es := argExprs(kindArgs(n)); len(es) > 0 {
		l.field = s.refTarget(es[0].Syntax(), n.Decl)
	}
	if in := n.Child("initial"); in != nil {
		l.initial = variantName(in.Value)
	}
	if l.field != nil {
		if et := s.Checker.TypeOf(l.field); et != nil && s.Checker.IsEnum(et) {
			if l.initial != "" {
				addState(l.initial)
			}
			for _, v := range et.Children {
				addState(v.Name)
			}
		}
	}
	addState(l.initial)
	if te := n.Child("terminal"); te != nil && te.Value != nil {
		if arr, ok := te.Value.(ast.ArrayExpr); ok {
			for _, e := range arr.Exprs() {
				l.terminal[variantName(e)] = true
			}
		}
	}
	performed := s.performers()
	for _, ch := range n.Children {
		if s.kindPath(ch) != "spec.transition" {
			continue
		}
		es := argExprs(kindArgs(ch))
		t := transition{node: ch, name: ch.Name, ops: performed[ch]}
		if len(es) > 0 {
			t.from = variantName(es[0])
		}
		if len(es) > 1 {
			t.to = variantName(es[1])
		}
		addState(t.from)
		addState(t.to)
		l.transitions = append(l.transitions, t)
	}
	return l
}

// performers maps each transition to the ops whose hard references name
// it: the ops that perform it.
func (s *Site) performers() map[*resolve.Node][]*resolve.Node {
	out := map[*resolve.Node][]*resolve.Node{}
	s.walk(func(n *resolve.Node) {
		if !s.own(n) || s.kindPath(n) != "types.op" {
			return
		}
		for _, t := range project.HardTargets(s.Checker, n) {
			if s.kindPath(t) == "spec.transition" {
				out[t] = append(out[t], n)
			}
		}
	})
	return out
}

func renderStates(c *Ctx) error {
	n := c.Node
	s := c.Site
	l := s.readLifecycle(n)
	extra := ""
	if es := argExprs(kindArgs(n)); len(es) > 0 {
		extra = ` <code class="field">` + s.exprHTML(es[0], n.Decl) + `</code>`
	}
	c.W(`<section class="node lifecycle" id="`, attr(Anchor(n)), `">`)
	// A lifecycle is a block the page defines: its kind's icon before its name.
	pre, post := s.kindMark(n)
	c.titlePre(pre, extra+post)
	c.Prose(n)
	c.lifecycleView(l)
	for _, t := range l.transitions {
		if len(t.node.Children) > 0 || len(t.node.Prose) > 0 {
			if err := c.Render(t.node); err != nil {
				return err
			}
		}
	}
	c.W(`</section>`)
	return nil
}

// lifecycleView writes a lifecycle's diagram with its table, and the
// switch between them.
func (c *Ctx) lifecycleView(l *lifecycle) {
	s := c.Site
	c.Island("diagram")
	id := Anchor(l.node)
	c.W(`<div class="diagram-view" data-island="diagram-view">`)
	c.W(`<div class="seg" role="tablist" aria-label="`, attr(label("docs.label.view")), `">`)
	c.W(`<button type="button" role="tab" aria-selected="true" data-view="diagram">`, esc(label("docs.action.diagram")), `</button>`)
	c.W(`<button type="button" role="tab" aria-selected="false" data-view="table">`, esc(label("docs.action.table")), `</button></div>`)
	c.W(`<div class="diagram" data-pane="diagram" data-island="diagram">`, s.lifecycleSVG(l, id), `</div>`)
	c.W(`<div class="table-wrap" data-pane="table" hidden><table><thead><tr><th>`, esc(label("docs.col.transition")), `</th><th>`, esc(label("docs.col.from")), `</th><th>`, esc(label("docs.col.to")), `</th><th>`, esc(label("docs.col.performed_by")), `</th></tr></thead><tbody>`)
	for _, t := range l.transitions {
		c.W(`<tr id="`, attr(Anchor(t.node)), `"><td><code>`, esc(t.name), `</code></td><td><code>`, esc(t.from), `</code></td><td><code>`, esc(t.to), `</code></td><td>`)
		if len(t.ops) == 0 {
			c.W(`<span class="warn">`, esc(label("docs.label.no_op")), `</span>`)
		}
		for i, op := range t.ops {
			if i > 0 {
				c.W(", ")
			}
			c.W(s.linkHTML(op, `<code>`+esc(op.Name)+`</code>`, ""))
		}
		c.W(`</td></tr>`)
	}
	c.W(`</tbody></table></div></div>`)
}

func renderTransition(c *Ctx) error {
	n := c.Node
	s := c.Site
	c.W(`<div class="rule transition" id="`, attr(Anchor(n)), `-detail">`)
	var lead []string
	for _, k := range leadConditions {
		if ch := s.childOfKind(n, k); ch != nil {
			lead = append(lead, esc(kindWords(strings.TrimPrefix(k, "spec.")))+" "+s.inlineHTML(ch))
		}
	}
	name := s.linkHTML(n, `<code>`+esc(n.Name)+`</code>`, "")
	// A transition is a node the page defines: its mark in the gutter,
	// linking to this detail.
	mark := s.gutterLink(n, "#"+Anchor(n)+"-detail")
	if len(lead) > 0 {
		sent := capitalise(strings.Join(lead, ", ")) + ": " + name
		c.W(`<p class="sentence">`, mark, sent, `</p>`)
	} else {
		c.W(`<p class="sentence">`, mark, name, `</p>`)
	}
	c.Prose(n)
	c.consequences(n)
	c.W(`</div>`)
	return nil
}

// relPathOf is a node's path inside its package, as a spec's readers name
// it, such as `tools.docs.site.page_files`.
func relPathOf(n *resolve.Node) string {
	if pkg := project.PackageOf(n); pkg != nil {
		return project.RelPath(pkg, n)
	}
	top := n
	for top.Parent != nil && top.Parent.Parent != nil {
		top = top.Parent
	}
	if top != n && resolve.IsPackageNode(top) {
		return strings.TrimPrefix(n.Path(), top.Path()+".")
	}
	return n.Path()
}
