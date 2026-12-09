package specmodel

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/aiviarium/sparrow/heron/internal/core/ast"
	"github.com/aiviarium/sparrow/heron/internal/core/diag"
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
)

// argSite is the syntax of an argument of a node's kind slot.
func argSite(c *types.Checker, n *resolve.Node, name string) (ast.Expr, resolve.Site) {
	e := project.KindArg(c, n, name)
	if e == nil {
		return nil, n.Decl
	}
	return e, resolve.Site{File: n.Decl.File, N: e.Syntax(), Scope: n.Decl.Scope}
}

// refsOf resolves an argument's references, one or a list.
func refsOf(c *types.Checker, n *resolve.Node, name string) []Ref {
	e, _ := argSite(c, n, name)
	if e == nil {
		return nil
	}
	var exprs []ast.Expr
	if arr, ok := e.(ast.ArrayExpr); ok {
		exprs = arr.Exprs()
	} else {
		exprs = []ast.Expr{e}
	}
	var out []Ref
	for _, x := range exprs {
		site := resolve.Site{File: n.Decl.File, N: x.Syntax(), Scope: n.Decl.Scope}
		out = append(out, Ref{Site: site, Target: project.RefTarget(c, x.Syntax(), n.Decl)})
	}
	return out
}

// Is reports whether a node is of one of the standard kinds, or of a kind
// that extends one.
func Is(c *types.Checker, n *resolve.Node, kinds ...string) bool {
	if n == nil {
		return false
	}
	p := project.KindPath(c, n)
	for _, k := range kinds {
		if p == k {
			return true
		}
	}
	return false
}

// StepTarget reports whether a node is a use case step or extension a
// reference names, as `request_refund.2a`.
func StepTarget(n *resolve.Node) bool { return n != nil && n.Shape == resolve.ShapeStep }

var placeholderRe = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)

func shapes(t *resolve.Tree, c *types.Checker, n *resolve.Node, ds *diag.List) {
	references(c, n, ds)
	switch {
	case Is(c, n, "spec.rule"):
		subjects(c, n, ds)
		ruleLinks(c, t, n, ds)
		triggers(c, n, ds)
	case Is(c, n, "spec.scenario"):
		scenario(c, n, ds)
	case Is(c, n, "spec.usecase"):
		if len(UseCaseActors(c, n)) == 0 {
			errAt(ds, n.Decl, "usecase", "use case %s references no actor; its first actor reference is its primary actor", n.Name)
		}
		UseCaseChecks(t, c, n, ds)
	case Is(c, n, "types.error"):
		placeholders(c, n, ds)
	case Is(c, n, "spec.example"):
		for _, r := range nodeRefs(c, n) {
			if r.Target != nil && Is(c, r.Target, "spec.scenario") && !isOutcome(c, r.Target) {
				errAt(ds, r.Site, "reference", "%s is a quality scenario; an example pins down an outcome scenario", r.Target.Name)
			}
		}
	case Is(c, n, "agents.skill"):
		skill(n, t, c, ds)
	case Is(c, n, "agents.workflow"):
		workflow(n, c, ds)
	case Is(c, n, "agents.verify"):
		verify(n, c, ds)
	case Is(c, n, "core.task"):
		task(n, c, ds)
	}
	seeTargets(c, n, ds)
}

// nodeRefs resolves a node's hard references: its constructor's, then its
// @touch's.
func nodeRefs(c *types.Checker, n *resolve.Node) []Ref {
	var out []Ref
	for _, a := range project.HardReferences(c, n) {
		out = append(out, Ref{Site: a.Site, Target: project.RefTarget(c, a.Expr.Syntax(), a.Site)})
	}
	return out
}

// realizedNames is how a message names the kinds in spec.touchable.
const realizedNames = "a rule, a use case or its step, a part, a lifecycle or a transition"

// references checks a node's hard references, in its constructor and its
// @touch: each names a kind its kind's `references` lists, or a kind that
// extends one, and on a kind with no list, as a type, a kind in
// spec.touchable. A term is vocabulary, which prose mentions and no
// reference names, and no reference is listed twice.
func references(c *types.Checker, n *resolve.Node, ds *diag.List) {
	k := c.KindOf(n)
	allowed, ok := c.ReferenceKinds(k)
	var refs []Ref
	if ok {
		refs = nodeRefs(c, n)
	} else {
		for _, a := range project.Touches(n) {
			refs = append(refs, Ref{Site: a.Site, Target: project.RefTarget(c, a.Expr.Syntax(), a.Site)})
		}
	}
	what := "node"
	if k != nil {
		what = k.Name
	}
	ctor := len(project.References(c, n))
	seen := map[*resolve.Node]bool{}
	for i, r := range refs {
		if r.Target == nil {
			txt := strings.TrimSpace(r.Site.N.Text())
			if i := strings.LastIndexByte(txt, '.'); i > 0 && i+1 < len(txt) && txt[i+1] >= '0' && txt[i+1] <= '9' {
				errAt(ds, r.Site, "usecase", "use case %s has no step %s", txt[:i], txt[i+1:])
			}
			continue
		}
		if seen[r.Target] && ok && i >= ctor {
			errAt(ds, r.Site, "reference", "%s is listed twice, in the constructor and in @touch; list it once", r.Target.Name)
			continue
		}
		seen[r.Target] = true
		if Is(c, r.Target, "spec.term") {
			errAt(ds, r.Site, "reference", "%s is a term, which is vocabulary: a %s doesn't reference it; mention it in the prose", r.Target.Name, what)
			continue
		}
		if ok && allows(c, allowed, r.Target) || !ok && realized(c, r.Target) {
			continue
		}
		if !ok {
			errAt(ds, r.Site, "reference", "%s is a %s, and @touch on a %s takes only %s", r.Target.Name, KindName(c, r.Target), what, realizedNames)
			continue
		}
		var names []string
		for _, a := range allowed {
			if c.IsCategory(a) && types.IsStd(a, "spec", "spec.touchable") {
				names = append(names, realizedNames)
				continue
			}
			if c.IsCategory(a) && types.IsStd(a, "spec", "spec.motivation") {
				names = append(names, "goal", "quality")
				continue
			}
			names = append(names, a.Name)
		}
		errAt(ds, r.Site, "reference", "%s is a %s, and a %s references only %s", r.Target.Name, KindName(c, r.Target), what, orList(names))
	}
}

// allows reports whether a reference to n fits a `references` list: n's
// kind, or a kind it extends, is on the list or in a category on it, or n
// is a step of a use case where use cases fit.
func allows(c *types.Checker, allowed []*resolve.Node, n *resolve.Node) bool {
	tk := c.KindOf(n)
	if StepTarget(n) {
		tk = c.KindOf(n.Parent)
		if tk == nil || !Is(c, n.Parent, "spec.usecase") {
			return false
		}
	}
	for k, i := tk, 0; k != nil && i < 8; k, i = c.Extends(k), i+1 {
		if c.Fits(k, allowed) {
			return true
		}
	}
	return false
}

// realized reports whether a node's kind, or a kind it extends, is in
// spec.touchable, or the node is a step of a use case.
func realized(c *types.Checker, n *resolve.Node) bool {
	if StepTarget(n) {
		return n.Parent != nil && Is(c, n.Parent, "spec.usecase")
	}
	for k, i := c.KindOf(n), 0; k != nil && i < 8; k, i = c.Extends(k), i+1 {
		for _, cat := range c.Categories(k) {
			if types.IsStd(cat, "spec", "spec.touchable") {
				return true
			}
		}
	}
	return false
}

func orList(names []string) string {
	switch len(names) {
	case 0:
		return "nothing"
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

// subjects checks that a rule references at most one actor, persona or
// part: its subject. A rule with none binds the system.
func subjects(c *types.Checker, n *resolve.Node, ds *diag.List) {
	var subs []Ref
	for _, r := range nodeRefs(c, n) {
		if r.Target != nil && Is(c, r.Target, "spec.actor", "spec.persona", "spec.part") {
			subs = append(subs, r)
		}
	}
	if len(subs) > 1 {
		errAt(ds, subs[1].Site, "subject", "rule %s binds %s and %s; a rule references at most one actor or part, its subject", n.Name, subs[0].Target.Name, subs[1].Target.Name)
	}
}

// ruleLinks checks that a rule's prose links no other rule: a rule is a
// leaf, which states its own fact.
func ruleLinks(c *types.Checker, t *resolve.Tree, n *resolve.Node, ds *diag.List) {
	// The signature's references are checked by references.
	sig := map[[2]int]bool{}
	for _, r := range nodeRefs(c, n) {
		s, e := r.Site.Span()
		sig[[2]int{s, e}] = true
	}
	inSig := func(r Ref) bool {
		s, _ := r.Site.Span()
		for k := range sig {
			if s >= k[0] && s < k[1] {
				return true
			}
		}
		return false
	}
	for _, r := range OwnRefs(c, t, n) {
		if !inSig(r) && r.Target != n && Is(c, r.Target, "spec.rule") {
			errAt(ds, r.Site, "rule-link", "rule %s links the rule %s; a rule references no other rule, so link the term, part or section they share, or state the fact in the rule itself", n.Name, r.Target.Name)
		}
	}
}

// seeTargets checks @see, the soft references: a term is vocabulary its
// prose mentions, which @see doesn't name.
func seeTargets(c *types.Checker, n *resolve.Node, ds *diag.List) {
	for _, a := range project.AnnotationArgs(n, "see") {
		if t := project.RefTarget(c, a.Expr.Syntax(), a.Site); t != nil && Is(c, t, "spec.term") {
			errAt(ds, a.Site, "reference", "%s is a term, which is vocabulary: @see doesn't reference it; mention it in the prose", t.Name)
		}
	}
}

// children of a node by their standard kind.
func childrenOf(c *types.Checker, n *resolve.Node, kinds ...string) []*resolve.Node {
	var out []*resolve.Node
	for _, ch := range n.Children {
		if Is(c, ch, kinds...) {
			out = append(out, ch)
		}
	}
	return out
}

func triggers(c *types.Checker, n *resolve.Node, ds *diag.List) {
	tr := childrenOf(c, n, "spec.when", "spec.if")
	if len(tr) > 1 {
		errAt(ds, tr[1].Decl, "accept", "rule accepts at most 1 trigger, when or if")
	}
}

func isOutcome(c *types.Checker, n *resolve.Node) bool {
	return len(childrenOf(c, n, "spec.given", "spec.when", "spec.then")) > 0
}

func scenario(c *types.Checker, n *resolve.Node, ds *diag.List) {
	outcome := isOutcome(c, n)
	quality := false
	for _, f := range []string{"stimulus", "environment", "response", "measure"} {
		if ch := n.Child(f); ch != nil && ch.Value != nil {
			quality = true
		}
	}
	problem := ""
	switch {
	case outcome && quality:
		problem = "mixes outcome clauses and quality fields"
	case !outcome && !quality:
		problem = "has neither outcome clauses nor quality fields"
	case outcome:
		var ill []Ref
		for _, r := range nodeRefs(c, n) {
			if r.Target == nil || !Is(c, r.Target, "spec.quality") {
				ill = append(ill, r)
			}
		}
		switch {
		case len(ill) == 0:
			problem = "references no rule or path of a use case"
		case len(ill) > 1:
			problem = "references more than one rule or path"
		}
	case quality:
		if m := n.Child("measure"); m == nil || m.Value == nil {
			problem = "has no measure"
		} else if len(project.ReferenceTargets(c, n, "spec.quality")) == 0 {
			problem = "references no quality it measures"
		} else if len(project.ReferenceTargets(c, n, "spec.quality")) < len(nodeRefs(c, n)) {
			problem = "references something other than the quality it measures"
		}
	}
	if problem != "" {
		errAt(ds, n.Decl, "scenario", "scenario %s %s", n.Name, problem)
	}
}

func placeholders(c *types.Checker, n *resolve.Node, ds *diag.List) {
	fields := map[string]*resolve.Node{}
	for _, ch := range project.ErrorMembers(c, n) {
		fields[ch.Name] = ch
	}
	used := map[string]bool{}
	for _, name := range []string{"title", "related"} {
		// The title or related message in effect, its own or inherited;
		// only its own is checked here.
		ch := c.ErrorField(n, name)
		if ch == nil || ch.Value == nil {
			continue
		}
		text := ch.Value.Syntax().Text()
		for _, m := range placeholderRe.FindAllStringSubmatchIndex(text, -1) {
			p := text[m[2]:m[3]]
			used[p] = true
			if fields[p] == nil && ch.Parent == n {
				start, _ := ch.Value.Syntax().Span()
				ds.Errorf(string(ch.ValueSite.File.ID), start+m[0], start+m[1], "placeholder",
					"{%s} in the title of %s is no member of it; declare %s with its type, as %s: String", p, n.Name, p, p)
			}
		}
	}
	for name, f := range fields {
		if !used[name] && f.Parent == n {
			warnAt(ds, f.Decl, "placeholder", "member %s of %s appears in neither its title nor its related message", name, n.Name)
		}
	}
}

// verify checks a verify gate: from std/agents 2.0 it names at least one
// task, and its prose says what passing proves.
func verify(n *resolve.Node, c *types.Checker, ds *diag.List) {
	namesTasks := false
	for _, p := range c.KindParams(c.KindOf(n), n) {
		if p.Name == "tasks" {
			namesTasks = true
			break
		}
	}
	if namesTasks && len(project.ArgRefs(c, n)) == 0 {
		errAt(ds, n.Decl, "verify", "verify names no task; name the tasks that prove it")
	}
}

// task checks a task's arguments: its positional ones name nodes, and a
// return type is the named argument returns.
func task(n *resolve.Node, c *types.Checker, ds *diag.List) {
	for _, e := range project.ArgExprs(project.KindArgs(n)) {
		site := resolve.Site{File: n.Decl.File, N: e.Syntax(), Scope: n.Decl.Scope}
		t := project.RefTarget(c, e.Syntax(), site)
		if t == nil || !c.IsType(t) && !resolve.IsBuiltin(t) {
			continue
		}
		text := strings.TrimSpace(e.Syntax().Text())
		errAt(ds, site, "type", "expected a node reference, got %s; write a return type as returns = %s", text, text)
	}
}

// skill checks an std/agents skill: its triggers, its generated name and
// description, and a name another skill took first.
func skill(n *resolve.Node, t *resolve.Tree, c *types.Checker, ds *diag.List) {
	var triggers []string
	for _, ch := range childrenOf(c, n, "agents.trigger") {
		if text := oneLine(project.ProseText(ch)); text != "" {
			triggers = append(triggers, text)
		}
	}
	if len(triggers) == 0 {
		errAt(ds, n.Decl, "skill-trigger", "skill %s has no trigger; add one saying when it's for", n.Name)
	}
	name := strings.ReplaceAll(n.Name, "_", "-")
	if length := utf8.RuneCountInString(name); length > 64 {
		errAt(ds, n.Decl, "skill-name", "skill %s becomes %s at %d characters; keep it to 64", n.Name, name, length)
	}
	description := skillDescription(n, triggers)
	if length := utf8.RuneCountInString(description); length > 1024 {
		errAt(ds, n.Decl, "skill-description", "the description of skill %s is %d characters; keep it to 1024", n.Name, length)
	}
	var earlier *resolve.Node
	past := false
	project.Own(t, func(x *resolve.Node) bool {
		if x == n {
			past = true
			return false
		}
		if !past && earlier == nil && Is(c, x, "agents.skill") && strings.ReplaceAll(x.Name, "_", "-") == name {
			earlier = x
		}
		return true
	})
	if earlier != nil {
		errAt(ds, n.Decl, "skill-name-taken", "skill %s has the name %s, as %s does; rename one", n.Name, name, earlier.Name)
	}
}

// skillDescription is the description std/agents gives a generated skill:
// the first paragraph of its purpose, then its triggers.
func skillDescription(n *resolve.Node, triggers []string) string {
	description := firstParagraph(n)
	if description != "" {
		description += " "
	}
	return description + "Use when " + strings.Join(triggers, "; ") + "."
}

// firstParagraph is a node's own prose up to its first blank line, as one
// line.
func firstParagraph(n *resolve.Node) string {
	text := strings.TrimSpace(project.ProseText(n))
	if i := strings.Index(text, "\n\n"); i >= 0 {
		text = text[:i]
	}
	return oneLine(cleanProse(text))
}

// cleanProse strips the markers of a Heron prose body, `|` lines and a
// `{{ … }}` value's braces, leaving the words.
func cleanProse(text string) string {
	text = strings.ReplaceAll(text, "{{", " ")
	text = strings.ReplaceAll(text, "}}", " ")
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "|"))
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, " ")
}

// oneLine collapses a text's lines and runs of spaces.
func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// workflow checks an std/agents workflow: its roles, steps and gates, the
// waits between them, and the values its steps read.
func workflow(n *resolve.Node, c *types.Checker, ds *diag.List) {
	roles := childrenOf(c, n, "agents.role")
	steps := childrenOf(c, n, "agents.step")
	gates := childrenOf(c, n, "agents.gate")
	if len(steps) == 0 {
		errAt(ds, n.Decl, "workflow-empty", "workflow %s has no step", n.Name)
	}
	if len(childrenOf(c, n, "agents.trigger")) == 0 {
		errAt(ds, n.Decl, "workflow-empty", "workflow %s has no trigger; add one saying when it's for", n.Name)
	}
	roleSet := map[*resolve.Node]bool{}
	for _, r := range roles {
		roleSet[r] = true
	}
	for _, r := range roles {
		for _, ref := range refsOf(c, r, "skill") {
			if ref.Target == nil || !Is(c, ref.Target, "agents.skill") {
				errAt(ds, r.Decl, "workflow-role", "role %s of workflow %s names %s, which is no skill", r.Name, n.Name, refName(ref))
			}
		}
	}
	for _, s := range steps {
		for _, ref := range refsOf(c, s, "role") {
			if ref.Target == nil || !roleSet[ref.Target] {
				errAt(ds, s.Decl, "workflow-role", "step %s of workflow %s names %s, which is no role of it", s.Name, n.Name, refName(ref))
			}
		}
	}
	members := append(append([]*resolve.Node{}, steps...), gates...)
	member := map[*resolve.Node]bool{}
	for _, x := range members {
		member[x] = true
	}
	for _, x := range members {
		for _, ref := range refsOf(c, x, "after") {
			if ref.Target == nil || !member[ref.Target] {
				errAt(ds, x.Decl, "workflow-after", "%s of workflow %s waits on %s, which is no step or gate of it", kindNode(c, x), n.Name, refName(ref))
			}
		}
	}
	waits := workflowWaits(c, n, members, member)
	workflowCycle(n, members, waits, ds)
	workflowInputs(n, steps, waits, c, ds)
}

// workflowWaits is what each step or gate waits on: its `after` names, or
// the one before it in tree order when it has none, and nothing for the
// first or an `after = []` written out.
func workflowWaits(c *types.Checker, n *resolve.Node, members []*resolve.Node, member map[*resolve.Node]bool) map[*resolve.Node][]*resolve.Node {
	waits := map[*resolve.Node][]*resolve.Node{}
	var prev *resolve.Node
	for _, ch := range n.Children {
		if !member[ch] {
			continue
		}
		if e, _ := argSite(c, ch, "after"); e != nil {
			for _, ref := range refsOf(c, ch, "after") {
				if ref.Target != nil && member[ref.Target] {
					waits[ch] = append(waits[ch], ref.Target)
				}
			}
		} else if prev != nil {
			waits[ch] = append(waits[ch], prev)
		}
		prev = ch
	}
	return waits
}

// workflowCycle reports the first cycle of the waits, listed in order.
func workflowCycle(n *resolve.Node, members []*resolve.Node, waits map[*resolve.Node][]*resolve.Node, ds *diag.List) {
	const (
		white = iota
		grey
		black
	)
	color := map[*resolve.Node]int{}
	var stack []*resolve.Node
	var visit func(*resolve.Node) bool
	visit = func(x *resolve.Node) bool {
		color[x] = grey
		stack = append(stack, x)
		for _, w := range waits[x] {
			switch color[w] {
			case grey:
				start := 0
				for i, y := range stack {
					if y == w {
						start = i
						break
					}
				}
				var names []string
				for _, y := range stack[start:] {
					names = append(names, y.Name)
				}
				names = append(names, w.Name)
				errAt(ds, n.Decl, "workflow-cycle", "workflow %s has a cycle: %s", n.Name, strings.Join(names, " -> "))
				return true
			case white:
				if visit(w) {
					return true
				}
			}
		}
		stack = stack[:len(stack)-1]
		color[x] = black
		return false
	}
	for _, x := range members {
		if color[x] == white && visit(x) {
			return
		}
	}
}

// workflowInputs reports each value a step reads that no step it waits on,
// directly or transitively, writes.
func workflowInputs(n *resolve.Node, steps []*resolve.Node, waits map[*resolve.Node][]*resolve.Node, c *types.Checker, ds *diag.List) {
	reach := func(x *resolve.Node) []*resolve.Node {
		seen := map[*resolve.Node]bool{}
		var out []*resolve.Node
		var walk func(*resolve.Node)
		walk = func(y *resolve.Node) {
			for _, w := range waits[y] {
				if seen[w] {
					continue
				}
				seen[w] = true
				out = append(out, w)
				walk(w)
			}
		}
		walk(x)
		return out
	}
	for _, s := range steps {
		writes := map[string]bool{}
		for _, w := range reach(s) {
			for _, name := range stringsOf(c, w, "out") {
				writes[name] = true
			}
		}
		for _, in := range stringsOf(c, s, "in") {
			if !writes[in] {
				errAt(ds, s.Decl, "workflow-input", "step %s of workflow %s reads %s, which isn't in the out of a step it waits on", s.Name, n.Name, in)
			}
		}
	}
}

// stringsOf reads a node's string list argument, one string or an array.
func stringsOf(c *types.Checker, n *resolve.Node, name string) []string {
	return listStrings(project.KindArg(c, n, name))
}

// listStrings reads one string expression, or an array of them.
func listStrings(e ast.Expr) []string {
	if e == nil {
		return nil
	}
	exprs := []ast.Expr{e}
	if arr, ok := e.(ast.ArrayExpr); ok {
		exprs = arr.Exprs()
	}
	var out []string
	for _, x := range exprs {
		if s, ok := resolve.StringValue(x.Syntax()); ok {
			out = append(out, s)
		}
	}
	return out
}

// kindNode names a step or gate in a message.
func kindNode(c *types.Checker, n *resolve.Node) string {
	if Is(c, n, "agents.gate") {
		return "gate " + n.Name
	}
	return "step " + n.Name
}

// refName is a reference's target name, or the text it was written as.
func refName(r Ref) string {
	if r.Target != nil {
		return r.Target.Name
	}
	if r.Site.N != nil {
		return r.Site.N.Text()
	}
	return "?"
}
