package oracle

import (
	"context"
	"testing"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/bridgetest"
	"github.com/aiviarium/sparrow/go/internal/vectors"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// vectorFacet is a facet of the bridge vectors: `acme.parcels`, `acme.shapes`
// or `acme.depot`, the facets the bridges' bindings are checked on.
func vectorFacet(t *testing.T, name string) *schema.Facet {
	t.Helper()
	f, err := vectors.Load("bridges.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range f.Vectors {
		if v.Name == "bridges/"+name+"/facet" {
			def, err := schema.DecodeFacet(v.CBOR("input"))
			if err != nil {
				t.Fatal(err)
			}
			return def
		}
	}
	t.Fatalf("no facet %s in the vectors", name)
	return nil
}

func sigil(f *schema.Facet, name string) uint64 {
	for _, s := range f.Sigils {
		if s.Name == name {
			return s.ID
		}
	}
	panic("no sigil " + name)
}

// shapesEnv is a hub whose node serves `acme.shapes`, a struct with a value
// of every type of the JSON form and routes that place inputs in the path, the
// query, a header and the body, to alice over the hosted protocols.
type shapesEnv struct {
	*bridgetest.Env
	// Removed receives the id of each item `remove` is called with.
	Removed chan string
}

func shapes(t *testing.T, protocols ...admin.Protocol) *shapesEnv {
	t.Helper()
	f := vectorFacet(t, "shapes")
	removed := make(chan string, 8)
	env := bridgetest.NewServing(t, protocols, false, f.Name, func(ctx context.Context, n *nd.Node) error {
		id, err := n.Add(ctx, &nd.Facet{Def: *f})
		if err != nil {
			return err
		}
		n.Mux().HandleFacet(id, shapesHandler(f, removed))
		return nil
	})
	return &shapesEnv{env, removed}
}

// record is the Record of every type, with the given id.
func record(f *schema.Facet, id string) value.Struct {
	return value.Struct{
		0: id, 1: sigil(f, "Color.red"), 2: value.Union{Tag: 1, Value: uint64(7)}, 3: uint64(3), 5: []any{"a", "b"},
		6: cbor.Map{{Key: "x", Value: uint64(1)}}, 7: cbor.Map{{Key: uint64(1), Value: "one"}}, 8: []byte{0, 1, 2, 0xff},
		9: cbor.Unix(1764576000), 10: value.UUID{0x12, 0x3e, 0x45, 0x67, 0xe8, 0x9b, 0x12, 0xd3, 0xa4, 0x56, 0x42, 0x66, 0x14, 0x17, 0x40, 0},
		11: 1.5, 12: 0.25, 13: value.Symbol{Sigil: sigil(f, "ready"), Text: "ready", HasSigil: true}, 14: value.Dynamic{Type: typeID(f, "Described"), Value: value.Struct{0: "e1", 1: "s", 2: uint64(1)}},
		15: true, 17: int64(-4),
	}
}

func shapesHandler(f *schema.Facet, removed chan<- string) session.Handler {
	missing := &session.Error{Code: status.NotFound, Message: "No item has that id."}
	methods := map[string]session.HandlerFunc{
		"find": func(ctx context.Context, c *session.ServerCall) (any, error) {
			in, err := c.Input()
			return []any{record(f, in.(value.Struct)[0].(string))}, err
		},
		"remove": func(ctx context.Context, c *session.ServerCall) (any, error) {
			in, err := c.Input()
			if err != nil || in.(value.Struct)[0] == "missing" {
				return nil, missing
			}
			removed <- in.(value.Struct)[0].(string)
			return nil, nil
		},
		"replace": func(ctx context.Context, c *session.ServerCall) (any, error) {
			in, err := c.Input()
			r := record(f, in.(value.Struct)[0].(string))
			r[3] = in.(value.Struct)[2]
			return r, err
		},
		"store": func(ctx context.Context, c *session.ServerCall) (any, error) {
			in, err := c.Input()
			return string(in.([]byte)), err
		},
		"describe": func(ctx context.Context, c *session.ServerCall) (any, error) {
			in, err := c.Input()
			if id := in.(value.Struct)[0].(string); err != nil || id == "missing" {
				return nil, missing
			} else {
				return value.Struct{0: "v1-" + id, 1: "item " + id, 2: uint64(3)}, nil
			}
		},
		"search": func(ctx context.Context, c *session.ServerCall) (any, error) { return []any{record(f, "found")}, nil },
		"matrix": func(ctx context.Context, c *session.ServerCall) (any, error) { return nil, nil },
		"pick":   func(ctx context.Context, c *session.ServerCall) (any, error) { return nil, nil },
	}
	byID := map[uint64]session.HandlerFunc{}
	for _, m := range f.Services[0].Methods {
		byID[m.ID] = methods[m.Name]
	}
	return session.HandlerFunc(func(ctx context.Context, c *session.ServerCall) (any, error) { return byID[c.MethodID()](ctx, c) })
}

// recordJSON is the JSON of record(f, id) as a server or a client writes it,
// with its fields named for HTTP or, where rpc, for JSON-RPC.
func recordJSON(f *schema.Facet, id string, total any, rpc bool) map[string]any {
	choice, totalName := map[string]any{"n": 7}, "totalCount"
	if rpc {
		choice, totalName = map[string]any{"num": 7}, "total"
	}
	return map[string]any{"id": id, "color": "red", "choice": choice, totalName: total, "tags": []any{"a", "b"}, "scores": map[string]any{"x": 1},
		"grid": []any{[]any{1, "one"}}, "blob": "AAEC/w==", "at": "2025-12-01T08:00:00Z", "uid": "123e4567-e89b-12d3-a456-426614174000",
		"ratio": 1.5, "small": 0.25, "tag": "ready", "extra": map[string]any{"type": typeID(f, "Described"), "value": map[string]any{"etag": "e1", "summary": "s", "count": 1}}, "flag": true, "maybe": nil, "delta": -4}
}

func typeID(f *schema.Facet, name string) uint64 {
	for _, td := range f.Types {
		if td.Name == name {
			return td.ID
		}
	}
	panic("no type " + name)
}
