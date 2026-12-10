package bridge

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/anypb"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
)

// Values of a method's messages and Sparrow values, both ways: a request
// or a response as a dynamic protobuf message of the mapping's descriptors,
// and the input fields a method sends as metadata as text.

// EncodeRequest writes a call's input as its request message and the
// metadata its fields travel in. For a stream, in is one item.
func (p *Proto) EncodeRequest(m *ProtoMethod, in any) (*dynamicpb.Message, map[string]string, error) {
	msg, md := dynamicpb.NewMessage(m.Req), map[string]string{}
	switch {
	case m.unit:
	case m.Wrap != "":
		return msg, md, p.setField(msg, m.Req.Fields().ByNumber(1), m.Input, false, in)
	default:
		s, _ := in.(value.Struct)
		jn := value.NewJSON(p.f.Def, "")
		for _, mt := range m.Meta {
			if v, ok := s[mt.Field.Tag]; ok {
				j := jn.Write(mt.Field.Type, v)
				if str, isStr := j.(string); isStr {
					md[mt.Name] = str
				} else if b, err := json.Marshal(j); err == nil {
					md[mt.Name] = string(b)
				}
			}
		}
		for _, f := range m.fields {
			if v, ok := s[f.Tag]; ok {
				if err := p.setField(msg, m.Req.Fields().ByNumber(protoreflect.FieldNumber(p.number(f))), f.Type, f.Optional(), v); err != nil {
					return nil, nil, fmt.Errorf("%s: %w", f.Name, err)
				}
			}
		}
	}
	return msg, md, nil
}

// DecodeRequest reads a request message and its metadata as the call's
// input (sparrow.bridges.grpc.host.grpc_calls).
func (p *Proto) DecodeRequest(m *ProtoMethod, msg protoreflect.Message, meta func(name string) string) (any, error) {
	switch {
	case m.unit:
		return nil, nil
	case m.Wrap != "":
		v, _, err := p.getField(msg, m.Req.Fields().ByNumber(1), m.Input, false)
		return v, err
	}
	s := value.Struct{}
	for _, f := range m.fields {
		v, ok, err := p.getField(msg, m.Req.Fields().ByNumber(protoreflect.FieldNumber(p.number(f))), f.Type, f.Optional())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		if ok {
			s[f.Tag] = v
		}
	}
	jn := value.NewJSON(p.f.Def, "")
	for _, mt := range m.Meta {
		text := meta(mt.Name)
		if text == "" {
			continue
		}
		var j any = text
		if str, _, _ := textual(p.f.idx, mt.Field.Type); !str {
			var err error
			if j, err = DecodeJSON([]byte(text)); err != nil {
				return nil, fmt.Errorf("metadata %s: %w", mt.Name, err)
			}
		}
		v, err := jn.Read(mt.Field.Type, j)
		if err != nil {
			return nil, fmt.Errorf("metadata %s: %w", mt.Name, err)
		}
		s[mt.Field.Tag] = v
	}
	return s, nil
}

// EncodeResponse writes a call's output, or one item of its stream, as the
// response message.
func (p *Proto) EncodeResponse(m *ProtoMethod, out any) (*dynamicpb.Message, error) {
	msg := dynamicpb.NewMessage(m.Resp)
	if m.Out == "" {
		return msg, nil
	}
	return msg, p.setField(msg, m.Resp.Fields().ByNumber(1), m.Output, false, out)
}

// DecodeResponse reads a response message as the call's output.
func (p *Proto) DecodeResponse(m *ProtoMethod, msg protoreflect.Message) (any, error) {
	if m.Out == "" {
		return nil, nil
	}
	v, _, err := p.getField(msg, m.Resp.Fields().ByNumber(1), m.Output, false)
	return v, err
}

// EncodeDetails writes the details of an error, a value of one of the
// facet's types, as the message of that type, which goes in an Any.
func (p *Proto) EncodeDetails(d value.Dynamic) (*dynamicpb.Message, error) {
	md := p.msgs[d.Type]
	if md == nil {
		return nil, fmt.Errorf("type %d has no protobuf form", d.Type)
	}
	msg := dynamicpb.NewMessage(md)
	return msg, p.fill(msg, p.f.idx[d.Type], d.Value)
}

// DecodeDetails reads a message of a type of the facet, named by its full
// name, as an error's details.
func (p *Proto) DecodeDetails(name protoreflect.FullName, b []byte) (value.Dynamic, bool) {
	id, ok := p.typeOf[name]
	if !ok {
		return value.Dynamic{}, false
	}
	msg := dynamicpb.NewMessage(p.msgs[id])
	if proto.Unmarshal(b, msg) != nil {
		return value.Dynamic{}, false
	}
	v, err := p.read(msg, p.f.idx[id])
	return value.Dynamic{Type: id, Value: v}, err == nil
}

// DetailsType returns the ID of the type a message full name is, or 0.
func (p *Proto) DetailsType(name protoreflect.FullName) uint64 { return p.typeOf[name] }

func (p *Proto) setField(m *dynamicpb.Message, fd protoreflect.FieldDescriptor, t schema.TypeRef, optional bool, v any) error {
	t = resolve(p.f.idx, t)
	if t.Kind == schema.RefOptional {
		optional, t = true, resolve(p.f.idx, *t.Elem)
	}
	if v == nil && optional {
		return nil
	}
	switch {
	case fd.IsMap():
		entries, _ := v.(cbor.Map)
		out := m.Mutable(fd).Map()
		for _, e := range entries {
			k, err := p.single(fd.MapKey(), *t.Key, e.Key)
			if err != nil {
				return err
			}
			x, err := p.single(fd.MapValue(), *t.Elem, e.Value)
			if err != nil {
				return err
			}
			out.Set(k.MapKey(), x)
		}
	case fd.IsList():
		l, _ := v.([]any)
		out := m.Mutable(fd).List()
		for _, e := range l {
			x, err := p.single(fd, *t.Elem, e)
			if err != nil {
				return err
			}
			out.Append(x)
		}
	default:
		x, err := p.single(fd, t, v)
		if err != nil {
			return err
		}
		m.Set(fd, x)
	}
	return nil
}

func asInt(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case uint64:
		return int64(n), n <= math.MaxInt64
	}
	return 0, false
}

func asUint(v any) (uint64, bool) {
	switch n := v.(type) {
	case uint64:
		return n, true
	case int64:
		return uint64(n), n >= 0
	}
	return 0, false
}

func timeValue(v any) (time.Time, bool) {
	switch t := v.(type) {
	case cbor.Time:
		return t.Time(), true
	case time.Time:
		return t, true
	}
	return time.Time{}, false
}

// single writes one value of a type as a field's value (sparrow.bridges.grpc.messages.scalars).
func (p *Proto) single(fd protoreflect.FieldDescriptor, t schema.TypeRef, v any) (protoreflect.Value, error) {
	t = resolve(p.f.idx, t)
	bad := func() (protoreflect.Value, error) {
		return protoreflect.Value{}, fmt.Errorf("want a value of type %d, not %T", t.ID, v)
	}
	switch t.ID {
	case schema.TypeUnit:
		return protoreflect.ValueOfMessage(dynamicpb.NewMessage(fd.Message())), nil
	case schema.TypeBool:
		if b, ok := v.(bool); ok {
			return protoreflect.ValueOfBool(b), nil
		}
	case schema.TypeInt, schema.TypeUint:
		return intValue(fd.Kind(), v)
	case schema.TypeFloat32, schema.TypeFloat64:
		if f, ok := v.(float64); ok {
			if fd.Kind() == protoreflect.FloatKind {
				return protoreflect.ValueOfFloat32(float32(f)), nil
			}
			return protoreflect.ValueOfFloat64(f), nil
		}
	case schema.TypeString:
		if s, ok := v.(string); ok {
			return protoreflect.ValueOfString(s), nil
		}
	case schema.TypeBytes:
		if b, ok := v.([]byte); ok {
			return protoreflect.ValueOfBytes(b), nil
		}
	case schema.TypeUUID, schema.TypeSymbol:
		if s, ok := value.NewJSON(p.f.Def, "").Write(t, v).(string); ok {
			return protoreflect.ValueOfString(s), nil
		}
	case schema.TypeTimestamp:
		tm, ok := timeValue(v)
		if !ok {
			return bad()
		}
		msg := dynamicpb.NewMessage(fd.Message())
		msg.Set(fd.Message().Fields().ByName("seconds"), protoreflect.ValueOfInt64(tm.Unix()))
		msg.Set(fd.Message().Fields().ByName("nanos"), protoreflect.ValueOfInt32(int32(tm.Nanosecond())))
		return protoreflect.ValueOfMessage(msg), nil
	case schema.TypeDynamic:
		d, ok := v.(value.Dynamic)
		if !ok {
			return bad()
		}
		inner, err := p.EncodeDetails(d)
		if err != nil {
			return protoreflect.Value{}, err
		}
		b, err := proto.Marshal(inner)
		if err != nil {
			return protoreflect.Value{}, err
		}
		msg := dynamicpb.NewMessage(fd.Message())
		msg.Set(fd.Message().Fields().ByName("type_url"), protoreflect.ValueOfString("type.googleapis.com/"+string(inner.ProtoReflect().Descriptor().FullName())))
		msg.Set(fd.Message().Fields().ByName("value"), protoreflect.ValueOfBytes(b))
		return protoreflect.ValueOfMessage(msg), nil
	default:
		td := p.f.idx[t.ID]
		if td == nil {
			return bad()
		}
		if td.Kind == schema.KindEnum {
			sigil, _ := v.(uint64)
			if n, ok := p.enums[td.ID][sigil]; ok {
				return protoreflect.ValueOfEnum(protoreflect.EnumNumber(n)), nil
			}
			return bad()
		}
		msg := dynamicpb.NewMessage(fd.Message())
		return protoreflect.ValueOfMessage(msg), p.fill(msg, td, v)
	}
	return bad()
}

func intValue(k protoreflect.Kind, v any) (protoreflect.Value, error) {
	switch k {
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		if n, ok := asInt(v); ok && n >= math.MinInt32 && n <= math.MaxInt32 {
			return protoreflect.ValueOfInt32(int32(n)), nil
		}
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		if n, ok := asInt(v); ok {
			return protoreflect.ValueOfInt64(n), nil
		}
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		if n, ok := asUint(v); ok && n <= math.MaxUint32 {
			return protoreflect.ValueOfUint32(uint32(n)), nil
		}
	default:
		if n, ok := asUint(v); ok {
			return protoreflect.ValueOfUint64(n), nil
		}
	}
	return protoreflect.Value{}, fmt.Errorf("%v does not fit a protobuf %s", v, k)
}

// fill writes a struct or a union into its message.
func (p *Proto) fill(msg *dynamicpb.Message, td *schema.TypeDef, v any) error {
	d := msg.Descriptor()
	switch x := v.(type) {
	case value.Struct:
		for _, f := range LiveFields(td) {
			if fv, ok := x[f.Tag]; ok {
				if err := p.setField(msg, d.Fields().ByNumber(protoreflect.FieldNumber(p.number(f))), f.Type, f.Optional(), fv); err != nil {
					return fmt.Errorf("%s: %w", f.Name, err)
				}
			}
		}
		return nil
	case value.Union:
		if f := td.Field(x.Tag); f != nil && !f.Removed() {
			return p.setField(msg, d.Fields().ByNumber(protoreflect.FieldNumber(p.number(f))), f.Type, false, x.Value)
		}
		return fmt.Errorf("%s has no variant %d", td.Name, x.Tag)
	}
	return fmt.Errorf("want a %s, not %T", td.Name, v)
}

// getField reads a field as a value of a type; ok is false for an optional
// field that is absent.
func (p *Proto) getField(m protoreflect.Message, fd protoreflect.FieldDescriptor, t schema.TypeRef, optional bool) (v any, ok bool, err error) {
	t = resolve(p.f.idx, t)
	if t.Kind == schema.RefOptional {
		optional, t = true, resolve(p.f.idx, *t.Elem)
	}
	switch {
	case fd.IsMap():
		mp := m.Get(fd).Map()
		if optional && mp.Len() == 0 {
			return nil, false, nil
		}
		var entries cbor.Map
		var rerr error
		mp.Range(func(k protoreflect.MapKey, x protoreflect.Value) bool {
			var kv, xv any
			if kv, rerr = p.fromPB(fd.MapKey(), *t.Key, k.Value()); rerr == nil {
				xv, rerr = p.fromPB(fd.MapValue(), *t.Elem, x)
			}
			entries = append(entries, cbor.Pair{Key: kv, Value: xv})
			return rerr == nil
		})
		sort.Slice(entries, func(i, j int) bool { return fmt.Sprint(entries[i].Key) < fmt.Sprint(entries[j].Key) })
		return entries, true, rerr
	case fd.IsList():
		l := m.Get(fd).List()
		if optional && l.Len() == 0 {
			return nil, false, nil
		}
		out := make([]any, l.Len())
		for i := range out {
			if out[i], err = p.fromPB(fd, *t.Elem, l.Get(i)); err != nil {
				return nil, false, err
			}
		}
		return out, true, nil
	}
	if optional && !m.Has(fd) {
		return nil, false, nil
	}
	v, err = p.fromPB(fd, t, m.Get(fd))
	return v, err == nil, err
}

// fromPB reads one field value as a value of a type.
func (p *Proto) fromPB(fd protoreflect.FieldDescriptor, t schema.TypeRef, val protoreflect.Value) (any, error) {
	t = resolve(p.f.idx, t)
	switch t.ID {
	case schema.TypeUnit:
		return nil, nil
	case schema.TypeBool:
		return val.Bool(), nil
	case schema.TypeInt:
		return val.Int(), nil
	case schema.TypeUint:
		return val.Uint(), nil
	case schema.TypeFloat32, schema.TypeFloat64:
		return val.Float(), nil
	case schema.TypeString:
		return val.String(), nil
	case schema.TypeBytes:
		return append([]byte{}, val.Bytes()...), nil
	case schema.TypeUUID, schema.TypeSymbol:
		return value.NewJSON(p.f.Def, "").Read(t, val.String())
	case schema.TypeTimestamp:
		m, d := val.Message(), val.Message().Descriptor()
		return cbor.FromTime(time.Unix(m.Get(d.Fields().ByName("seconds")).Int(), m.Get(d.Fields().ByName("nanos")).Int()).UTC()), nil
	case schema.TypeDynamic:
		m, d := val.Message(), val.Message().Descriptor()
		url := m.Get(d.Fields().ByName("type_url")).String()
		dv, ok := p.DecodeDetails(protoreflect.FullName(url[strings.LastIndexByte(url, '/')+1:]), m.Get(d.Fields().ByName("value")).Bytes())
		if !ok {
			return nil, fmt.Errorf("an Any of type %q that the facet has no message for", url)
		}
		return dv, nil
	}
	td := p.f.idx[t.ID]
	if td == nil {
		return nil, fmt.Errorf("type %d is not a type of the facet", t.ID)
	}
	if td.Kind == schema.KindEnum {
		for sigil, n := range p.enums[td.ID] {
			if protoreflect.EnumNumber(n) == val.Enum() {
				return sigil, nil
			}
		}
		return nil, fmt.Errorf("%d is no value of %s", val.Enum(), td.Name)
	}
	return p.read(val.Message(), td)
}

// read reads a message as a struct or a union.
func (p *Proto) read(m protoreflect.Message, td *schema.TypeDef) (any, error) {
	d := m.Descriptor()
	if td.Kind == schema.KindUnion {
		if of := d.Oneofs().Get(0); m.WhichOneof(of) != nil {
			fd := m.WhichOneof(of)
			for _, f := range LiveFields(td) {
				if p.number(f) == int32(fd.Number()) {
					v, err := p.fromPB(fd, f.Type, m.Get(fd))
					return value.Union{Tag: f.Tag, Value: v}, err
				}
			}
		}
		return nil, fmt.Errorf("no variant of %s is set", td.Name)
	}
	s := value.Struct{}
	for _, f := range LiveFields(td) {
		v, ok, err := p.getField(m, d.Fields().ByNumber(protoreflect.FieldNumber(p.number(f))), f.Type, f.Optional())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		if ok {
			s[f.Tag] = v
		}
	}
	return s, nil
}

// errorInfoURL is the type URL of google.rpc.ErrorInfo, whose message is
// written and read by hand: its reason and its domain are all that are used.
const errorInfoURL = "type.googleapis.com/google.rpc.ErrorInfo"

// ErrorInfo is the google.rpc.ErrorInfo that names an error's status as
// its reason and its facet's package as its domain.
func ErrorInfo(reason, domain string) *anypb.Any {
	b := protowire.AppendString(protowire.AppendTag(nil, 1, protowire.BytesType), reason)
	b = protowire.AppendString(protowire.AppendTag(b, 2, protowire.BytesType), domain)
	return &anypb.Any{TypeUrl: errorInfoURL, Value: b}
}

// ReadErrorInfo reads the reason of a google.rpc.ErrorInfo; the type is its
// full name, as an error detail has it.
func ReadErrorInfo(typ string, b []byte) (reason string, ok bool) {
	if typ != "google.rpc.ErrorInfo" {
		return "", false
	}
	for len(b) > 0 {
		num, wt, n := protowire.ConsumeTag(b)
		if n < 0 {
			return "", false
		}
		b = b[n:]
		if num == 1 && wt == protowire.BytesType {
			v, n := protowire.ConsumeString(b)
			if n < 0 {
				return "", false
			}
			return v, true
		}
		if n = protowire.ConsumeFieldValue(num, wt, b); n < 0 {
			return "", false
		}
		b = b[n:]
	}
	return "", true
}
