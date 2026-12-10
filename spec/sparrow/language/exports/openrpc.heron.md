# OpenRPC {#openrpc}

An extra for outside tooling, like [OpenAPI](#language.exports.openapi): an OpenRPC document of
each `jsonrpc.binding` of the tree, with its [JSON-RPC methods](#language.apis.jsonrpc.jsonrpc_method), generated on
demand, which the OpenRPC playground, its client generators and its mock servers read.

<rule id="openrpc_target" refs="system.generator">
<must>write, for `sparrow generate openrpc`, one OpenRPC 1.3 document per `jsonrpc.binding`, as `.heron/openrpc/<binding path>.json`, with the binding's servers</must>
</rule>

<rule id="openrpc_methods" refs="system.generator">
<must>describe each method by its wire name with its params, by name or by position as its [params structure](#language.apis.jsonrpc.params_structure) says and the fields of a record placed with `params()` as the params, its result, none for a [notification](#language.apis.jsonrpc.jsonrpc_notification)</must>
</rule>

<rule id="openrpc_methods_errors" refs="system.generator">
<must>describe its errors with their codes through the binding and messages, and its [examples](#language.apis.examples.call_example) as pairings of params and result</must>
</rule>

<rule id="openrpc_schemas" refs="system.generator">
<must>describe every type the methods name as a JSON-Schema object under the document's components, with its docs as the description and its optional fields left out of `required`</must>
</rule>

<rule id="openrpc_extra" refs="system.generator">
<must_not>generate the document unless asked for its target, or read it back</must_not>
</rule>
