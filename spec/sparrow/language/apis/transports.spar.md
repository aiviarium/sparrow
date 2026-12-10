# Transports and bindings {#transports}

A binding exposes a service over one protocol. It's a node of a
[binding kind](#language.apis.transports.binding_kind) that a transport package declares, as `notes_http: http.binding(notes) { … }`: its first
argument is the service it binds, and its body has an entry for each call or notification
whose mapping it sets, named after it, as `get_note = get("/notes/:id")`. A call without
an entry has the [default mapping](#language.apis.transports.default_mapping), the one the
hub's bridges give a method that has no binding annotation, unless the binding is flagged
`<only>`. Settings for the whole
binding, its servers and its error codes, are statements in the same body, and so are the
numbers its package gives types and members, as `field(Parcel.id, 1)`. A service may have
any number of bindings, of one transport or of several, in any file.

A transport sends a binding's calls over its protocol. It's declared with the `transport`
kind of `std/apis` in a package, beside the kinds of its bindings, and implemented by
code built into `heron`, which the run registers. A call made through a binding is sent
by the transport of the package that declares the binding's kind.

| Package       | Kind         | Binds | Streams |
| ------------- | ------------ | ----- | ------- |
| `std/http`    | `http.binding(service, base_path, encodings)` | Each entry is a method and route, as `get("/notes/:id")`, with [path parameters](#language.apis.params.path_parameter) written `:name`, and `produces`, `accepts` and `status`; a notification's route is answered `202 Accepted`. Entries on one route form a [negotiated route](#language.apis.negotiation.negotiated_route). Parameters are placed with `path()`, `query()`, `header(name)` or `body()`, and the result's members with `returns(…)` in the entry's block. An error's status, as `error(404)`, maps it. | A streamed result is server-sent events. Streamed parameters aren't allowed. |
| `std/proto`   | `proto.service(service, package, protocols, name)` | Each entry is a gRPC method, `method(name, idempotency, timeout)`, of one gRPC service, served over gRPC, gRPC-Web or Connect. Parameters become the [request message](#language.apis.grpc.request_message), numbered with `field(n)` or in order, or travel as `metadata()`. `field(…)`, `reserved(…)` and `code(…)` statements number messages and set codes. [gRPC and Connect](#language.apis.grpc) has the rules. | Result, parameter or both map to server, client and bidirectional streaming. |
| `std/jsonrpc` | `jsonrpc.binding(service, framing, encoding, params, batch)` | Each entry is a JSON-RPC 2.0 `method(name)` or `notification(name)`. Parameters travel by name, by position or as `params()`. `code(…)` statements set codes. [JSON-RPC](#language.apis.jsonrpc) has the rules. | No streams: a method answers once. |
| `std/sparrow` | none needed; `sparrow.facet(name, version, case, implements)` holding `service(service, name)` blocks overrides | A [Sparrow facet](#language.apis.sparrow.sparrow_facet), every service's by default: each block's entries are its `method()`s and `notification()`s, numbered in the order written, as every id of the facet is. Parameters become the [input struct](#language.apis.sparrow.input_struct), or with `<unwrap>` the one parameter is the input. `code(…)`, `sigil(…)`, `sparse(…)`, `removed(…)` and `annotation(…)` statements, and entries such as `Note = struct { … }`, say what the contract doesn't; a `sparrow.interface` writes every id. [Sparrow](#language.apis.sparrow) has the rules. | Result, parameter or both are a stream of items, ended by `End`. |

<term id="transport_kind">
A protocol that sends calls, declared as `carrier: transport` in a package and
implemented in `heron` through the `Transport` interface of `std/apis`:
`send(binding, call, request)` sends one request of a call or notification through a
binding and returns its response.
</term>

<term id="binding_kind">
A node of a kind a transport package declares, whose first argument is the service it
binds and whose body's entries are named after the calls and notifications it exposes, as
`shelf_wire: wire.binding(shelf) { find = carried() }` sends `shelf.find` through
`wire.carrier`. Its kind is declared with `entries_from` naming that first parameter, and
its `accept(binding = …)` lines say which kinds of member an entry may name.
</term>

<term id="binding_entry">
One line of a binding's body, `name = kind(…)`: the name is a call or notification of the
bound service, and the kind is one of the binding's package, as `get("/notes/:id")` of
`std/http`. Its named arguments that name the call's parameters are
[placements](#language.apis.params.param_placement).
</term>

<rule id="binding_entries" refs="system.checker">
<must>check each entry's name as a reference to a call or notification of the service the binding binds, of the kinds its `accept(binding = …)` lines list, highlighted as one, and report unknown entry at any other</must>
<then>a rename in the contract breaks the binding loudly, and a rename in the language server updates the call and every entry named after it</then>
<example>`pong = method()` in a `proto.service` of a service without `pong` reports `pong isn't a call of notes; did you mean ping?`</example>
</rule>

<term id="default_mapping" @display="Default mapping">
What a binding gives a call or notification of its service that it has no entry for, the
same the hub's [bridges](#sparrow.bridges) give a method without a binding annotation:
for an `http.binding`, `POST /sparrow/call/<facet>/<method>` at the server's root with
the whole input and output as JSON bodies; for a `jsonrpc.binding`, a method or
notification of the Sparrow method's name, its params by name; for a `proto.service`, a
gRPC method of the call's name in upper camel case, its fields numbered by tag plus one.
</term>

<rule id="bindings_expose_listed" refs="system.checker">
<must>expose through a binding every call and notification of its service, those with an entry as the entry says and the rest by the [default mapping](#language.apis.transports.default_mapping), and, where the binding is flagged `<only>`, those with an entry alone</must>
<then>a binding lists only what it maps differently, and `<only>` replaces 2.x's `<all_calls>`, its opposite</then>
<example>`parcels_http: http.binding(parcels) { get_parcel = get("/parcels/:id") }` serves `get_parcel` at its route and every other call of `parcels` at its default route</example>
</rule>

<rule id="unmapped_notifications" refs="system.checker">
<must>expose no notification through a `proto.service` by default, and report unknown entry at an entry of a `proto.service` named after a notification</must>
<then>gRPC, with no one-way calls, carries a service's calls alone</then>
</rule>

<rule id="placements_declared" refs="system.checker">
<if>a binding's entry has a named argument that is neither a parameter of its call nor a parameter of the entry's kind, or a `returns(…)`, `json.key(…)`, `field(…)` or `reserved(…)` names a member its call or type doesn't declare</if>
<must>report undeclared member at it</must>
<then>a binding places what its service declares and never adds to it, so the facet bridged from it has every member the binding names</then>
<example>`get_parcel = get("/parcels/:id", tenant = header("Tenant"))` for `get_parcel(id: String)` reports `get_parcel has no parameter tenant: a binding places what its call declares and adds nothing`</example>
</rule>

<section id="bridged" @display="Bindings as annotations">

A binding of `std/http`, `std/jsonrpc` or `std/proto` is written into the
[facet](#language.apis.sparrow.sparrow_facet) its service is in as the binding annotations
the bridges read ([the mapping](#sparrow.bridges.annotations)), so a hub serves the facet
over that protocol as the binding says, with no source of it.

<rule id="binding_annotations" refs="system.checker">
<must>write each binding of `std/http`, `std/jsonrpc` and `std/proto` into its service's facet as the `sparrow.http`, `sparrow.jsonrpc` and `sparrow.proto` annotations of [the mapping](#sparrow.bridges.annotations) on the facet, its services, methods, fields, variants, sigils and error structs, each where what the binding places differs from the default, and none where it doesn't</must>
<example>`get_parcel = get("/parcels/:id")` with `base_path = "/v1"` gives the facet `"sparrow.http": {"basePath": "/v1"}` and the method `"sparrow.http": {"method": "GET", "path": "/parcels/:id"}`</example>
</rule>

<rule id="binding_codes_annotated" refs="system.checker">
<must>write a binding's `code(error, code)` statement as the `sparrow.jsonrpc` or `sparrow.proto` annotation of the error's sigil, or of its struct where it has none</must>
</rule>

<rule id="bridged_once" refs="system.checker">
<if>a service has two bindings of one of `std/http`, `std/jsonrpc` and `std/proto`</if>
<must>report bridged twice at the second</must>
<then>a facet carries one mapping for each protocol, and a binding has as many servers as it needs in its `server(url)` statements</then>
</rule>

</section>

<rule id="servers_per_binding" refs="system.checker">
<must>read a binding's `server(url)` statements as where that binding is served, one per server</must>
<then>each binding has its own servers, so one service is served over HTTP at one URL and over gRPC at another</then>
</rule>

<rule id="codes_per_binding" refs="system.checker">
<must>read a binding's `code(error, code)` statement as the code that error is answered with through that binding, and the code its status derives where the binding has none</must>
<example>`code(ParcelNotFound, -32004)` in a `jsonrpc.binding` sets the error's JSON-RPC code, and leaves its code over gRPC to its status</example>
</rule>

<rule id="binding_transport" refs="system.interpreter">
<when>a call is made through a binding in a run</when>
<must>send it through the transport declared in the package of the binding's kind</must>
</rule>

<rule id="request_by_parameter" refs="system.interpreter">
<must>give the transport the binding, the call and its arguments by parameter name, and return what the transport answers as the call's result</must>
</rule>

<rule id="unbound_call" refs="system.interpreter">
<if>a call made in a run has no binding</if>
<must>fail the call with `‹call› has no binding: bind its service with a transport package's binding kind, as http.binding`</must>
</rule>

<rule id="binding_without_transport" refs="system.interpreter">
<if>the package of the binding a call goes through doesn't declare a transport</if>
<must>fail the call with `‹call› is bound by ‹binding›, a ‹pkg.kind›, but package ‹pkg› declares no transport`</must>
<example>a call bound only by an `http.binding` fails so until `std/http` has a transport</example>
</rule>

<rule id="several_bindings" refs="system.interpreter">
<if>a call is made on its service, as `notes.get_note(…)`, rather than through a binding</if>
<must>send it through the one binding of the run that exposes it, and fail the call, naming the bindings in sorted order, when there's more than one</must>
<then>a binding is never a guess</then>
<example>a call exposed by two bindings fails with `notes.get_note is exposed by several bindings (notes_grpc, notes_http); name the one to call through, as notes_grpc.get_note`</example>
<example>a binding whose package declares two transports fails with `… declares several transports (twin.left, twin.right); a run can't pick one`</example>
</rule>

<rule id="unimplemented_transport" refs="system.interpreter">
<if>the run has no implementation registered for the transport of the binding a call goes through</if>
<must>fail the call with `‹call› is sent through ‹binding› by transport ‹transport›, but nothing implements it`</must>
</rule>

<rule id="std_transports" refs="system.interpreter">
<must>implement transports for `std/http`, `std/proto` and `std/jsonrpc` in `heron`, working without a third-party package</must>
</rule>
