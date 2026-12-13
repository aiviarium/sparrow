<howto id="describe_an_rpc_api" @display="Describe an RPC API">
A service in Sparrow describes calls, never a protocol, so the same service can be a gRPC
service, a Connect API that browsers call with JSON, a set of JSON-RPC methods and an
HTTP API at once. You write each call once, with its parameters, its result and its
errors, and add a binding for each protocol it's served over. A service is also a Sparrow
facet with nothing written for it: named after its packages, with every call a method.
The docs then show one page per call with a switch between its bindings, and generate the
files other tools read.

<step id="write_the_ops">
Write the service and its calls as for any API: typed parameters, a result, and `@throws`
for the errors. A `Stream(T)` makes a call stream: as its result the server streams, as a
parameter the client does, and as both the call streams both ways. A call written `call`,
with no result, is answered with nothing; a `notification` is sent and never answered.
</step>

<step id="bind_to_grpc">
Import `std/proto` and write a `proto.service(parcels, "acme.parcels.v1")` binding after
the service, naming its protobuf package, which is its facet's name and major version
where you leave it out. Every call is a method of one gRPC service, named after the
service, here `ParcelsService`; an entry, as `get_parcel = method()`, sets what differs
from the default, and the flag `<only>` keeps the binding to the calls it lists. List
`protocols = [grpc, grpc_web, connect]` to serve it over gRPC-Web and Connect too, and write `server("https://parcels.example.com")`
in the binding to say where it runs, which also turns on Try it for Connect in the docs.
`method(idempotency = no_side_effects)` marks a method safe to retry, which lets Connect
serve it with GET.
</step>

<step id="number_fields">
Leave the [field numbers](#sparrow.language.apis.grpc.field_number) out while you design: each message numbers its fields by
their Sparrow tags plus one, in the order you write them. Once clients depend on the service, number every field of a type
with `field(Parcel.id, 1)` statements in the binding and keep numbers you drop in
`reserved(Parcel, 4)`, so adding or moving a field never changes the wire. Each method's
[request](#sparrow.language.apis.grpc.request_message) and [response messages](#sparrow.language.apis.grpc.response_message), as
`GetParcelRequest`, are made for you from the call's parameters and result.
</step>

<step id="give_errors_codes">
Give each error its HTTP status, as `error(404)`: the code it uses on every other
binding is [derived](#heron.specifications.contract.codes.derived_code) from it, as
`NOT_FOUND` for gRPC and Connect and -32004 for JSON-RPC. Only where a [derived code](#heron.specifications.contract.codes.derived_code) doesn't
fit, override it in the binding with a `code(…)` statement, as `code(ParcelNotFound, NOT_FOUND)`
or `code(ParcelNotFound, -32004)`. ${heron.tools.cli.lint.name} warns about a statement that sets the
code its status derives anyway.
</step>

<step id="add_jsonrpc">
For JSON-RPC, import `std/jsonrpc` and write a `jsonrpc.binding(parcels)`. Every call is a
method of its Sparrow name; an entry, as `get_parcel = method("parcels.get")`, names it
otherwise, and the flag `<only>` keeps the binding to the calls it lists. A notification's entry is `notification(name)`. A language-server style
binding takes each method's params as one record, placed with `p = params()`, frames its
messages with `framing = content_length`, and names its fields in lower camel case with
the statement `json.keys(camel)` of `std/json` in the binding.

<example id="rpc_howto_example" @display="One service, four protocols">
```sparrow
import("std/apis@3", "std/http@3", "std/proto@3", "std/jsonrpc@3")

parcels: service {
  @throws(ParcelNotFound)
  get_parcel(id: String): call(Parcel) {
    | Returns one parcel.

    found: example {
      id = "p_1"
      returns = Parcel(id = "p_1", status = "in transit")
    }
  }

  watch_parcel(id: String): call(Stream(Parcel)) {
    | Streams a parcel's changes as they happen.

    moving: example {
      id = "p_1"
      returns = [Parcel(id = "p_1", status = "in transit"), Parcel(id = "p_1", status = "delivered")]
    }
  }
}

parcels_http: http.binding(parcels, base_path = "/v1") {
  server("https://parcels.example.com")

  get_parcel = get("/parcels/:id", id = path())
}

parcels_grpc: proto.service(parcels, "acme.parcels.v1", protocols = [grpc, connect]) {
  server("https://parcels.example.com")

  get_parcel = method(idempotency = no_side_effects)
}

parcels_rpc: jsonrpc.binding(parcels) {
  server("https://parcels.example.com")

  get_parcel = method("parcels.get")
}

Parcel: type {
  id: String
  status: String
}

ParcelNotFound: error(404) {
  title = "No parcel has this id."
}
```
</example>
</step>

<step id="generate_descriptions">
Run ${heron.tools.cli.check.name}, then ${heron.tools.cli.generate.name} with the target `docs` for the site, `sparrow`
for the facets under `.spar/sparrow/`, `proto`
for the `.proto` files under `.spar/proto/`, which `buf` and `protoc` read, and
`openrpc` for an OpenRPC document of the JSON-RPC methods under `.spar/openrpc/`. The
generated files are never read back: the service and its bindings are their one source.

To let people use these methods in a renderer, add a [view](#learn.view_elements)
inside the Sparrow facet.
</step>
</howto>
