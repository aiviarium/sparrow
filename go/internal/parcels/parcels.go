// Package parcels is the example facet of sparrow.bridges.cases, `acme.parcels`,
// with the annotations its Heron bindings write, served by a handler. The
// bridge tests and the conformance tests call it.
package parcels

import (
	"context"
	"io"

	"github.com/aiviarium/sparrow/go/cbor"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// Name is the facet's name.
const Name = "acme.parcels"

// Annotation encodes a binding annotation, a map of its members.
func Annotation(members map[string]any) []byte {
	b, err := cbor.Encode(members)
	if err != nil {
		panic(err)
	}
	return b
}

type m = map[string]any

// Facet returns the example facet: `getParcel` at `GET /parcels/:id`, with
// `tenant` in the header `Tenant`, `createLabel`, `watchParcel`,
// `uploadScans`, `navigate`, a notification, and a method of raw bytes.
func Facet() *nd.Facet { return FacetWith(nil) }

// SlowID is the parcel whose watch sends one event and then waits for the
// call to end; FacetWith's callback is told when it has.
const SlowID = "p_slow"

// FacetWith is Facet, whose handler of `watchParcel` calls ended when a
// watch of SlowID ends.
func FacetWith(ended func()) *nd.Facet {
	b := nd.NewFacet(Name, "1.0.0").Annotation("sparrow.http", Annotation(m{"basePath": "/v1"}))
	address := b.Struct("Address", nd.Field("street", nd.String), nd.Field("city", nd.String))
	state, states := b.Enum("State", "in_transit", "delivered")
	parcel := b.Struct("Parcel", nd.Field("id", nd.String), nd.Field("state", state),
		nd.Field("weight_grams", nd.Uint), nd.OptionalField("address", address))
	getRequest := b.Struct("GetParcelRequest", nd.Field("id", nd.String), nd.OptionalField("tenant", nd.String))
	notFound := b.Struct("ParcelNotFound", nd.Field("id", nd.String))
	invalidAddress := b.ErrorCode("InvalidAddress")
	labelRequest := b.Struct("LabelRequest", nd.Field("address", address))
	createLabel := b.Struct("CreateLabelInput", nd.Field("request", labelRequest))
	label := b.Struct("Label", nd.Field("id", nd.String), nd.Field("service", nd.String))
	watchRequest := b.Struct("WatchRequest", nd.Field("id", nd.String))
	event := b.Struct("ParcelEvent", nd.Field("at", nd.Timestamp), nd.Field("what", nd.String))
	scan := b.Struct("Scan", nd.Field("code", nd.String))
	uploaded := b.Struct("UploadResult", nd.Field("accepted", nd.Uint))
	waypoint := b.Struct("Waypoint", nd.Field("lat", nd.Int), nd.Field("lon", nd.Int))
	labelRef := b.Struct("LabelRef", nd.Field("id", nd.String))
	ack := b.Struct("Ack", nd.Field("id", nd.String))

	svc := b.Service("parcels")
	svc.Method("getParcel", getRequest, parcel, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		id := in.(value.Struct)[0].(string)
		if id != "p_1042" {
			details, err := c.Codec().Encode(schema.Named(schema.TypeDynamic), value.Dynamic{Type: notFound.ID, Value: value.Struct{0: id}})
			if err != nil {
				return nil, err
			}
			return nil, &session.Error{Code: status.NotFound, Message: "No parcel has the id " + id + ".", Details: details}
		}
		return value.Struct{0: id, 1: states["in_transit"], 2: uint64(1250), 3: value.Struct{0: "1 Main St", 1: "Springfield"}}, nil
	}, nd.Idempotent(),
		nd.Annotate("sparrow.http", Annotation(m{"method": uint64(0), "path": "/parcels/:id", "in": m{"tenant": "header:Tenant"}})),
		nd.Annotate("sparrow.jsonrpc", Annotation(m{"name": "parcels.get"})),
		nd.Annotate("sparrow.proto", Annotation(m{"idempotency": uint64(0), "metadata": m{"tenant": "tenant"}})))
	svc.Method("createLabel", createLabel, label, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		addr := in.(value.Struct)[0].(value.Struct)[0].(value.Struct)
		if addr[1] == "Nowhere" {
			return nil, &session.Error{Code: invalidAddress, Message: "That address can't be delivered to."}
		}
		return value.Struct{0: "l_7", 1: "standard"}, nil
	}, nd.Errors(uint64(invalidAddress)),
		nd.Annotate("sparrow.http", Annotation(m{"method": uint64(1), "path": "/parcels", "status": uint64(201)})))
	svc.Method("watchParcel", watchRequest, nd.Stream(event), func(ctx context.Context, c *session.ServerCall) (any, error) {
		if in, err := c.Input(); err == nil && in.(value.Struct)[0] == SlowID {
			if err := c.Send(ctx, value.Struct{0: cbor.Unix(1764576000), 1: "picked up"}); err != nil {
				return nil, err
			}
			<-ctx.Done()
			if ended != nil {
				ended()
			}
			return nil, ctx.Err()
		}
		for _, what := range []string{"picked up", "sorted", "out for delivery"} {
			if err := c.Send(ctx, value.Struct{0: cbor.Unix(1764576000), 1: what}); err != nil {
				return nil, err
			}
		}
		return nil, nil
	}, nd.Annotate("sparrow.http", Annotation(m{"method": uint64(0), "path": "/parcels/:id/events"})))
	svc.Method("uploadScans", nd.Stream(scan), uploaded, func(ctx context.Context, c *session.ServerCall) (any, error) {
		var n uint64
		for {
			if _, err := c.Recv(ctx); err == io.EOF {
				return value.Struct{0: n}, nil
			} else if err != nil {
				return nil, err
			}
			n++
		}
	})
	svc.Method("navigate", nd.Stream(waypoint), nd.Stream(waypoint), func(ctx context.Context, c *session.ServerCall) (any, error) {
		for {
			w, err := c.Recv(ctx)
			if err == io.EOF {
				return nil, nil
			} else if err != nil {
				return nil, err
			}
			if err := c.Send(ctx, w); err != nil {
				return nil, err
			}
		}
	})
	svc.Method("labelImage", labelRef, nd.Bytes, func(ctx context.Context, c *session.ServerCall) (any, error) {
		return []byte{0x89, 'P', 'N', 'G'}, nil
	}, nd.Annotate("sparrow.http", Annotation(m{"method": uint64(0), "path": "/labels/:id/image", "produces": "image/png"})))
	svc.Notification("acknowledge", ack, func(ctx context.Context, c *session.ServerCall) error { return nil })

	f := b.MustBuild()
	annotate(&f.Def)
	return f
}

// annotate adds the annotations of types, fields and sigils that the
// builder doesn't write.
func annotate(f *schema.Facet) {
	for i := range f.Types {
		td := &f.Types[i]
		switch td.Name {
		case "ParcelNotFound":
			td.Annotations["sparrow.error"] = Annotation(m{"status": uint64(404), "id": "parcels.ParcelNotFound"})
		case "Parcel":
			for j := range td.Fields {
				if td.Fields[j].Name == "weight_grams" {
					td.Fields[j].Annotations = schema.Annotations{"sparrow.http": Annotation(m{"name": "weightGrams"})}
				}
			}
		}
	}
	for i := range f.Sigils {
		if f.Sigils[i].Name == "InvalidAddress" {
			f.Sigils[i].Annotations["sparrow.error"] = Annotation(m{"status": uint64(422)})
			f.Sigils[i].Annotations["sparrow.jsonrpc"] = Annotation(m{"code": int64(-32010)})
			f.Sigils[i].Annotations["sparrow.proto"] = Annotation(m{"code": "INVALID_ARGUMENT"})
		}
	}
}
