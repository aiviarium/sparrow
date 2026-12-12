package filesiface

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"sort"
	"time"

	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// The sigils of the interface's enums, which are the Go form of their values.
const (
	SigilFile      uint64 = 64 + iota // FileType.file
	SigilDirectory                    // FileType.directory
	SigilCreated                      // ChangeKind.created
	SigilChanged                      // ChangeKind.changed
	SigilDeleted                      // ChangeKind.deleted
)

// Facet is the facet of that name serving a backend (sparrow.files.serving):
// the interface's types, service and sigils, claiming it, with every method
// answered by the backend and its errors as core codes. A node adds it with
// node.Add, after giving it what describes it, such as its title.
func Facet(name string, b Backend) (*node.Facet, error) {
	return FacetFor(name, func(context.Context, *session.ServerCall) (Backend, error) { return b, nil })
}

// FacetFor is Facet for a facet whose backend depends on who calls, such as
// the files a person may reach: backend is asked for each call, and what it
// fails with is the call's.
func FacetFor(name string, backend func(context.Context, *session.ServerCall) (Backend, error)) (*node.Facet, error) {
	i := Interface()
	def := &schema.Facet{Name: name, Version: i.Version, Types: i.Types, Services: i.Services, Sigils: i.Sigils,
		Implements: InterfaceHash(), Retired: []schema.Retired{}, Annotations: schema.Annotations{}}
	probe := def.Clone()
	probe.ID = schema.FirstFreeFacetID
	if err := probe.Validate(); err != nil {
		return nil, fmt.Errorf("filesiface: facet %q: %w", name, err)
	}
	f := node.Defined(def)
	f.Interface = i
	s := &server{backend: backend}
	for method, h := range map[string]func(context.Context, Backend, *session.ServerCall, value.Struct) (any, error){
		"stat": s.stat, "list": s.list, "read": s.read, "write": s.write,
		"makeDirectory": s.makeDirectory, "delete": s.delete, "rename": s.rename, "watch": s.watch,
	} {
		if err := f.Handle(method, s.handler(h)); err != nil {
			return nil, err
		}
	}
	return f, nil
}

type server struct {
	backend func(context.Context, *session.ServerCall) (Backend, error)
}

// handler gives a method its backend and its input, with every failure made
// a call error.
func (s *server) handler(h func(context.Context, Backend, *session.ServerCall, value.Struct) (any, error)) session.HandlerFunc {
	return func(ctx context.Context, c *session.ServerCall) (any, error) {
		b, err := s.backend(ctx, c)
		if err != nil {
			return nil, wire(err)
		}
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		out, err := h(ctx, b, c, in.(value.Struct))
		return out, wire(err)
	}
}

// wire is the call error of a backend's: its kind's core code, with the
// message the backend gave.
func wire(err error) error {
	if err == nil {
		return nil
	}
	var se *session.Error
	if errors.As(err, &se) {
		return se
	}
	code, msg := status.Internal, err.Error()
	var k *kindError
	if errors.As(err, &k) {
		msg = k.msg
	}
	for _, c := range []struct {
		kind error
		code status.Code
	}{
		{ErrNotFound, status.NotFound}, {fs.ErrNotExist, status.NotFound},
		{ErrExists, status.AlreadyExists}, {fs.ErrExist, status.AlreadyExists},
		{ErrPrecondition, status.FailedPrecondition}, {ErrConflict, status.Aborted},
		{ErrDenied, status.PermissionDenied}, {fs.ErrPermission, status.PermissionDenied},
		{ErrInvalid, status.InvalidArgument},
		{ErrExhausted, status.ResourceExhausted},
		{context.Canceled, status.Cancelled}, {context.DeadlineExceeded, status.DeadlineExceeded},
	} {
		if errors.Is(err, c.kind) {
			code = c.code
			if k == nil {
				msg = c.kind.Error()
			}
			break
		}
	}
	return &session.Error{Code: code, Message: msg}
}

func path(in value.Struct, tag uint64) (string, error) {
	p, _ := in[tag].(string)
	return p, CheckPath(p)
}

func flag(in value.Struct, tag uint64) bool {
	b, _ := in[tag].(bool)
	return b
}

func timeOf(t time.Time) time.Time {
	if t.IsZero() {
		return time.Unix(0, 0)
	}
	return t
}

func typeSigil(dir bool) uint64 {
	if dir {
		return SigilDirectory
	}
	return SigilFile
}

func statValue(s Stat) value.Struct {
	v := value.Struct{0: typeSigil(s.Dir), 1: s.Size, 2: timeOf(s.Modified)}
	if !s.Created.IsZero() {
		v[3] = s.Created
	}
	if s.ReadOnly {
		v[4] = true
	}
	if s.Link {
		v[5] = true
	}
	if s.MediaType != "" {
		v[6] = s.MediaType
	}
	if s.Revision != "" {
		v[7] = s.Revision
	}
	return v
}

func (s *server) stat(ctx context.Context, b Backend, _ *session.ServerCall, in value.Struct) (any, error) {
	p, err := path(in, 0)
	if err != nil {
		return nil, err
	}
	st, err := b.Stat(ctx, p)
	if err != nil {
		return nil, err
	}
	return statValue(st), nil
}

func (s *server) list(ctx context.Context, b Backend, c *session.ServerCall, in value.Struct) (any, error) {
	p, err := path(in, 0)
	if err != nil {
		return nil, err
	}
	es, err := b.List(ctx, p)
	if err != nil {
		return nil, err
	}
	sort.Slice(es, func(i, j int) bool { return es[i].Name < es[j].Name })
	out := make([]any, len(es))
	for i, e := range es {
		v := value.Struct{0: e.Name, 1: typeSigil(e.Dir)}
		if !e.Dir {
			v[2] = e.Size
		}
		if !e.Modified.IsZero() {
			v[3] = e.Modified
		}
		if e.Link {
			v[4] = true
		}
		out[i] = v
	}
	// A folder that doesn't fit in a message is said so, not cut short.
	raw, err := c.Codec().Encode(c.Method().Output, out)
	if err != nil {
		return nil, err
	}
	if limit := c.Session().PeerLimits().MaxMessageSize; uint64(len(raw))+64 > limit {
		return nil, Errorf(ErrExhausted, "%s holds %d entries, more than one message of %d bytes can carry", p, len(es), limit)
	}
	return nil, c.RespondRaw(ctx, raw)
}

func (s *server) read(ctx context.Context, b Backend, c *session.ServerCall, in value.Struct) (any, error) {
	p, err := path(in, 0)
	if err != nil {
		return nil, err
	}
	offset, length := int64(0), int64(-1)
	if v, ok := in[1].(uint64); ok {
		offset = int64(min(v, math.MaxInt64))
	}
	if v, ok := in[2].(uint64); ok && v <= math.MaxInt64 {
		length = int64(v)
	}
	r, err := b.Read(ctx, p, offset, length)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	w := c.Writer(ctx, 0)
	if _, err := io.CopyBuffer(w, r, make([]byte, 128<<10)); err != nil {
		return nil, err
	}
	return nil, w.Close()
}

func (s *server) write(ctx context.Context, b Backend, c *session.ServerCall, in value.Struct) (any, error) {
	p, err := path(in, 0)
	if err != nil {
		return nil, err
	}
	if p == "/" {
		return nil, Errorf(ErrPrecondition, "/ is a folder")
	}
	tok, ok := in[1].(value.Token)
	if !ok {
		return nil, Errorf(ErrInvalid, "the data is a byte stream")
	}
	var st Stat
	data := c.Reader(uint64(tok))
	if rev, checked := in[4].(string); checked {
		if rev == "" || !flag(in, 3) {
			return nil, Errorf(ErrInvalid, "a revision requires a token and overwrite")
		}
		writer, ok := b.(RevisionWriter)
		if !ok {
			return nil, &session.Error{Code: status.Unimplemented, Message: "this file system cannot check revisions"}
		}
		st, err = writer.Replace(ctx, p, rev, data)
	} else {
		st, err = b.Write(ctx, p, data, flag(in, 2), flag(in, 3))
	}
	if err != nil {
		return nil, err
	}
	return statValue(st), nil
}

func (s *server) makeDirectory(ctx context.Context, b Backend, _ *session.ServerCall, in value.Struct) (any, error) {
	p, err := path(in, 0)
	if err != nil {
		return nil, err
	}
	if p == "/" {
		return nil, Errorf(ErrExists, "/ is there")
	}
	return nil, b.MakeDirectory(ctx, p)
}

func (s *server) delete(ctx context.Context, b Backend, _ *session.ServerCall, in value.Struct) (any, error) {
	p, err := path(in, 0)
	if err != nil {
		return nil, err
	}
	if p == "/" {
		return nil, Errorf(ErrPrecondition, "the top folder stays")
	}
	return nil, b.Delete(ctx, p, flag(in, 1))
}

func (s *server) rename(ctx context.Context, b Backend, _ *session.ServerCall, in value.Struct) (any, error) {
	from, err := path(in, 0)
	if err != nil {
		return nil, err
	}
	to, err := path(in, 1)
	if err != nil {
		return nil, err
	}
	if from == "/" || to == "/" {
		return nil, Errorf(ErrPrecondition, "the top folder stays where it is")
	}
	return nil, b.Rename(ctx, from, to, flag(in, 2))
}

func (s *server) watch(ctx context.Context, b Backend, c *session.ServerCall, in value.Struct) (any, error) {
	p, err := path(in, 0)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	feed, err := b.Watch(ctx, p, flag(in, 1))
	if err != nil {
		return nil, err
	}
	defer feed.Close()
	// What changes from here on is told: a caller that waits for the headers
	// knows it.
	if err := c.SendHeaders(nil); err != nil {
		return nil, err
	}
	for {
		ch, err := feed.Next(ctx)
		if err == io.EOF {
			// A watch lasts until its caller ends it.
			err = &session.Error{Code: status.Unavailable, Message: "the watch ended"}
		}
		if err != nil {
			return nil, err
		}
		kind := [...]uint64{SigilCreated, SigilChanged, SigilDeleted}[ch.Kind]
		if err := c.Send(ctx, value.Struct{0: kind, 1: ch.Path}); err != nil {
			return nil, err
		}
	}
}
