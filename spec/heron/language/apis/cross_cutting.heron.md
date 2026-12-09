# Cross-cutting annotations {#cross_cutting}

What holds for many calls at once, such as who may call them, how often, how their
results are paged and whether a retry is safe, is written as an annotation on the calls
or on their service. The standard packages declare none of these. A package declares the
ones its system needs, as ordinary annotations, and the tools pass them on as they're
written.

| Concern       | Written as, in a package of the system's own                       |
| ------------- | ------------------------------------------------------------------ |
| Auth          | `@auth(scopes = ["refunds:write"])` on a service or a call          |
| Rate limits   | `@rate_limit(per_minute = 60)` on a service or a call               |
| Pagination    | a `Page(T)` [result type](#language.apis.responses.result_type) and a `cursor?: String` parameter, placed with `cursor = query()` in an HTTP binding |
| Idempotency   | `@idempotent` on a call, with the key as a parameter placed with `header(…)`; a gRPC method's idempotency level is its `method(idempotency = …)` |

<term id="cross_cutting_annotation">
An annotation on a call or its service that isn't the call's errors or references:
`@throws`, `@touch`, `@see`, `@display`, `@doc` and `@lint` are the call's own, and every
other annotation is cross-cutting. A call's
[bindings](#language.apis.transports.binding_kind) say how it's sent.
</term>

<rule id="service_annotations_apply" refs="system.docs_generator">
<must>apply a cross-cutting annotation on a service to each of its calls, after the call's own</must>
</rule>

<rule id="shown_as_facts" refs="system.docs_generator">
<must>show each cross-cutting annotation of a call as a fact named after the annotation in sentence case, with its flags and arguments, or as `@name` when it has neither</must>
<example>`@rate_limit(per_minute = 60)` shows as "Rate limit" with `(per_minute = 60)`, and `@idempotent` as "Idempotent" with `@idempotent`</example>
</rule>
