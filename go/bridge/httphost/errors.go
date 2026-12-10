package httphost

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// refusal is an answer the bridge gives before a call, whose HTTP status is
// not the one its code has: a content type or a verb no route takes.
type refusal struct {
	http  int
	code  status.Code
	msg   string
	allow string
}

func (e *refusal) Error() string { return e.msg }

// refuse is an Error of a core code, answered with its status.
func refuse(code status.Code, format string, a ...any) error {
	return &session.Error{Code: code, Message: fmt.Sprintf(format, a...)}
}

// fail answers an error as application/problem+json
// (sparrow.bridges.http.host.problems). t is the call it ended, nil before
// the facet is known.
func fail(w http.ResponseWriter, t *target, err error) {
	st, p := problem(t, err)
	var ref *refusal
	if errors.As(err, &ref) && ref.allow != "" {
		w.Header().Set("Allow", ref.allow)
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(st)
	_ = json.NewEncoder(w).Encode(p)
}

// problem returns the HTTP status of an error and its problem object
// (sparrow.bridges.errors.hosted_status).
func problem(t *target, err error) (int, map[string]any) {
	var ref *refusal
	if errors.As(err, &ref) {
		return ref.http, problemBody(ref.http, ref.code.String(), ref.msg, nil)
	}
	code := session.Code(err)
	if code == status.OK {
		code = status.Unknown
	}
	msg := err.Error()
	var details any
	var detailsType uint64
	var se *session.Error
	if errors.As(err, &se) {
		msg = se.Message
		if t != nil && se.Details != nil {
			details, detailsType = writeDetails(t, se.Details)
		}
	}
	st := bridge.Status{HTTP: bridge.CoreHTTP(code), Name: code.String()}
	if t != nil {
		st = t.bf.Status(code, detailsType)
	}
	return st.HTTP, problemBody(st.HTTP, st.Name, msg, details)
}

func problemBody(st int, name, detail string, details any) map[string]any {
	title := http.StatusText(st)
	if st == 499 {
		title = "Client Closed Request"
	}
	p := map[string]any{"type": "about:blank", "status": st, "title": title, "detail": detail, "code": name}
	if details != nil {
		p["details"] = details
	}
	return p
}

// writeDetails writes an error's details, a dynamic value, in the JSON form,
// with the ID of its type. A value that doesn't read is no details.
func writeDetails(t *target, raw []byte) (any, uint64) {
	c, err := value.New(t.f)
	if err != nil {
		return nil, 0
	}
	dyn := schema.Named(schema.TypeDynamic)
	v, err := c.Decode(dyn, raw)
	d, ok := v.(value.Dynamic)
	if err != nil || !ok {
		return nil, 0
	}
	return value.NewJSON(t.f, value.HTTPAnnotation).Write(dyn, d), d.Type
}
