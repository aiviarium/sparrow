package types

import (
	"github.com/aiviarium/sparrow/heron/internal/core/ast"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
)

// TypeInfo is a type as a program outside the checker reads it: the
// declaration it names, as String's or an enum's, the types it's written
// with, as String in List(String), and whether it's optional.
type TypeInfo struct {
	// Decl is the declaration the type names, or nil when the checker
	// doesn't narrow it, as for a union or a type parameter.
	Decl     *resolve.Node
	Args     []TypeInfo
	Optional bool
}

// Info reads a type written in syntax, as the type of a member or a
// parameter.
func (c *Checker) Info(t ast.Type, sc *resolve.Scope, file *resolve.File) TypeInfo {
	if t == nil {
		return TypeInfo{}
	}
	return c.info(c.typeOf(t, sc, file), 0)
}

// Info reads a parameter's type.
func (p Param) Info(c *Checker) TypeInfo { return c.info(p.Type, 0) }

func (c *Checker) info(t ty, depth int) TypeInfo {
	if t.decl != nil {
		if a := c.aliasTy(t); a.decl != nil && a.decl != t.decl {
			t = a
		}
	}
	out := TypeInfo{Decl: t.decl, Optional: t.optional}
	if t.any || depth > 8 {
		out.Decl = nil
		return out
	}
	for i := range t.args {
		if _, ok := t.args[i].(ast.PositionalArg); !ok {
			continue
		}
		out.Args = append(out.Args, c.info(c.argType(t, len(out.Args)), depth+1))
	}
	return out
}

// AnnotationDecl is the annotation an annotation site names, as the checker
// resolves it, or nil.
func (c *Checker) AnnotationDecl(s resolve.Site) *resolve.Node {
	a := ast.Annotation{N: s.N}
	segs := resolve.PathSegs(a.Path().N)
	if len(segs) == 0 {
		return nil
	}
	if len(segs) == 1 {
		if x := c.coreAnnotation(s.Scope, s.File, off(s.N), segs[0]); x != nil {
			return x
		}
	}
	d := c.lookupPath(s.Scope, s.File, off(s.N), segs, c.IsAnnotation)
	if d == nil || !c.IsAnnotation(d) {
		return nil
	}
	return d
}
