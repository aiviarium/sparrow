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
