package bridge

import (
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"

	// The well-known types the mapping imports resolve from the registry.
	_ "google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/emptypb"
	_ "google.golang.org/protobuf/types/known/timestamppb"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// The protobuf mapping of a facet (sparrow.bridges.grpc): its package, one
// gRPC service for each of its services, the messages and enums of the
// types its methods reach, and the file descriptor that holds them. It
// reads the `sparrow.proto` annotations, and a malformed one counts as
// absent (sparrow.bridges.annotations.malformed_annotations).

// Meta is an input field a method sends as gRPC metadata.
type Meta struct {
	Name  string // the metadata key, in lower case
	Field *schema.Field
}

// ProtoMethod is a method gRPC carries.
type ProtoMethod struct {
	*Method
	// Service and Name are the gRPC service's and the method's names, and
	// Path is `/<package>.<Service>/<Method>`.
	Service, Name, Path string
	// NoSideEffects marks a method Connect also serves by GET.
	NoSideEffects, Idempotent bool
	// TimeoutMs is the deadline of a call that sets none, 0 for none.
	TimeoutMs uint64
	// Meta lists the input fields sent as metadata.
	Meta []Meta
	// Wrap names the request message's one field, which holds the whole
	// input; empty where the input's own fields are the message's.
	Wrap string
	// Out names the response message's one field; empty for a `unit`.
	Out string
	// Req and Resp are the messages of one request and one response, or of
	// one item of a stream.
	Req, Resp protoreflect.MessageDescriptor
	// Desc is the method's descriptor.
	Desc protoreflect.MethodDescriptor

	fields            []*schema.Field // the input's fields the request message holds
	unit              bool            // the input is `unit`
	reqName, respName string
	reqType, respType string
}

// Proto is the protobuf mapping of one facet under one listed name.
type Proto struct {
	Package string
	// Path is the name of the facet's file descriptor, as `acme/parcels/v1/facet.proto`.
	Path string
	File protoreflect.FileDescriptor
	// Methods lists the carried methods in the order of the facet.
	Methods []*ProtoMethod

	f       *Facet
	byPath  map[string]*ProtoMethod
	msgs    map[uint64]protoreflect.MessageDescriptor
	nums    map[*schema.Field]int32
	enums   map[uint64]map[uint64]int32 // sigil -> number, by enum type
	carried map[uint64]*ProtoMethod     // by method ID
	typeOf  map[protoreflect.FullName]uint64
}

type protoKey struct {
	listed  string
	derived bool
}

// Proto returns the protobuf mapping of the facet, listed to the caller as
// listed; the package is the derived one where derived is set
// (sparrow.bridges.grpc.clashing_packages). It is computed once.
func (f *Facet) Proto(listed string, derived bool) *Proto {
	return f.Ext(protoKey{listed, derived}, func(f *Facet) any { return buildProto(f, listed, derived) }).(*Proto)
}

// Lookup finds a method by its path, `/<package>.<Service>/<Method>`.
func (p *Proto) Lookup(path string) *ProtoMethod { return p.byPath[path] }

// Method returns the mapping of a carried method, or nil.
func (p *Proto) Method(m *Method) *ProtoMethod { return p.carried[m.Def.ID] }

// DerivedPackage is the protobuf package of a facet that names none
// (sparrow.bridges.grpc.derived_package).
func DerivedPackage(listed, version string) string {
	segs := strings.Split(strings.NewReplacer("/", ".", "-", "_").Replace(listed), ".")
	for i, s := range segs {
		if s != "" && s[0] >= '0' && s[0] <= '9' {
			segs[i] = "_" + s
		}
	}
	return strings.Join(segs, ".") + ".v" + schema.Major(version)
}

var packageName = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`)

// words of a name, in upper camel case, snake case and upper snake case.
func upperCamel(name string) string {
	var b strings.Builder
	for _, w := range nameWords(name) {
		b.WriteString(strings.ToUpper(w[:1]) + w[1:])
	}
	return b.String()
}

func snake(name string) string      { return strings.Join(nameWords(name), "_") }
func upperSnake(name string) string { return strings.ToUpper(snake(name)) }

func lastDot(s string) string { return s[strings.LastIndexByte(s, '.')+1:] }

var intKinds = map[string]descriptorpb.FieldDescriptorProto_Type{
	"int32": descriptorpb.FieldDescriptorProto_TYPE_INT32, "sint32": descriptorpb.FieldDescriptorProto_TYPE_SINT32,
	"sint64": descriptorpb.FieldDescriptorProto_TYPE_SINT64, "sfixed32": descriptorpb.FieldDescriptorProto_TYPE_SFIXED32,
	"sfixed64": descriptorpb.FieldDescriptorProto_TYPE_SFIXED64,
}

var uintKinds = map[string]descriptorpb.FieldDescriptorProto_Type{
	"uint32": descriptorpb.FieldDescriptorProto_TYPE_UINT32, "fixed32": descriptorpb.FieldDescriptorProto_TYPE_FIXED32,
	"fixed64": descriptorpb.FieldDescriptorProto_TYPE_FIXED64,
}

type pbuilder struct {
	p     *Proto
	f     *Facet
	idx   map[uint64]*schema.TypeDef
	file  *descriptorpb.FileDescriptorProto
	need  []uint64
	seen  map[uint64]bool
	memo  map[uint64]bool
	types map[uint64]protoreflect.FullName
	docs  []*descriptorpb.SourceCodeInfo_Location
}

func buildProto(f *Facet, listed string, derived bool) *Proto {
	def := f.Def
	p := &Proto{f: f, byPath: map[string]*ProtoMethod{}, msgs: map[uint64]protoreflect.MessageDescriptor{}, typeOf: map[protoreflect.FullName]uint64{},
		nums: map[*schema.Field]int32{}, enums: map[uint64]map[uint64]int32{}, carried: map[uint64]*ProtoMethod{}}
	p.Package = DerivedPackage(listed, def.Version)
	if r, ok := Annotation(def.Annotations, "sparrow.proto"); ok && !derived {
		if s, _ := r.Text("package"); r.Valid() && packageName.MatchString(s) {
			p.Package = s
		}
	}
	p.Path = strings.ReplaceAll(p.Package, ".", "/") + "/facet.proto"
	b := &pbuilder{p: p, f: f, idx: def.TypeIndex(), seen: map[uint64]bool{}, memo: map[uint64]bool{}, types: map[uint64]protoreflect.FullName{},
		file: &descriptorpb.FileDescriptorProto{Name: proto.String(p.Path), Package: proto.String(p.Package), Syntax: proto.String("proto3")}}
	b.methods()
	b.messages()
	b.services()
	b.file.SourceCodeInfo = &descriptorpb.SourceCodeInfo{Location: b.docs}
	fd, err := protodesc.NewFile(b.file, protoregistry.GlobalFiles)
	if err != nil {
		// Only a bug of the mapping can give a file that doesn't build: no
		// method is carried then.
		p.Methods, p.byPath, p.carried = nil, map[string]*ProtoMethod{}, map[uint64]*ProtoMethod{}
		return p
	}
	p.File = fd
	b.resolve()
	return p
}

// number is a field's or variant's number.
func (p *Proto) number(fd *schema.Field) int32 {
	if n, ok := p.nums[fd]; ok {
		return n
	}
	n := int32(fd.Tag) + 1
	if r, ok := Annotation(fd.Annotations, "sparrow.proto"); ok {
		if v, has := r.Uint("number"); has && r.Valid() && v >= 1 && v <= 536870911 && (v < 19000 || v > 19999) {
			n = int32(v)
		}
	}
	p.nums[fd] = n
	return n
}

// methods decides which methods gRPC carries and names them.
func (b *pbuilder) methods() {
	p, f := b.p, b.f
	used := map[string]bool{}
	for _, m := range f.Methods {
		if !m.Plain || m.Shape == Notification {
			continue
		}
		pm := &ProtoMethod{Method: m, Name: upperCamel(m.Def.Name), Service: upperCamel(m.Service.Name)}
		if !strings.HasSuffix(pm.Service, "Service") {
			pm.Service += "Service"
		}
		if r, ok := Annotation(m.Service.Annotations, "sparrow.proto"); ok {
			if n, _ := r.Text("name"); r.Valid() && n != "" {
				pm.Service = n
			}
		}
		var request string
		if r, ok := Annotation(m.Def.Annotations, "sparrow.proto"); ok {
			name, _ := r.Text("name")
			idem, hasIdem := r.Uint("idempotency")
			ms, _ := r.Uint("timeout_ms")
			meta, _ := r.TextMap("metadata")
			req, _ := r.Text("request")
			if r.Valid() {
				if name != "" {
					pm.Name = name
				}
				pm.NoSideEffects, pm.Idempotent, pm.TimeoutMs, request = hasIdem && idem == 0, hasIdem && idem == 1, ms, req
				if st := f.Struct(m.Input); st != nil && request == "" && m.Shape != ClientStream && m.Shape != BidiStream {
					for _, e := range meta {
						if fd := liveField(st, e[0]); fd != nil {
							if _, _, ok := textual(b.idx, fd.Type); ok {
								pm.Meta = append(pm.Meta, Meta{strings.ToLower(e[1]), fd})
							}
						}
					}
				}
			}
		}
		pm.Path = "/" + p.Package + "." + pm.Service + "/" + pm.Name
		st := f.Struct(m.Input)
		switch {
		case isNamed(b.idx, m.Input, schema.TypeUnit):
			pm.unit = true
		case request != "" || st == nil:
			pm.Wrap = coalesce(request, "value")
			if !b.ok(m.Input, true) {
				continue
			}
		default:
			skip := map[*schema.Field]bool{}
			for _, mt := range pm.Meta {
				skip[mt.Field] = true
			}
			bad := false
			for _, fd := range LiveFields(st) {
				if !skip[fd] {
					pm.fields = append(pm.fields, fd)
					bad = bad || !b.ok(fd.Type, true)
				}
			}
			if bad {
				continue
			}
		}
		if !isNamed(b.idx, m.Output, schema.TypeUnit) {
			if !b.ok(m.Output, true) {
				continue
			}
			pm.Out = b.outName(m.Output)
		}
		if used[pm.Path] {
			continue
		}
		used[pm.Path] = true
		p.Methods = append(p.Methods, pm)
		p.byPath[pm.Path] = pm
		p.carried[m.Def.ID] = pm
	}
}

// outName names a response message's field after its type
// (sparrow.bridges.grpc.messages.response_message).
func (b *pbuilder) outName(t schema.TypeRef) string {
	t = resolve(b.idx, t)
	for t.Kind == schema.RefOptional {
		t = resolve(b.idx, *t.Elem)
	}
	switch t.Kind {
	case schema.RefList:
		return "items"
	case schema.RefMap:
		return "entries"
	case schema.RefNamed:
		if td := b.idx[t.ID]; td != nil {
			return snake(td.Name)
		}
	}
	return "value"
}

// ok reports whether a type has a protobuf form, as a field's whole type
// where top is set (sparrow.bridges.grpc.messages.unmappable).
func (b *pbuilder) ok(t schema.TypeRef, top bool) bool {
	t = resolve(b.idx, t)
	elem := func(e schema.TypeRef) bool { e = resolve(b.idx, e); return e.Kind == schema.RefNamed && b.ok(e, false) }
	switch t.Kind {
	case schema.RefOptional:
		return top && b.ok(*t.Elem, false)
	case schema.RefList:
		return elem(*t.Elem)
	case schema.RefMap:
		k := resolve(b.idx, *t.Key)
		keyed := k.Kind == schema.RefNamed && (k.ID == schema.TypeString || k.ID == schema.TypeInt || k.ID == schema.TypeUint || k.ID == schema.TypeBool)
		return keyed && elem(*t.Elem)
	case schema.RefNamed:
	default:
		return false
	}
	td := b.idx[t.ID]
	if td == nil {
		return t.ID <= schema.MaxBuiltinType
	}
	if v, ok := b.memo[td.ID]; ok {
		return v
	}
	b.memo[td.ID] = true // a type that reaches itself is as good as its other parts
	good := true
	switch td.Kind {
	case schema.KindStruct:
		for _, fd := range LiveFields(td) {
			good = good && b.ok(fd.Type, true)
		}
	case schema.KindUnion:
		for _, fd := range LiveFields(td) {
			good = good && elem(fd.Type)
		}
	}
	b.memo[td.ID] = good
	return good
}

// messages writes the messages and enums of the carried methods, then of
// the error structs.
func (b *pbuilder) messages() {
	for _, pm := range b.p.Methods {
		for _, fd := range pm.fields {
			b.reach(fd.Type)
		}
		if pm.Wrap != "" {
			b.reach(pm.Input)
		}
		b.reach(pm.Output)
	}
	for i := range b.f.Def.Types {
		if td := &b.f.Def.Types[i]; td.Kind == schema.KindStruct && b.ok(schema.Named(td.ID), false) {
			if _, has := Annotation(td.Annotations, "sparrow.error"); has {
				b.reach(schema.Named(td.ID))
			}
		}
	}
	ids := b.need
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	taken := map[string]bool{}
	for _, id := range ids {
		taken[typeName(b.idx[id])] = true
	}
	for _, pm := range b.p.Methods {
		pm.reqName, pm.respName = pm.Name+"Request", pm.Name+"Response"
		if taken[pm.reqName] {
			pm.reqName = pm.Service + pm.reqName
		}
		if taken[pm.respName] {
			pm.respName = pm.Service + pm.respName
		}
		b.requestMessage(pm)
		b.responseMessage(pm)
	}
	for _, id := range ids {
		b.typeMessage(b.idx[id])
	}
}

func typeName(td *schema.TypeDef) string { return strings.ReplaceAll(td.Name, ".", "_") }

// reach queues the structs, unions and enums a type reaches.
func (b *pbuilder) reach(t schema.TypeRef) {
	switch t.Kind {
	case schema.RefList, schema.RefOptional:
		b.reach(*t.Elem)
	case schema.RefMap:
		b.reach(*t.Key)
		b.reach(*t.Elem)
	case schema.RefNamed:
		td := b.idx[t.ID]
		if td == nil || b.seen[td.ID] {
			return
		}
		b.seen[td.ID] = true
		if td.Kind == schema.KindAlias {
			b.reach(td.Target)
			return
		}
		b.need = append(b.need, td.ID)
		for _, fd := range LiveFields(td) {
			b.reach(fd.Type)
		}
	}
}

const (
	empty     = ".google.protobuf.Empty"
	timestamp = ".google.protobuf.Timestamp"
	anyType   = ".google.protobuf.Any"
)

func (b *pbuilder) use(file string) {
	if !slices.Contains(b.file.Dependency, file) {
		b.file.Dependency = append(b.file.Dependency, file)
	}
}

// addMessage appends a message and returns its index.
func (b *pbuilder) addMessage(m *descriptorpb.DescriptorProto, doc schema.Annotations) int32 {
	b.file.MessageType = append(b.file.MessageType, m)
	i := int32(len(b.file.MessageType) - 1)
	b.doc([]int32{4, i}, doc)
	return i
}

// doc writes a definition's `sparrow.doc` as the comment of the element at
// a path of the descriptor.
func (b *pbuilder) doc(path []int32, a schema.Annotations) {
	if s := Text(a, "sparrow.doc"); s != "" {
		b.docs = append(b.docs, &descriptorpb.SourceCodeInfo_Location{Path: path, Span: []int32{0, 0, 0},
			LeadingComments: proto.String(" " + strings.ReplaceAll(s, "\n", "\n ") + "\n")})
	}
}

// fieldOf writes a struct field of a message, and its comment.
func (b *pbuilder) fieldOf(msg *descriptorpb.DescriptorProto, idx int32, fd *schema.Field) {
	var scalar string
	if r, ok := Annotation(fd.Annotations, "sparrow.proto"); ok {
		if s, _ := r.Text("type"); r.Valid() {
			scalar = s
		}
	}
	b.doc([]int32{4, idx, 2, int32(len(msg.Field))}, fd.Annotations)
	msg.Field = append(msg.Field, b.field(msg, snake(fd.Name), b.p.number(fd), fd.Type, fd.Optional(), scalar))
}

func (b *pbuilder) requestMessage(pm *ProtoMethod) {
	if pm.unit {
		b.use("google/protobuf/empty.proto")
		pm.reqType = empty
		return
	}
	msg := &descriptorpb.DescriptorProto{Name: proto.String(pm.reqName)}
	idx := int32(len(b.file.MessageType))
	if pm.Wrap != "" {
		msg.Field = append(msg.Field, b.field(msg, pm.Wrap, 1, pm.Input, false, ""))
	}
	for _, fd := range pm.fields {
		b.fieldOf(msg, idx, fd)
	}
	b.addMessage(msg, nil)
	pm.reqType = "." + b.p.Package + "." + pm.reqName
}

func (b *pbuilder) responseMessage(pm *ProtoMethod) {
	if pm.Out == "" {
		b.use("google/protobuf/empty.proto")
		pm.respType = empty
		return
	}
	msg := &descriptorpb.DescriptorProto{Name: proto.String(pm.respName)}
	msg.Field = append(msg.Field, b.field(msg, pm.Out, 1, pm.Output, false, ""))
	b.addMessage(msg, nil)
	pm.respType = "." + b.p.Package + "." + pm.respName
}

// reserved lists the numbers a type's `sparrow.proto` reserves.
func reserved(a schema.Annotations) (out []int32) {
	m, _ := decode(a, "sparrow.proto").(cbor.Map)
	v, _ := m.Get("reserved")
	l, _ := v.([]any)
	for _, e := range l {
		if n, ok := e.(uint64); ok && n >= 1 && n <= math.MaxInt32 {
			out = append(out, int32(n))
		}
	}
	return out
}

func (b *pbuilder) typeMessage(td *schema.TypeDef) {
	name := typeName(td)
	if td.Kind == schema.KindEnum {
		b.enum(td, name)
		return
	}
	msg := &descriptorpb.DescriptorProto{Name: proto.String(name)}
	idx := int32(len(b.file.MessageType))
	if td.Kind == schema.KindUnion {
		msg.OneofDecl = []*descriptorpb.OneofDescriptorProto{{Name: proto.String(snake(td.Name))}}
	}
	for i := range td.Fields {
		fd := &td.Fields[i]
		switch {
		case fd.Removed():
			msg.ReservedRange = append(msg.ReservedRange, &descriptorpb.DescriptorProto_ReservedRange{Start: proto.Int32(int32(fd.Tag) + 1), End: proto.Int32(int32(fd.Tag) + 2)})
		case td.Kind == schema.KindUnion:
			b.doc([]int32{4, idx, 2, int32(len(msg.Field))}, fd.Annotations)
			f := b.field(msg, snake(fd.Name), b.p.number(fd), fd.Type, false, "")
			f.OneofIndex = proto.Int32(0)
			msg.Field = append(msg.Field, f)
		default:
			b.fieldOf(msg, idx, fd)
		}
	}
	for _, n := range reserved(td.Annotations) {
		msg.ReservedRange = append(msg.ReservedRange, &descriptorpb.DescriptorProto_ReservedRange{Start: proto.Int32(n), End: proto.Int32(n + 1)})
	}
	b.addMessage(msg, td.Annotations)
	b.types[td.ID] = protoreflect.FullName(b.p.Package + "." + name)
}

func (b *pbuilder) enum(td *schema.TypeDef, name string) {
	prefix := upperSnake(td.Name)
	e := &descriptorpb.EnumDescriptorProto{Name: proto.String(name),
		Value: []*descriptorpb.EnumValueDescriptorProto{{Name: proto.String(prefix + "_UNSPECIFIED"), Number: proto.Int32(0)}}}
	nums := map[uint64]int32{}
	for i, sid := range td.Values {
		sg := b.f.Def.Sigil(sid)
		if sg == nil {
			continue
		}
		n := int32(i + 1)
		if r, ok := Annotation(sg.Annotations, "sparrow.proto"); ok {
			if v, has := r.Uint("number"); has && r.Valid() && v >= 1 && v <= math.MaxInt32 {
				n = int32(v)
			}
		}
		nums[sid] = n
		e.Value = append(e.Value, &descriptorpb.EnumValueDescriptorProto{Name: proto.String(prefix + "_" + upperSnake(lastDot(sg.Name))), Number: proto.Int32(n)})
	}
	for _, n := range reserved(td.Annotations) {
		e.ReservedRange = append(e.ReservedRange, &descriptorpb.EnumDescriptorProto_EnumReservedRange{Start: proto.Int32(n), End: proto.Int32(n)})
	}
	b.file.EnumType = append(b.file.EnumType, e)
	i := int32(len(b.file.EnumType) - 1)
	b.doc([]int32{5, i}, td.Annotations)
	for j, sid := range td.Values {
		if sg := b.f.Def.Sigil(sid); sg != nil {
			b.doc([]int32{5, i, 2, int32(j + 1)}, sg.Annotations)
		}
	}
	b.p.enums[td.ID] = nums
	b.types[td.ID] = protoreflect.FullName(b.p.Package + "." + name)
}

// field writes a field of a type: a list as a repeated field, a map as a
// field of an entry message nested in msg, an optional one with presence.
func (b *pbuilder) field(msg *descriptorpb.DescriptorProto, name string, num int32, t schema.TypeRef, optional bool, scalar string) *descriptorpb.FieldDescriptorProto {
	t = resolve(b.idx, t)
	if t.Kind == schema.RefOptional {
		optional, t = true, resolve(b.idx, *t.Elem)
	}
	fd := &descriptorpb.FieldDescriptorProto{Name: proto.String(name), Number: proto.Int32(num), Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()}
	switch t.Kind {
	case schema.RefList:
		fd.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
		b.typeOf(fd, *t.Elem, scalar)
	case schema.RefMap:
		entry := upperCamel(name) + "Entry"
		k, v := &descriptorpb.FieldDescriptorProto{Name: proto.String("key"), Number: proto.Int32(1), Label: fd.Label}, &descriptorpb.FieldDescriptorProto{Name: proto.String("value"), Number: proto.Int32(2), Label: fd.Label}
		b.typeOf(k, *t.Key, "")
		b.typeOf(v, *t.Elem, "")
		msg.NestedType = append(msg.NestedType, &descriptorpb.DescriptorProto{Name: proto.String(entry), Field: []*descriptorpb.FieldDescriptorProto{k, v},
			Options: &descriptorpb.MessageOptions{MapEntry: proto.Bool(true)}})
		fd.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
		fd.Type, fd.TypeName = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum(), proto.String("."+b.p.Package+"."+msg.GetName()+"."+entry)
	default:
		b.typeOf(fd, t, scalar)
		if optional && fd.GetType() != descriptorpb.FieldDescriptorProto_TYPE_MESSAGE {
			fd.Proto3Optional = proto.Bool(true)
			fd.OneofIndex = proto.Int32(int32(len(msg.OneofDecl)))
			msg.OneofDecl = append(msg.OneofDecl, &descriptorpb.OneofDescriptorProto{Name: proto.String("_" + name)})
		}
	}
	return fd
}

// typeOf sets the protobuf type of a field from a single value's type
// (sparrow.bridges.grpc.messages.scalars).
func (b *pbuilder) typeOf(fd *descriptorpb.FieldDescriptorProto, t schema.TypeRef, scalar string) {
	t = resolve(b.idx, t)
	k := descriptorpb.FieldDescriptorProto_TYPE_MESSAGE
	msg := func(name, file string) {
		fd.TypeName = proto.String(name)
		if file != "" {
			b.use(file)
		}
	}
	switch t.ID {
	case schema.TypeUnit:
		msg(empty, "google/protobuf/empty.proto")
	case schema.TypeBool:
		k = descriptorpb.FieldDescriptorProto_TYPE_BOOL
	case schema.TypeInt:
		k = descriptorpb.FieldDescriptorProto_TYPE_INT64
		if o, ok := intKinds[scalar]; ok {
			k = o
		}
	case schema.TypeUint:
		k = descriptorpb.FieldDescriptorProto_TYPE_UINT64
		if o, ok := uintKinds[scalar]; ok {
			k = o
		}
	case schema.TypeFloat32:
		k = descriptorpb.FieldDescriptorProto_TYPE_FLOAT
	case schema.TypeFloat64:
		k = descriptorpb.FieldDescriptorProto_TYPE_DOUBLE
	case schema.TypeString, schema.TypeUUID, schema.TypeSymbol:
		k = descriptorpb.FieldDescriptorProto_TYPE_STRING
	case schema.TypeBytes:
		k = descriptorpb.FieldDescriptorProto_TYPE_BYTES
	case schema.TypeTimestamp:
		msg(timestamp, "google/protobuf/timestamp.proto")
	case schema.TypeDynamic:
		msg(anyType, "google/protobuf/any.proto")
	default:
		td := b.idx[t.ID]
		if td != nil && td.Kind == schema.KindEnum {
			k = descriptorpb.FieldDescriptorProto_TYPE_ENUM
		}
		if td != nil {
			fd.TypeName = proto.String("." + b.p.Package + "." + typeName(td))
		}
	}
	fd.Type = k.Enum()
}

func (b *pbuilder) services() {
	var index []string
	for _, pm := range b.p.Methods {
		i := slices.Index(index, pm.Service)
		if i < 0 {
			index = append(index, pm.Service)
			b.file.Service = append(b.file.Service, &descriptorpb.ServiceDescriptorProto{Name: proto.String(pm.Service)})
			i = len(index) - 1
			b.doc([]int32{6, int32(i)}, pm.Method.Service.Annotations)
		}
		sv := b.file.Service[i]
		mp := &descriptorpb.MethodDescriptorProto{Name: proto.String(pm.Name), InputType: proto.String(pm.reqType), OutputType: proto.String(pm.respType)}
		mp.ClientStreaming = proto.Bool(pm.Shape == ClientStream || pm.Shape == BidiStream)
		mp.ServerStreaming = proto.Bool(pm.Shape == ServerStream || pm.Shape == BidiStream)
		switch {
		case pm.NoSideEffects:
			mp.Options = &descriptorpb.MethodOptions{IdempotencyLevel: descriptorpb.MethodOptions_NO_SIDE_EFFECTS.Enum()}
		case pm.Idempotent:
			mp.Options = &descriptorpb.MethodOptions{IdempotencyLevel: descriptorpb.MethodOptions_IDEMPOTENT.Enum()}
		}
		b.doc([]int32{6, int32(i), 2, int32(len(sv.Method))}, pm.Def.Annotations)
		sv.Method = append(sv.Method, mp)
	}
}

// resolve finds the descriptors the built file holds.
func (b *pbuilder) resolve() {
	p := b.p
	for id, name := range b.types {
		if d := p.File.Messages().ByName(name.Name()); d != nil {
			p.msgs[id], p.typeOf[d.FullName()] = d, id
		}
	}
	empt := (&emptypb.Empty{}).ProtoReflect().Descriptor()
	pick := func(typeName string) protoreflect.MessageDescriptor {
		if typeName == empty {
			return empt
		}
		return p.File.Messages().ByName(protoreflect.Name(strings.TrimPrefix(typeName, "."+p.Package+".")))
	}
	for _, pm := range p.Methods {
		pm.Req, pm.Resp = pick(pm.reqType), pick(pm.respType)
		pm.Desc = p.File.Services().ByName(protoreflect.Name(pm.Service)).Methods().ByName(protoreflect.Name(pm.Name))
	}
}
