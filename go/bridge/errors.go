package bridge

import (
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// Status is how an Error is answered over a protocol
// (sparrow.bridges.errors).
type Status struct {
	// HTTP is the error status.
	HTTP int
	// Name is the status name: a core code's name in snake case, or the
	// facet's sigil's name.
	Name string
	// ID is the error's id from its ErrorInfo, or else the sigil's or the
	// struct's name; empty for a core code with no details.
	ID string
}

// coreHTTP is the HTTP status of each core code, Connect's for gRPC's
// codes (sparrow.bridges.errors).
var coreHTTP = map[status.Code]int{
	status.Cancelled: 499, status.Unknown: 500, status.Internal: 500, status.DataLoss: 500,
	status.InvalidArgument: 400, status.OutOfRange: 400, status.FailedPrecondition: 400,
	status.DeadlineExceeded: 504, status.NotFound: 404, status.AlreadyExists: 409, status.Aborted: 409,
	status.PermissionDenied: 403, status.ResourceExhausted: 429, status.Unimplemented: 501,
	status.Unavailable: 503, status.Unauthenticated: 401, status.ProtocolError: 400,
	status.SchemaMismatch: 400, status.UnsupportedVersion: 400, status.NotReady: 503,
	status.GoingAway: 503, status.MessageTooLarge: 413,
}

// CoreHTTP returns the HTTP status a core code is answered with when no
// annotation says otherwise; 500 for any other code.
func CoreHTTP(c status.Code) int {
	if s, ok := coreHTTP[c]; ok {
		return s
	}
	return 500
}

// Status maps an Error of the facet: its code, and the type of its details,
// 0 for none (sparrow.bridges.errors.error_status). The status is the
// `sparrow.error` of the code's sigil, or, for a core code, of the struct of
// the details; failing that the core code's own, or 500 for a sigil.
func (f *Facet) Status(code status.Code, detailsType uint64) Status {
	if code.IsCore() {
		s := Status{HTTP: CoreHTTP(code), Name: code.String()}
		if td := f.Def.Type(detailsType); td != nil {
			if n, id, ok := errorInfo(td.Annotations); ok {
				s.HTTP, s.ID = n, coalesce(id, td.Name)
			}
		}
		return s
	}
	sg := f.Def.Sigil(uint64(code))
	if sg == nil {
		return Status{HTTP: 500, Name: code.String()}
	}
	s := Status{HTTP: 500, Name: sg.Name, ID: sg.Name}
	if n, id, ok := errorInfo(sg.Annotations); ok {
		s.HTTP, s.ID = n, coalesce(id, sg.Name)
	}
	return s
}

// errorInfo reads a well-formed `sparrow.error` annotation: its status and
// its id, which may be empty.
func errorInfo(a schema.Annotations) (int, string, bool) {
	r, ok := Annotation(a, "sparrow.error")
	if !ok {
		return 0, "", false
	}
	r.Need("status")
	n, _ := r.Uint("status")
	id, _ := r.Text("id")
	if !r.Valid() || n < 100 || n > 599 {
		return 0, "", false
	}
	return int(n), id, true
}

func coalesce(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// DecodeDetails reads the details of an Error, a dynamic value of one of the
// facet's types; ok is false where it has none or the value doesn't read.
func DecodeDetails(f *schema.Facet, raw []byte) (d value.Dynamic, ok bool) {
	c, err := value.New(f)
	if err != nil {
		return d, false
	}
	v, err := c.Decode(schema.Named(schema.TypeDynamic), raw)
	d, ok = v.(value.Dynamic)
	return d, err == nil && ok
}

// The gRPC codes (sparrow.bridges.errors.hosted_grpc_code), by number.
var grpcNames = [...]string{"OK", "CANCELLED", "UNKNOWN", "INVALID_ARGUMENT", "DEADLINE_EXCEEDED", "NOT_FOUND", "ALREADY_EXISTS",
	"PERMISSION_DENIED", "RESOURCE_EXHAUSTED", "FAILED_PRECONDITION", "ABORTED", "OUT_OF_RANGE", "UNIMPLEMENTED", "INTERNAL",
	"UNAVAILABLE", "DATA_LOSS", "UNAUTHENTICATED"}

// GRPCName returns the name of a gRPC code.
func GRPCName(c uint32) string {
	if int(c) < len(grpcNames) {
		return grpcNames[c]
	}
	return "UNKNOWN"
}

func grpcByName(name string) (uint32, bool) {
	for i, n := range grpcNames {
		if n == name && i > 0 {
			return uint32(i), true
		}
	}
	return 0, false
}

// coreGRPC is the gRPC code of each core code.
var coreGRPC = map[status.Code]uint32{
	status.Cancelled: 1, status.Unknown: 2, status.InvalidArgument: 3, status.DeadlineExceeded: 4, status.NotFound: 5,
	status.AlreadyExists: 6, status.PermissionDenied: 7, status.ResourceExhausted: 8, status.FailedPrecondition: 9,
	status.Aborted: 10, status.OutOfRange: 11, status.Unimplemented: 12, status.Internal: 13, status.Unavailable: 14,
	status.DataLoss: 15, status.Unauthenticated: 16, status.ProtocolError: 13, status.SchemaMismatch: 9,
	status.UnsupportedVersion: 12, status.NotReady: 14, status.GoingAway: 14, status.MessageTooLarge: 8,
}

// httpGRPC is the gRPC code an error status derives.
func httpGRPC(st int) uint32 {
	switch {
	case st == 400:
		return 3
	case st == 401:
		return 16
	case st == 403:
		return 7
	case st == 404:
		return 5
	case st == 409:
		return 6
	case st == 429:
		return 8
	case st == 499:
		return 1
	case st == 501:
		return 12
	case st == 503:
		return 14
	case st == 504:
		return 4
	case st >= 400 && st <= 499:
		return 9
	case st >= 500 && st <= 599:
		return 13
	}
	return 2
}

// GRPCCode returns the code an Error is answered with over gRPC, gRPC-Web
// and Connect: the `code` of the `sparrow.proto` of its sigil or of the
// struct of its details, or else, for a core code, the table's, and for a
// sigil the code its error status derives
// (sparrow.bridges.errors.hosted_grpc_code). f may be nil.
func (f *Facet) GRPCCode(code status.Code, detailsType uint64) uint32 {
	if f != nil {
		var a schema.Annotations
		if code.IsCore() {
			if td := f.Def.Type(detailsType); td != nil {
				a = td.Annotations
			}
		} else if sg := f.Def.Sigil(uint64(code)); sg != nil {
			a = sg.Annotations
		}
		if r, ok := Annotation(a, "sparrow.proto"); ok {
			name, _ := r.Text("code")
			if c, known := grpcByName(name); known && r.Valid() {
				return c
			}
		}
	}
	if c, ok := coreGRPC[code]; ok {
		return c
	}
	if f == nil || code.IsCore() {
		return 2
	}
	return httpGRPC(f.Status(code, 0).HTTP)
}

// Via is the protocol a failure is read back from.
type Via uint8

// The protocols a client bridge reads failures from.
const (
	ViaHTTP Via = iota
	ViaJSONRPC
	ViaGRPC
)

// FromFailure reads a failure back as an Error of the facet
// (sparrow.bridges.errors.inverse): name is the status name or the error id
// its answer names, empty where it names none, and num the protocol's own
// code, the HTTP status, the JSON-RPC code or the gRPC code. It returns the
// code and the ID of the type its details have, 0 where there is none.
func (f *Facet) FromFailure(m *Method, via Via, name string, num int) (status.Code, uint64) {
	var code status.Code
	var details uint64
	known := false
	if c, ok := status.ByName(name); ok && c.IsCore() {
		code, known = c, true
	} else if sg := f.errorSigil(name); sg != nil {
		code, known = status.Code(sg.ID), true
	} else if td := f.errorStruct(name); td != nil {
		details = td.ID
	}
	if !known {
		code = f.fromNumber(m, via, num)
	}
	if details == 0 {
		details = f.detailsStruct(code)
	}
	return code, details
}

// errorSigil finds an error sigil by name.
func (f *Facet) errorSigil(name string) *schema.Sigil {
	for i := range f.Def.Sigils {
		if sg := &f.Def.Sigils[i]; sg.Kind == schema.SigilError && sg.Name == name {
			return sg
		}
	}
	return nil
}

// errorStruct finds the struct whose `sparrow.error` id, or else name, is id.
func (f *Facet) errorStruct(id string) *schema.TypeDef {
	for i := range f.Def.Types {
		td := &f.Def.Types[i]
		if _, i2, ok := errorInfo(td.Annotations); ok && td.Kind == schema.KindStruct && coalesce(i2, td.Name) == id {
			return td
		}
	}
	return nil
}

// detailsStruct is the type of the details of an error: its sigil's struct,
// or, for a core code, the one error struct whose status is the code's.
func (f *Facet) detailsStruct(code status.Code) uint64 {
	if !code.IsCore() {
		sg := f.Def.Sigil(uint64(code))
		if sg == nil {
			return 0
		}
		id := sg.Name
		if _, i, ok := errorInfo(sg.Annotations); ok && i != "" {
			id = i
		}
		if td := f.errorStruct(id); td != nil {
			return td.ID
		}
		return 0
	}
	var hit uint64
	n := 0
	for i := range f.Def.Types {
		td := &f.Def.Types[i]
		if st, _, ok := errorInfo(td.Annotations); ok && td.Kind == schema.KindStruct && st == CoreHTTP(code) {
			hit, n = td.ID, n+1
		}
	}
	if n == 1 {
		return hit
	}
	return 0
}

// fromNumber reads the code of a failure that names no status
// (sparrow.bridges.errors.inverse.status_from_code).
func (f *Facet) fromNumber(m *Method, via Via, num int) status.Code {
	var hit status.Code
	n := 0
	for _, id := range m.Def.Errors {
		c := status.Code(id)
		got := f.Status(c, 0).HTTP
		switch via {
		case ViaJSONRPC:
			got = f.RPCCode(c, 0)
		case ViaGRPC:
			got = int(f.GRPCCode(c, 0))
		}
		if got == num {
			hit, n = c, n+1
		}
	}
	if n == 1 {
		return hit
	}
	switch via {
	case ViaGRPC:
		for c, g := range coreGRPC {
			if int(g) == num && c != status.ProtocolError && c != status.SchemaMismatch && c != status.UnsupportedVersion &&
				c != status.NotReady && c != status.GoingAway && c != status.MessageTooLarge {
				return c
			}
		}
		return status.Unknown
	case ViaJSONRPC:
		switch {
		case num == RPCMethodNotFound:
			return status.Unimplemented
		case num <= -32000 && num >= -32099:
			num = 400 + (-32000 - num)
		default:
			return status.Internal
		}
	}
	return coreFromHTTP(num)
}

// coreFromHTTP is the core code an error status derives.
func coreFromHTTP(st int) status.Code {
	for _, c := range []status.Code{status.InvalidArgument, status.Unauthenticated, status.PermissionDenied, status.NotFound,
		status.AlreadyExists, status.MessageTooLarge, status.ResourceExhausted, status.Cancelled, status.Internal,
		status.Unimplemented, status.Unavailable, status.DeadlineExceeded} {
		if CoreHTTP(c) == st {
			return c
		}
	}
	switch {
	case st >= 400 && st <= 499:
		return status.FailedPrecondition
	case st >= 500 && st <= 599:
		return status.Internal
	}
	return status.Unknown
}
