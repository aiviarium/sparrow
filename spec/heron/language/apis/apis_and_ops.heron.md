# Services and calls {#apis_and_ops}

A service describes calls and notifications, never a transport. Its calls take ordinary
parameters and return ordinary types, and bindings, of kinds that transport packages
declare, expose them over a protocol. One service can have bindings for several protocols at once. A
service with no bindings is a plain interface in the language, whose calls become methods
in generated code. `service`, `call`, `notification` and `example` are kinds of
`std/types`, which the prelude makes visible without an import.

`std/types@2` replaced `api` with `service` and `op` with `call` and `notification`: an
`op(T)` is a `call(T)`, an `op(Null)` or an `op()` that's answered is a `call` with no
result, and an `op()` that's never answered is a `notification`, on every transport. The
annotations that bound an op to a transport, such as `@http` or `@field`, are entries and
statements of [bindings](#language.apis.transports.binding_kind) now.

The [payments service](#language.apis.apis_and_ops.apis_example) shows all of it: one
service bound to HTTP, gRPC and WebSockets, and one with no bindings.

<term id="service_kind">
A group of calls and notifications, declared as `name: service { … }`. Its body holds `|`
lines, [calls](#language.apis.apis_and_ops.call_kind) and
[notifications](#language.apis.apis_and_ops.notification_kind). An annotation on it
applies to all of its calls, as `@throws` above a service does. With
`implements = [other]` it has every call and notification of the other service.
</term>

<term id="call_kind">
An exchange that is answered: `create_refund(request: RefundRequest): call(Refund)`. Its
parameters are its inputs and its first argument is its
[result type](#language.apis.responses.result_type), short for `call(returns = Refund)`.
A call written `call`, without one, is answered with nothing once it's done. A
call stands in a service, or alone at any level of a file.
</term>

<term id="notification_kind">
A message that is sent and never answered: `log_view(id: String): notification`. The
sender doesn't learn whether it arrived or failed, so on every transport a notification is
a message of its parameters alone, without a
[result type](#language.apis.responses.result_type), errors or streamed parameters.
</term>

<term id="transport_annotation">
An annotation that bound a contract to a transport before `std/types@2`: `@http`, `@path`,
`@query`, `@header`, `@body`, `@proto`, `@field`, `@metadata`, `@proto.status`,
`@proto.reserved`, `@jsonrpc`, `@params`, `@jsonrpc.code`, `@sparrow`, `@tag`, `@id`,
`@sigil`, `@sparse`, `@retired`, `@sparrow.status`, `@ws` or `@server`.
</term>

<rule id="service_body" refs="system.checker">
<must>accept `|` lines, calls and notifications in a service's body, and report doesn't accept at any other child</must>
<example>a type declared inside a service reports "service doesn't accept type; it accepts call, notification"</example>
</rule>

<rule id="call_body" refs="system.checker">
<must>accept `|` lines and named [call examples](#language.apis.examples.call_example) in the body of a call or a notification</must>
</rule>

<rule id="call_prose_value" refs="system.checker">
<while>a call or a notification has only documentation</while>
<may>take it as a prose value</may>
<example>`get_refund(id: String): call(Refund) =| Returns one refund.`</example>
</rule>

<rule id="call_without_result" refs="system.checker">
<must>accept a call written `call`, with no [result type](#language.apis.responses.result_type), as a call that's answered with nothing once it's done</must>
<then>it's answered `204 No Content` over HTTP, `null` over JSON-RPC, `google.protobuf.Empty` over gRPC and `unit` over Sparrow</then>
</rule>

<rule id="notification_no_result" refs="system.checker">
<must>read a notification's arguments as its references alone, so a type written as its first argument is reported as a reference of the wrong kind</must>
<example>`log_view(id: String): notification(View)` reports `View` as a type where a notification takes references</example>
</rule>

<rule id="notification_throws_nothing" refs="system.checker">
<if>a notification declares errors with `@throws`</if>
<must>report notification throws at the `@throws`</must>
<then>whatever transport carries it, nobody answers it with an error</then>
<example>`@throws(Gone) log_view(id: String): notification` reports "log_view is a notification, which is never answered, so it can't throw"</example>
</rule>

<rule id="notification_no_stream" refs="system.checker">
<if>a parameter of a notification is a `Stream(T)`</if>
<must>report notification stream at the parameter</must>
<example>`log(lines: Stream(String)): notification` reports `log is a notification, a single message, so lines can't be a stream: make it a call`</example>
</rule>

<rule id="implements_conformance" refs="system.checker">
<while>a service names another in `implements`</while>
<must>read it as having every call and notification of the other, with the same parameters, result and errors, when its body declares none</must>
</rule>

<rule id="implements_conformance_mismatch" refs="system.checker">
<while>a service names another in `implements` and declares some of its calls or notifications</while>
<must>report implements mismatch at the service for each one it leaves out</must>
<then>report implements mismatch at each one it declares differently</then>
<example>a service `z` that implements `x` and declares some of `x`'s calls but not `m` reports "z implements x but doesn't declare m: declare every call and notification of it, or none to take them as they are"</example>
<example>`z.a(id: Int)` where `x.a` takes `id: String` reports `z.a differs from x.a, which z implements: it takes (id: Int), not (id: String)`</example>
</rule>

<rule id="transport_annotations_reported" refs="system.checker">
<if>a [transport annotation](#language.apis.apis_and_ops.transport_annotation) is written on a service, call, notification, parameter, type, member or error</if>
<must>report [transport annotation](#language.apis.apis_and_ops.transport_annotation) at it, naming what a binding writes in its place</must>
<then>each one is an entry of a binding, a [placement](#language.apis.params.param_placement), or a statement in a binding's body that names its target, as `field(Parcel.id, 1)`, `code(ParcelNotFound, NOT_FOUND)` or `server("https://parcels.example.com")`</then>
<example>`@path id: String` reports `@path binds the contract to a transport, which a binding does now: place the parameter in its http.binding entry, as id = path()`</example>
<example>`@sparrow.sparse` on `Note` reports `@sparrow.sparse binds the contract to a transport, which a binding does now: write sparse(Note) in a sparrow.facet`; `@tag` and `@sparrow.id` report that a facet numbers them in the order written</example>
</rule>

<rule id="contract_migration" refs="system.linter">
<if>a tree imports `std/types@1` and declares an `api` or an `op`</if>
<should>report contract migration at each one, with one fix for the whole tree that `heron fix` applies</should>
<then>the fix moves the imports of `std/types`, `std/apis` and the transport packages to their 2.0</then>
<example>`@field(1) id: String` on a member of `Parcel` becomes `field(Parcel.id, 1)` in `parcels_grpc`</example>
</rule>

<rule id="contract_migration_entries" refs="system.linter">
<if>a tree imports `std/types@1` and declares an `api` or an `op`</if>
<should>have the fix write `service` for `api`, `call(T)` for `op(T)`, `call` for `op(Null)`, and for `op()` a `notification` where it's one today, bound over JSON-RPC or Sparrow and not gRPC, and a `call` otherwise</should>
</rule>

<rule id="contract_migration_bindings" refs="system.linter">
<if>a tree imports `std/types@1` and declares an `api` or an `op`</if>
<should>have the fix remove the [transport annotations](#language.apis.apis_and_ops.transport_annotation) and write each api's bindings right after it, named `<api>_http`, `<api>_grpc`, `<api>_rpc`, `<api>_ws` and `<api>_sparrow`, with the annotations on types, members and errors as statements of the first binding of their transport</should>
</rule>

<rule id="contract_migration_facets" refs="system.linter">
<if>a tree imports `std/types@1` and declares an `api` or an `op`</if>
<should>have a facet's entries follow the method ids the annotations gave, and have its tags, TypeIds, reserved and retired ids go, since a v2 facet takes them in the order written</should>
</rule>

<rule id="calls_called_by_parameters" refs="system.interpreter">
<must>call a call by its parameters, as a func is called, through a binding that exposes it</must>
<then>`payments_http.create_refund(request = RefundRequest(…))` is sent over HTTP, and `payments.create_refund(…)` through the one binding of the run that exposes it, failing when more than one does</then>
</rule>

<rule id="calls_as_methods" refs="system.generator">
<while>a service has no [binding](#language.apis.transports.binding_kind)</while>
<must>generate it as an interface whose methods are its calls and notifications, with their parameters and [result types](#language.apis.responses.result_type)</must>
</rule>

<example id="apis_example" @display="The payments service">
```heron
import("std/http@2", "std/proto@2", "std/ws@2")

payments: service {
  @throws(RefundError)
  create_refund(request: RefundRequest): call(Refund) {
    | Creates a refund for a captured payment, subject to the [refund window](#window).

    partial_refund: example {
      request = RefundRequest(payment_id = "pay_123", amount = "40.00 EUR")
      returns = Refund(id = "re_1", payment_id = "pay_123", amount = "40.00 EUR")
    }

    too_late: example {
      request = RefundRequest(payment_id = "pay_old")
      throws = RefundWindowExpired
    }
  }

  list_refunds(payment_id: String, cursor?: String): call(Page(Refund))

  update_refund(id: String, changes: Patch(RefundRequest)): call(Refund)

  // One call, three protocols: server-sent events over HTTP, messages over a
  // WebSocket, and a server stream over gRPC.
  watch(payment_id: String): call(Stream(RefundEvent))

  // Streams both ways: a WebSocket here, a bidirectional stream over gRPC.
  support_chat(messages: Stream(ChatMessage)): call(Stream(ChatMessage))
}

payments_http: http.binding(payments, base_path = "/v1") {
  create_refund = post("/refunds", request = body())
  list_refunds = get("/payments/:payment_id/refunds", payment_id = path(), cursor = query())
  update_refund = patch("/refunds/:id", id = path(), changes = body())
  watch = get("/payments/:payment_id/refunds/events", payment_id = path())
}

payments_ws: ws.socket(payments) {
  watch = message(path = "/payments/:payment_id/events")
  support_chat = message(path = "/support/chat")
}

payments_grpc: proto.service<all_calls>(payments, "acme.payments.v1") {
}

// No bindings: an in-language interface whose calls are methods.
ledger: service {
  balance(payment_id: String): call(Money)
}
```
</example>
