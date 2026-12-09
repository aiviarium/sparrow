# Transports and bindings {#transports}

A binding exposes a service over one protocol. It's a node of a
[binding kind](#language.apis.transports.binding_kind) that a transport package declares, as `notes_http: http.binding(notes) { … }`: its first
argument is the service it binds, and its body has one entry per call or notification it
exposes, named after it, as `get_note = get("/notes/:id")`. Settings for the whole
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
| `std/proto`   | `proto.service(service, package, protocols, name)` | Each entry is a gRPC method, `method(name, idempotency, timeout)`, of one gRPC service, served over gRPC, gRPC-Web or Connect; `<all_calls>` binds the rest. Parameters become the [request message](#language.apis.grpc.request_message), numbered with `field(n)` or in order, or travel as `metadata()`. `field(…)`, `reserved(…)` and `code(…)` statements number messages and set codes. [gRPC and Connect](#language.apis.grpc) has the rules. | Result, parameter or both map to server, client and bidirectional streaming. |
| `std/jsonrpc` | `jsonrpc.binding(service, framing, encoding, params, batch)` | Each entry is a JSON-RPC 2.0 `method(name)` or `notification(name)`; `<all_calls>` binds the rest by their own names. Parameters travel by name, by position or as `params()`. `code(…)` statements set codes. [JSON-RPC](#language.apis.jsonrpc) has the rules. | No streams: a method answers once. |
| `std/sparrow` | `sparrow.facet(name, version, case, implements)` holding `service(service, name)` blocks | A [Sparrow facet](#language.apis.sparrow.sparrow_facet): each block's entries are its `method()`s and `notification()`s, numbered in the order written, as every id of the facet is. Parameters become the [input struct](#language.apis.sparrow.input_struct), or with `<unwrap>` the one parameter is the input. `code(…)`, `sigil(…)`, `sparse(…)`, `removed(…)` and `annotation(…)` statements, and entries such as `Note = struct { … }`, say what the contract doesn't; a `sparrow.interface` writes every id. [Sparrow](#language.apis.sparrow) has the rules. | Result, parameter or both are a stream of items, ended by `End`. |
| `std/ws`      | `ws.socket(service, path)` | Each entry is a `message()` type on the socket, or on a socket of its own with `message(path)`. | Streams in both directions are the socket's messages. |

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

<rule id="bindings_expose_listed" refs="system.checker">
<must>expose through a binding the calls and notifications its entries name and no others, unless it's flagged `<all_calls>`, which binds every call it doesn't list with its kind's defaults</must>
<then>only `proto.service` and `jsonrpc.binding` take `<all_calls>`, since only their kinds have a default for every call</then>
</rule>

<rule id="servers_per_binding" refs="system.checker">
<must>read a binding's `server(url)` statements as where that binding is served, one per server</must>
<then>each binding has its own servers, so one service is served over HTTP at one URL and over gRPC at another</then>
</rule>

<rule id="codes_per_binding" refs="system.checker">
<must>read a binding's `code(error, code)` statement as the code that error is answered with through that binding, and the code its status [derives](#language.specifications.contract.codes.derived_code) where the binding has none</must>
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
<must>implement transports for `std/http`, `std/proto`, `std/jsonrpc` and `std/ws` in `heron`, working without a third-party package</must>
</rule>
