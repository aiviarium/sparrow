package bind

import (
	"fmt"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/project"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/lang/types"
)

// Check reports what's wrong with a tree's contracts on every transport:
// a notification that would need an answer, a service that implements
// another without declaring what it declares, a service with two bindings
// of one protocol, and an HTTP binding's entries that don't say where
// everything goes or can't be negotiated.
func Check(t *resolve.Tree, c *types.Checker) diag.List {
	var ds diag.List
	errorf := func(s resolve.Site, code, format string, args ...any) {
		start, end := s.Span()
		file := ""
		if s.File != nil {
			file = string(s.File.ID)
		}
		ds.Errorf(file, start, end, code, format, args...)
	}
	type bridge struct {
		svc       *resolve.Node
		transport string
	}
	first := map[bridge]*Binding{}
	project.Own(t, func(n *resolve.Node) bool {
		switch {
		case IsNotification(c, n):
			notification(c, n, errorf)
		case IsService(c, n):
			implements(c, n, errorf)
		case IsBinding(c, n):
			b := Read(c, n)
			if b == nil {
				break
			}
			if k := (bridge{b.Service, b.Transport}); b.Service != nil && DefaultMapped(b.Transport) {
				if prev := first[k]; prev != nil {
					errorf(n.Decl, "binding", "%s has a %s binding already, %s: a facet carries one mapping for each protocol", b.Service.Name, b.Transport, prev.Name())
				} else {
					first[k] = b
				}
			}
			if b.Transport == "http" {
				checkHTTP(c, b, errorf)
			}
		}
		return true
	})
	return ds
}

type reporter func(s resolve.Site, code, format string, args ...any)

// notification reports what a notification can't have: nothing answers
// it, so it throws nothing, and it's one message, so nothing streams.
func notification(c *types.Checker, n *resolve.Node, errorf reporter) {
	for _, a := range project.Annotations(n, "throws") {
		errorf(a, "notification", "%s is a notification, which is never answered, so it can't throw", n.Name)
	}
	if n.Decl.N == nil || n.Decl.N.Kind != syntax.Declare {
		return
	}
	for _, p := range (ast.Declare{N: n.Decl.N}).Params().Params() {
		if p.Ident() == nil {
			continue
		}
		if nt, ok := p.Type().(ast.NamedType); ok {
			segs := resolve.PathSegs(nt.Path().N)
			if len(segs) > 0 && segs[len(segs)-1] == "Stream" {
				errorf(resolve.Site{File: n.Decl.File, N: p.N, Scope: n.Decl.Scope}, "notification", "%s is a notification, a single message, so %s can't be a stream: make it a call", n.Name, p.Ident().Text)
			}
		}
	}
}

// implements reports a service that implements another but doesn't
// declare each of its calls and notifications as it does. A service with
// no calls or notifications of its own takes them as they are, and so does
// one whose own are all others: it adds to the interface's.
func implements(c *types.Checker, svc *resolve.Node, errorf reporter) {
	ifaces := Implements(c, svc)
	if len(ifaces) == 0 {
		return
	}
	own := map[string]*resolve.Node{}
	for _, ch := range svc.Children {
		if ch.Name != "" && IsExchange(c, ch) {
			own[ch.Name] = ch
		}
	}
	if len(own) == 0 {
		return
	}
	for _, i := range ifaces {
		if i == svc {
			errorf(svc.Decl, "implements", "%s can't implement itself", svc.Name)
			continue
		}
		members := Members(c, i)
		redeclared := false
		for _, m := range members {
			redeclared = redeclared || own[m.Name] != nil
		}
		for _, m := range members {
			mine := own[m.Name]
			if !redeclared {
				break
			}
			if mine == nil {
				errorf(svc.Decl, "implements", "%s implements %s but doesn't declare %s: declare every call and notification of it, or none to take them as they are", svc.Name, i.Name, m.Name)
				continue
			}
			if diff := differs(c, mine, m); diff != "" {
				errorf(mine.Decl, "implements", "%s.%s differs from %s.%s, which %s implements: %s", svc.Name, mine.Name, i.Name, m.Name, svc.Name, diff)
			}
		}
	}
}

// differs says how a call or notification differs from the one it
// implements, or "".
func differs(c *types.Checker, a, b *resolve.Node) string {
	ka, kb := project.KindPath(c, a), project.KindPath(c, b)
	if ka != kb {
		return fmt.Sprintf("it's a %s, not a %s", last(ka), last(kb))
	}
	if pa, pb := paramsText(a), paramsText(b); pa != pb {
		return fmt.Sprintf("it takes (%s), not (%s)", pa, pb)
	}
	if ra, rb := exprText(project.KindArg(c, a, "returns")), exprText(project.KindArg(c, b, "returns")); ra != rb {
		if ra == "" {
			ra = "nothing"
		}
		if rb == "" {
			rb = "nothing"
		}
		return fmt.Sprintf("it returns %s, not %s", ra, rb)
	}
	if ta, tb := throwsText(c, a), throwsText(c, b); ta != tb {
		if ta == "" {
			ta = "nothing"
		}
		if tb == "" {
			tb = "nothing"
		}
		return fmt.Sprintf("it throws %s, not %s", ta, tb)
	}
	return ""
}

func last(path string) string {
	if i := strings.LastIndex(path, "."); i >= 0 {
		return path[i+1:]
	}
	return path
}

func exprText(e ast.Expr) string {
	if e == nil {
		return ""
	}
	return strings.Join(strings.Fields(e.Syntax().Text()), " ")
}

func paramsText(n *resolve.Node) string {
	if n.Decl.N == nil || n.Decl.N.Kind != syntax.Declare {
		return ""
	}
	var out []string
	for _, p := range (ast.Declare{N: n.Decl.N}).Params().Params() {
		if p.Ident() == nil {
			continue
		}
		s := p.Ident().Text
		if p.Question() != nil {
			s += "?"
		}
		if p.Type() != nil {
			s += ": " + strings.Join(strings.Fields(p.Type().Syntax().Text()), " ")
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

func throwsText(c *types.Checker, n *resolve.Node) string {
	var out []string
	for _, a := range project.AnnotationArgs(n, "throws") {
		if t := project.RefTarget(c, a.Expr.Syntax(), a.Site); t != nil {
			out = append(out, t.Name)
		} else {
			out = append(out, exprText(a.Expr))
		}
	}
	return strings.Join(out, ", ")
}
