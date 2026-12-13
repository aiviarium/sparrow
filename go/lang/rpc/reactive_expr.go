package rpc

// The values a view written in Sparrow computes and the calls it makes
// (sparrow.views.reactive.typed_bindings, sparrow.views.reactive.operations):
// an expression is compiled to a Source, a name and its members to the part of
// a value in scope they reach, an operation to a Compute, each with its type;
// a call is compiled to a Call of the facet's method, its arguments set into
// its input. Nothing here is evaluated: the renderer does that.

import (
	"slices"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// expr compiles a value: a literal, null, a name in scope and the members it
// follows, or an operation on values. A name or member that isn't there, an
// operation on values of the wrong types, or a call, which is an effect where
// a value stands, is reported, and its value is none.
func (r *reactive) expr(e ast.Expr) binding {
	b, _ := r.value(e)
	return b
}

// value compiles a value and reports whether it compiled, so that what
// follows a failed one isn't reported again.
func (r *reactive) value(e ast.Expr) (binding, bool) {
	switch x := e.(type) {
	case nil:
		return binding{}, false
	case ast.ParenExpr:
		return r.value(x.Expr())
	case ast.Literal, ast.StringLit:
		return r.lit(e)
	case ast.PathExpr:
		return r.named(e, resolve.PathSegs(x.Path().N))
	case ast.FieldExpr:
		b, ok := r.value(x.Expr())
		if !ok || x.Ident() == nil {
			return binding{}, false
		}
		return r.selectMember(e, b, x.Ident().Text)
	case ast.UnaryExpr:
		return r.unary(x)
	case ast.BinaryExpr:
		return r.binary(x)
	case ast.IfExpr:
		return r.conditional(x)
	case ast.CallExpr:
		// size(x), and holds(x), which is x != null
		// (sparrow.views.reactive.typed_bindings).
		if pe, ok := x.Callee().(ast.PathExpr); ok {
			name := resolve.PathText(pe.Path().N)
			if _, local := r.vars[name]; !local && (name == "size" || name == "holds") {
				var args []ast.Arg
				if x.Args().N != nil {
					args = x.Args().Args()
				}
				if len(args) != 1 {
					r.errorf(e, "%s takes one value, as %s(x)", name, name)
					return binding{}, false
				}
				p, ok := args[0].(ast.PositionalArg)
				if !ok {
					r.errorf(e, "%s takes its value by position, as %s(x)", name, name)
					return binding{}, false
				}
				b, ok := r.value(p.Expr())
				if !ok {
					return binding{}, false
				}
				if name == "holds" {
					return compute("!=", at(builtinRef(schema.TypeBool)), b, compute("null", atHand{})), true
				}
				return r.size(e, b)
			}
		}
		r.errorf(e, "a call is an effect, and stands where a value does only as a read: declare it as name: read(…) and use name")
		return binding{}, false
	default:
		r.errorf(e, "a value here is a literal, null, a name and its members, or an operation: + - * / %% == != > >= < <= and or not size holds if")
		return binding{}, false
	}
}

// lit compiles a literal: true or false, a whole number, or text.
func (r *reactive) lit(e ast.Expr) (binding, bool) {
	if s, ok := e.(ast.StringLit); ok {
		if _, plain := resolve.StringValue(s.N); !plain {
			r.errorf(e, "text with inserts is markup: write it as prose, where $name inserts a value, or join text with +")
			return binding{}, false
		}
	}
	if l, ok := e.(ast.Literal); ok && l.Number() != nil && strings.ContainsAny(l.Number().Text, ".eExX") {
		r.errorf(e, "a number in a view is a whole number, written in decimal")
		return binding{}, false
	}
	failed := r.failed
	r.failed = false
	l := r.literal(e)
	ok := !r.failed
	r.failed = r.failed || failed
	if !ok {
		return binding{}, false
	}
	return literalBinding(l), true
}

// literalBinding is a literal with the type it is of.
func literalBinding(l viewsiface.Literal) binding {
	id := map[uint64]uint64{viewsiface.LiteralBool: schema.TypeBool, viewsiface.LiteralInt: schema.TypeInt, viewsiface.LiteralText: schema.TypeString}[l.Tag]
	return binding{src: viewsiface.Source{Tag: viewsiface.SourceValue, Value: l}, typ: at(builtinRef(id))}
}

// compute is an operation on the values of args, with the type of its result.
func compute(op string, typ atHand, args ...binding) binding {
	srcs := []viewsiface.Source{}
	for _, a := range args {
		srcs = append(srcs, a.src)
	}
	return binding{src: viewsiface.Source{Tag: viewsiface.SourceCompute, Compute: &viewsiface.Expression{Op: op, Args: srcs}}, typ: typ}
}

// isNull reports whether a value is null, which has no type of its own.
func nullBinding(b binding) bool {
	return b.src.Tag == viewsiface.SourceCompute && b.src.Compute != nil && b.src.Compute.Op == "null"
}

// named compiles a name in scope and the members that follow it, the
// innermost scope's first: an item or result of a body, the view's input,
// state, reads and derived values, or null where nothing is named so.
func (r *reactive) named(e ast.Expr, segs []string) (binding, bool) {
	if len(segs) == 0 {
		return binding{}, false
	}
	var b binding
	ok := r.has(segs[0])
	if ok {
		var found bool
		b, found = r.lookup(e.Syntax(), segs[0])
		if !found {
			return binding{}, false
		}
	}
	switch {
	case ok:
	case segs[0] == "null" && len(segs) == 1:
		return compute("null", atHand{}), true
	case segs[0] == "input":
		r.errorf(e, "the view has no input: give it one with view(input = Type)")
		return binding{}, false
	case r.callable(segs):
		r.errorf(e, "%s is a call, and a call stands where a value does only as a read: declare it as name: read(%s(…))", strings.Join(segs, "."), strings.Join(segs, "."))
		return binding{}, false
	default:
		r.errorf(e, "nothing named %s is in scope here: %s", segs[0], r.inScope())
		return binding{}, false
	}
	for _, s := range segs[1:] {
		if b, ok = r.selectMember(e, b, s); !ok {
			return binding{}, false
		}
	}
	return b, true
}

// inScope lists the names in scope, for a name that isn't one of them.
func (r *reactive) inScope() string {
	names := []string{}
	for n := range r.vars {
		names = append(names, n)
	}
	if len(names) == 0 {
		return "the view declares no input, state, read or derived value, and a repeated item or a result is local to its body"
	}
	slices.Sort(names)
	return "the names in scope are " + strings.Join(names, ", ") + "; a repeated item or a result is local to its body"
}

// callable reports whether a name is a method of the facet, by its call's
// name, with its service's before it or not.
func (r *reactive) callable(segs []string) bool {
	for _, svc := range r.f.Services {
		if len(segs) > 1 && svc.API.Name != segs[0] && svc.Name != segs[0] {
			continue
		}
		for _, me := range svc.Methods {
			if n := last(segs); me.Op != nil && me.Op.Name == n || me.Name == n {
				return true
			}
		}
	}
	return false
}

// selectMember follows a member of a value: a field of a struct or a variant of a
// union, by the tree's name or the facet's, through optionals and aliases, or
// the size of a list, a map or text that has no member of that name.
func (r *reactive) selectMember(e ast.Expr, b binding, name string) (binding, bool) {
	t := through(b.typ.ref)
	var x *SparrowField
	if b.typ.known() && t != nil && (t.Kind == schema.KindStruct || t.Kind == schema.KindUnion) {
		x = r.m.memberNamed(t, name)
	}
	switch {
	case x == nil && name == "size" && (!b.typ.known() || sized(b.typ.ref)):
		return r.size(e, b)
	case nullBinding(b):
		r.errorf(e, "null has no member %s", name)
		return binding{}, false
	case !b.typ.set:
		r.errorf(e, "%s has no member %s: there is no value of a type of the facet to follow it from", sourceWords(b.src), name)
		return binding{}, false
	case b.typ.unknown:
		r.errorf(e, "%s is of another facet, and only the whole of it is known here: it has no member %s", sourceWords(b.src), name)
		return binding{}, false
	case x == nil:
		r.errorf(e, "%s has no member %s", b.typ.ref, name)
		return binding{}, false
	}
	src := b.src
	switch src.Tag {
	case viewsiface.SourceItem:
		src.Item = append(slices.Clone(src.Item), x.Tag)
	case viewsiface.SourceInput:
		src.Input = append(slices.Clone(src.Input), x.Tag)
	case viewsiface.SourceState:
		src.State.Path = append(slices.Clone(src.State.Path), x.Tag)
	case viewsiface.SourceRead:
		src.Read.Path = append(slices.Clone(src.Read.Path), x.Tag)
	default:
		r.errorf(e, "%s is computed, and a computed value is used whole: it has no member %s here", sourceWords(b.src), name)
		return binding{}, false
	}
	return binding{src: src, typ: at(x.Type)}, true
}

// sourceWords says what a source is, in words.
func sourceWords(s viewsiface.Source) string {
	switch s.Tag {
	case viewsiface.SourceItem:
		return "the item at hand"
	case viewsiface.SourceInput:
		return "the view's input"
	case viewsiface.SourceState:
		return "the state " + s.State.Name
	case viewsiface.SourceRead:
		return "the read " + s.Read.Name
	case viewsiface.SourceValue:
		return "a literal"
	}
	return "the value"
}

// size is the number of items of a list or a map, or of characters of text.
func (r *reactive) size(e ast.Expr, b binding) (binding, bool) {
	if b.typ.known() && !sized(b.typ.ref) || nullBinding(b) {
		r.errorf(e, "size is of a list, a map or text, and %s is %s", sourceWords(b.src), typeWords(b))
		return binding{}, false
	}
	return compute("size", at(builtinRef(schema.TypeInt)), b), true
}

// sized reports whether a value of the type has a size.
func sized(ref SparrowRef) bool {
	switch classOf(ref) {
	case "list", "map", "text":
		return true
	}
	return false
}

// typeWords says the type of a value.
func typeWords(b binding) string {
	switch {
	case nullBinding(b):
		return "null"
	case b.typ.known():
		return "a " + plain(b.typ.ref).String()
	}
	return "of a type unknown here"
}

// classOf sorts a type into what the operations tell apart: number, text,
// bool, time, uuid, bytes, list, map, enum, struct, or other.
func classOf(ref SparrowRef) string {
	r := plain(ref)
	switch r.Kind {
	case schema.RefList, schema.RefStream:
		return "list"
	case schema.RefMap:
		return "map"
	case schema.RefNamed:
	default:
		return "other"
	}
	if r.Type != nil {
		if r.Type.Kind == schema.KindEnum {
			return "enum"
		}
		return "struct"
	}
	switch r.Builtin {
	case schema.TypeInt, schema.TypeUint, schema.TypeFloat32, schema.TypeFloat64:
		return "number"
	case schema.TypeString:
		return "text"
	case schema.TypeBool:
		return "bool"
	case schema.TypeTimestamp:
		return "time"
	case schema.TypeUUID:
		return "uuid"
	case schema.TypeBytes:
		return "bytes"
	}
	return "other"
}

// class is the class of a value's type, "" where it isn't known.
func class(b binding) string {
	if !b.typ.known() || nullBinding(b) {
		return ""
	}
	return classOf(b.typ.ref)
}

// unary compiles not, and the negation of a number.
func (r *reactive) unary(e ast.UnaryExpr) (binding, bool) {
	if e.Question() != nil {
		r.errorf(e, "an optional type is no value")
		return binding{}, false
	}
	if e.Minus() != nil {
		if l, ok := e.Expr().(ast.Literal); ok && l.Number() != nil {
			return r.lit(e)
		}
	}
	b, ok := r.value(e.Expr())
	if !ok {
		return binding{}, false
	}
	if e.KwNot() != nil {
		if c := class(b); c != "" && c != "bool" || nullBinding(b) {
			r.errorf(e, "not is of a Bool, and %s is %s", sourceWords(b.src), typeWords(b))
			return binding{}, false
		}
		return compute("not", at(builtinRef(schema.TypeBool)), b), true
	}
	if c := class(b); c != "" && c != "number" || nullBinding(b) {
		r.errorf(e, "- is of a number, and %s is %s", sourceWords(b.src), typeWords(b))
		return binding{}, false
	}
	zero := literalBinding(viewsiface.Literal{Tag: viewsiface.LiteralInt})
	return compute("-", b.typ, zero, b), true
}

// binaryOps are the operations written between two values, by their tokens.
var binaryOps = map[syntax.Kind]string{
	syntax.Plus: "+", syntax.Minus: "-", syntax.Star: "*", syntax.Slash: "/", syntax.Percent: "%",
	syntax.EqEq: "==", syntax.NotEq: "!=", syntax.Gt: ">", syntax.GtEq: ">=", syntax.Lt: "<", syntax.LtEq: "<=",
	syntax.KwAnd: "and", syntax.KwOr: "or",
}

// opOf is the operation of a binary expression, "" for one a view can't
// compute, with the token as written.
func opOf(e ast.BinaryExpr) (string, string) {
	for _, c := range e.N.Children {
		if t, ok := c.(*syntax.Token); ok && t.Kind != syntax.KindNone {
			if op, ok := binaryOps[t.Kind]; ok {
				return op, t.Text
			}
			switch t.Kind {
			case syntax.KwIn, syntax.KwIs, syntax.Bar:
				return "", t.Text
			}
		}
	}
	return "", ""
}

// binary compiles an operation on two values: arithmetic of numbers, or + of
// text; a comparison of values of one type, or of a value with null; and and
// or of Bools.
func (r *reactive) binary(e ast.BinaryExpr) (binding, bool) {
	op, written := opOf(e)
	if op == "" {
		r.errorf(e, "a view computes no %s: its operations are + - * / %% == != > >= < <= and or not size holds if", strconv.Quote(written))
		return binding{}, false
	}
	l, lok := r.value(e.Lhs())
	rr, rok := r.value(e.Rhs())
	if !lok || !rok {
		return binding{}, false
	}
	boolean := at(builtinRef(schema.TypeBool))
	lc, rc := class(l), class(rr)
	switch op {
	case "and", "or":
		for _, b := range []binding{l, rr} {
			if c := class(b); c != "" && c != "bool" || nullBinding(b) {
				r.errorf(e, "%s is of Bools, and %s is %s", op, sourceWords(b.src), typeWords(b))
				return binding{}, false
			}
		}
		return compute(op, boolean, l, rr), true
	case "==", "!=":
		if !equatable(l, rr) {
			r.errorf(e, "%s compares values of one type, and these are %s and %s", op, typeWords(l), typeWords(rr))
			return binding{}, false
		}
		return compute(op, boolean, l, rr), true
	case ">", ">=", "<", "<=":
		if nullBinding(l) || nullBinding(rr) || !ordered(lc) || !ordered(rc) || lc != "" && rc != "" && lc != rc {
			r.errorf(e, "%s orders two numbers, texts or times, and these are %s and %s", op, typeWords(l), typeWords(rr))
			return binding{}, false
		}
		return compute(op, boolean, l, rr), true
	}
	if op == "+" && (lc == "text" || rc == "text") {
		if lc != "" && lc != "text" || rc != "" && rc != "text" || nullBinding(l) || nullBinding(rr) {
			r.errorf(e, "+ joins two texts, and these are %s and %s", typeWords(l), typeWords(rr))
			return binding{}, false
		}
		return compute(op, at(builtinRef(schema.TypeString)), l, rr), true
	}
	if lc != "" && lc != "number" || rc != "" && rc != "number" || nullBinding(l) || nullBinding(rr) {
		r.errorf(e, "%s is of two numbers, and these are %s and %s", op, typeWords(l), typeWords(rr))
		return binding{}, false
	}
	return compute(op, arithmetic(l, rr), l, rr), true
}

// ordered reports whether values of a class have an order, or the class
// isn't known.
func ordered(c string) bool {
	switch c {
	case "", "number", "text", "time":
		return true
	}
	return false
}

// equatable reports whether two values can be equal: null and any value, or
// values of one type, numbers of any width, and text with an enum's value or
// a key written as text.
func equatable(a, b binding) bool {
	ac, bc := class(a), class(b)
	switch {
	case nullBinding(a) || nullBinding(b) || ac == "" || bc == "":
		return true
	case ac == "number" && bc == "number":
		return true
	case a.src.Tag == viewsiface.SourceValue && ac == "text" && (bc == "enum" || bc == "uuid" || bc == "time"),
		b.src.Tag == viewsiface.SourceValue && bc == "text" && (ac == "enum" || ac == "uuid" || ac == "time"):
		return true
	}
	return same(a.typ.ref, b.typ.ref)
}

// arithmetic is the type of the result of arithmetic: a Float where either is
// one, a u64 of two, and an Int otherwise.
func arithmetic(a, b binding) atHand {
	switch {
	case !a.typ.known():
		return b.typ
	case !b.typ.known():
		return a.typ
	}
	x, y := plain(a.typ.ref).Builtin, plain(b.typ.ref).Builtin
	switch {
	case x == schema.TypeFloat64 || y == schema.TypeFloat64 || x == schema.TypeFloat32 || y == schema.TypeFloat32:
		return at(builtinRef(schema.TypeFloat64))
	case x == schema.TypeUint && y == schema.TypeUint:
		return at(builtinRef(schema.TypeUint))
	}
	return at(builtinRef(schema.TypeInt))
}

// conditional compiles if c { a } else { b }: a where the Bool c holds, else
// b, each one value.
func (r *reactive) conditional(e ast.IfExpr) (binding, bool) {
	one := func(c ast.Code) (binding, bool) {
		if c.N == nil || len(c.Stmts()) != 1 {
			r.errorf(e, "each branch of an if in a view is one value: if c { a } else { b }")
			return binding{}, false
		}
		s, ok := c.Stmts()[0].(ast.ExprStmt)
		if !ok || s.Expr() == nil {
			r.errorf(e, "each branch of an if in a view is one value: if c { a } else { b }")
			return binding{}, false
		}
		return r.value(s.Expr())
	}
	if e.KwElse() == nil {
		r.errorf(e, "an if in a view has an else: its value is one or the other")
		return binding{}, false
	}
	c, cok := r.value(e.Cond())
	then, tok := one(e.Then())
	var other binding
	var ook bool
	if e.ElseIf().N != nil {
		other, ook = r.conditional(e.ElseIf())
	} else {
		other, ook = one(e.Else())
	}
	if !cok || !tok || !ook {
		return binding{}, false
	}
	if cc := class(c); cc != "" && cc != "bool" || nullBinding(c) {
		r.errorf(e.Cond(), "an if tests a Bool, and %s is %s", sourceWords(c.src), typeWords(c))
		return binding{}, false
	}
	if !equatable(then, other) {
		r.errorf(e, "the branches of an if are values of one type, and these are %s and %s", typeWords(then), typeWords(other))
		return binding{}, false
	}
	typ := then.typ
	if nullBinding(then) || !then.typ.known() {
		typ = other.typ
	}
	return compute("if", typ, c, then, other), true
}

// A callParam is a parameter of a method a view calls: its name, the part of
// the input it sets, its type, and whether it may be left out.
type callParam struct {
	name     string
	to       []uint64
	typ      SparrowRef
	optional bool
}

// params are the parameters of a method, in order, and whether a view can
// call it: one that streams from the client can't.
func (r *reactive) params(me *SparrowMethod) ([]callParam, bool) {
	in := me.Input
	switch {
	case in.Kind == schema.RefStream || in.Kind == schema.RefByteStream:
		return nil, false
	case in.Kind == schema.RefNamed && in.Type == nil && in.Builtin == schema.TypeUnit:
		return nil, true
	}
	var sig []param
	if me.Op != nil {
		sig, _ = r.m.r.opSignature(me.Op)
	}
	if me.InputType == nil {
		// The one parameter, unwrapped: it is the whole input.
		p := callParam{to: []uint64{}, typ: in, optional: in.Kind == schema.RefOptional}
		if len(sig) == 1 {
			p.name, p.optional = sig[0].name, p.optional || sig[0].optional
		}
		return []callParam{p}, true
	}
	var out []callParam
	for i, f := range me.InputType.Fields {
		if f.Removed {
			continue
		}
		p := callParam{name: f.Name, to: []uint64{f.Tag}, typ: f.Type, optional: f.Optional || f.Type.Kind == schema.RefOptional}
		if f.Node != nil {
			p.name = f.Node.Name
		} else if i < len(sig) {
			p.name, p.optional = sig[i].name, p.optional || sig[i].optional
		}
		out = append(out, p)
	}
	return out, true
}

// invoke compiles a call of a method of the facet, by its name, with its
// service's before it where several have it, and its arguments by position
// or by name, and returns the type of its result. A required parameter is
// given. An automatic call, a read the view makes itself, is of an idempotent
// method whose effect is read (sparrow.views.reactive.typed_bindings).
func (r *reactive) invoke(e ast.Expr, auto bool) (*viewsiface.Call, atHand) {
	for {
		p, ok := e.(ast.ParenExpr)
		if !ok {
			break
		}
		e = p.Expr()
	}
	ce, ok := e.(ast.CallExpr)
	if !ok {
		r.errorf(e, "a call is written as service.method(arguments)")
		return nil, atHand{}
	}
	if pe, ok := ce.Callee().(ast.PathExpr); ok {
		if segs := resolve.PathSegs(pe.Path().N); len(segs) > 0 {
			if _, local := r.vars[segs[0]]; local && !r.callable(segs) {
				r.errorf(ce.Callee(), "%s is a value in scope, and no call of %s", segs[0], r.f.Name)
				return nil, atHand{}
			}
		}
	}
	me := r.method(ce.Callee())
	if me == nil {
		return nil, atHand{}
	}
	if auto {
		effect := viewsiface.EffectOf(&schema.Method{Name: me.Name, Annotations: me.Annotations})
		switch {
		case !me.Idempotent:
			r.errorf(e, "%s isn't idempotent, so a view doesn't call it of itself: read(…) is of an idempotent read; call it from a button or a form", me.Name)
			return nil, atHand{}
		case effect != viewsiface.EffectRead:
			r.errorf(e, "%s has the effect %s, so a view doesn't call it of itself: read(…) is of an idempotent read; call it from a button or a form", me.Name, effect)
			return nil, atHand{}
		}
	}
	params, callable := r.params(me)
	if !callable {
		r.errorf(e, "%s streams from the client, and a view can't call it", me.Name)
		return nil, atHand{}
	}
	out := &viewsiface.Call{Method: me.ID}
	given := make([]bool, len(params))
	ok = true
	set := func(i int, x ast.Expr) {
		p := params[i]
		if given[i] {
			r.errorf(x, "%s is given twice", p.name)
			ok = false
			return
		}
		given[i] = true
		b, fine := r.value(x)
		if !fine || !r.fits(x, b, p) {
			ok = false
			return
		}
		out.Set = append(out.Set, viewsiface.Assign{To: p.to, From: b.src})
	}
	pos := 0
	for _, a := range ce.Args().Args() {
		switch a := a.(type) {
		case ast.PositionalArg:
			if pos >= len(params) {
				r.errorf(a.Expr(), "%s takes %s", me.Name, takes(params))
				ok = false
				continue
			}
			set(pos, a.Expr())
			pos++
		case ast.NamedArg:
			if a.Ident() == nil {
				continue
			}
			i := slices.IndexFunc(params, func(p callParam) bool { return p.name == a.Ident().Text })
			if i < 0 {
				r.errorf(a.Expr(), "%s has no parameter %s: it takes %s", me.Name, a.Ident().Text, takes(params))
				ok = false
				continue
			}
			set(i, a.Expr())
		}
	}
	var missing []string
	for i, p := range params {
		if !given[i] && !p.optional {
			missing = append(missing, p.name)
		}
	}
	if len(missing) > 0 {
		r.errorf(e, "%s needs %s: give it as name = value", me.Name, strings.Join(missing, ", "))
		ok = false
	}
	if !ok {
		return nil, atHand{}
	}
	return out, result(me)
}

// takes says the parameters of a method.
func takes(ps []callParam) string {
	if len(ps) == 0 {
		return "no arguments"
	}
	names := make([]string, len(ps))
	for i, p := range ps {
		names[i] = p.name
		if p.optional {
			names[i] += "?"
		}
	}
	return strings.Join(names, ", ")
}

// fits checks that a value is one a parameter takes: a value of its type, a
// literal of its kind, a number computed for a number, or null where it may be
// left out. An optional value is taken where one is required: the read waits
// while it holds none (sparrow.views.reactive.dependencies).
func (r *reactive) fits(e ast.Expr, b binding, p callParam) bool {
	want, wc := p.typ, classOf(p.typ)
	switch {
	case nullBinding(b):
		if p.optional {
			return true
		}
		r.errorf(e, "%s is required, and null leaves it out", p.name)
		return false
	case b.src.Tag == viewsiface.SourceValue:
		l := b.src.Value
		switch {
		case l.Tag == viewsiface.LiteralBool && wc == "bool",
			l.Tag == viewsiface.LiteralInt && wc == "number" && (l.Int >= 0 || plain(want).Builtin != schema.TypeUint),
			l.Tag == viewsiface.LiteralText && (wc == "text" || wc == "uuid" || wc == "time" || wc == "enum"):
			return true
		}
	case !b.typ.known():
		return true
	case b.src.Tag == viewsiface.SourceCompute && class(b) == "number" && wc == "number":
		return true
	case same(want, b.typ.ref):
		return true
	}
	r.errorf(e, "%s takes a %s, and this is %s", p.name, plain(want), typeWords(b))
	return false
}
