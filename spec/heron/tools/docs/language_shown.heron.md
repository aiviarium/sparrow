# The language in the docs {#language_shown}

What the docs show of the [language](#sparrow.language): names, grammars, data formats and the pages of APIs.

## Names {#names}

<rule id="display_names" refs="system.docs_generator">
<must>show a node by its `@display` text when it has one, and otherwise by its name in sentence case, and keep a type's name and a name written in capitals as written</must>
</rule>

## Grammars {#grammars}

<rule id="grammar_view" refs="system.docs_generator">
<must>show each production with every name in its text linked to the production or token it names, and under each the productions that use it</must>
</rule>

<rule id="grammar_source" refs="system.docs_generator">
<while>a grammar names a `source`</while>
<must>fail the spec's grammar test unless the grammar's productions and tokens equal the source's</must>
</rule>

## Data formats {#formats}

<rule id="format_page" refs="system.docs_generator">
<must>give each format a page in the reference with its encoding, roots, statements, CDDL and the types its body declares, and list it on the page of every call whose result names one of its types</must>
</rule>

## APIs {#apis}

### Parameters {#params}

<rule id="names_carry_no_location" refs="system.docs_generator">
<must_not>read a parameter's [location](#sparrow.language.apis.params.param_location) from its name</must_not>
<instead>group a call's parameters by their placements in the binding shown, showing a parameter with none among the plain parameters, or as the body when it's the record of an HTTP route</instead>
<example>`note(id: String, body: String)` with `note = get("/notes/:id", body = query())` shows `body` as a query parameter, not as the request body</example>
</rule>

<rule id="header_name_default" refs="system.docs_generator">
<while>`header()` is written without a name</while>
<must>show the parameter as the header named after it</must>
<example>`key = header("Idempotency-Key")` travels as `Idempotency-Key`, and `key = header()` as `key`</example>
</rule>

### Responses and errors {#responses}

<rule id="service_errors_add" refs="system.docs_generator">
<must>add the errors of a service's `@throws` to each of its calls' own, the call's first</must>
</rule>

<rule id="extended_errors" refs="system.docs_generator">
<while>`@throws` names an error that others extend</while>
<must>read it as that error and the errors that extend it, each after the one it extends</must>
<example>`@throws(StoreError)` lists `StoreError` with 400, `NotFound` with 404 and `Conflict` with 409 when both extend `StoreError`</example>
</rule>

<rule id="responses_shown" refs="system.docs_generator">
<must>show a call's responses as its success, with the status of its entry when an HTTP binding exposes it, `200` unless the entry says otherwise or `204` when it has no result</must>
<then>a call with no [result type](#sparrow.language.apis.responses.result_type) doesn't show a success body, and a notification shows `202 Accepted` over HTTP and no response otherwise</then>
</rule>

<rule id="responses_shown_errors" refs="system.docs_generator">
<must>show each error it declares, with its status, and on a [negotiated route](#sparrow.language.apis.negotiation.negotiated_route) the route's `406` and `415`</must>
</rule>

<rule id="errors_union" refs="system.docs_generator">
<must>list as a [negotiated route](#sparrow.language.apis.negotiation.negotiated_route)'s errors those of all its entries, since a renderer can fail in ways the data call can't</must>
</rule>

<rule id="negotiation_errors" refs="system.docs_generator">
<must>list `NotAcceptable` (406) on a [negotiated route](#sparrow.language.apis.negotiation.negotiated_route) whose entries differ in what they answer, and `UnsupportedMediaType` (415) on one whose entries differ in what they take</must>
<then>`std/http` declares both, so scripts can catch them</then>
</rule>

### Streams {#streams}

<rule id="stream_directions" refs="system.docs_generator">
<while>a call streams its result, a parameter or both</while>
<must>show its messages by direction, client to server for a streamed parameter and server to client for a streamed result</must>
</rule>

<rule id="stream_directions_framing" refs="system.docs_generator">
<while>a call streams its result, a parameter or both</while>
<must>frame them as server-sent events over HTTP, as WebSocket messages on a socket, and as stream messages of the method over gRPC and Connect</must>
</rule>

<rule id="message_path_overrides" refs="system.docs_generator">
<while>an entry of a `ws.socket` sets `message(path = …)`</while>
<must>open that call's socket at the entry's path rather than the socket's</must>
</rule>

### Servers {#servers}

<rule id="servers_shown" refs="system.docs_generator">
<must>show each binding's [server URLs](#sparrow.language.apis.rpc.server_url) on the page of its service, beside the binding, and write the first server of the binding an example is shown through in its request and fill it into Try it in place of `$BASE_URL`</must>
</rule>

### Cross-cutting annotations {#cross_cutting}

<rule id="service_annotations_apply" refs="system.docs_generator">
<must>apply a cross-cutting annotation on a service to each of its calls, after the call's own</must>
</rule>

<rule id="shown_as_facts" refs="system.docs_generator">
<must>show each cross-cutting annotation of a call as a fact named after the annotation in sentence case, with its flags and arguments, or as `@name` when it has neither</must>
<example>`@rate_limit(per_minute = 60)` shows as "Rate limit" with `(per_minute = 60)`, and `@idempotent` as "Idempotent" with `@idempotent`</example>
</rule>

### Examples {#examples}

<rule id="examples_rendered" refs="system.docs_generator">
<must>show each example of a call as its request and its response with the status of its outcome</must>
</rule>

<rule id="examples_rendered_request" refs="system.docs_generator">
<must>write the request as a `curl` call, a Heron call through a binding and the raw HTTP request when an HTTP binding exposes the call</must>
</rule>

### Sparrow gateway {#gateway}

<rule id="gateway_view" refs="system.docs_generator">
<while>a facet has a `gateway("/sparrow/call")` statement</while>
<must>give each of its methods an HTTP view: a `POST` to the path, the facet's name and the method's</must>
</rule>

<rule id="gateway_view_body" refs="system.docs_generator">
<while>a facet has a `gateway("/sparrow/call")` statement</while>
<must>take the input as JSON, newline-delimited JSON for a stream, and the HTTP status Sparrow's gateway derives from the code, with curl examples and Try it</must>
<example>`getNote` of `acme.notes` is `POST /sparrow/call/acme.notes/getNote`</example>
</rule>
