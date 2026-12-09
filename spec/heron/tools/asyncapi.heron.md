# AsyncAPI {#asyncapi}

An AsyncAPI description of each service of a tree that has an HTTP or WebSocket binding,
generated on demand, is an extra for outside tooling. The docs stay the reference. The
description lets tools that read AsyncAPI, such as code generators and mock servers, read a
Heron service too.

<rule id="asyncapi_target" refs="system.generator">
<must>write, for `heron generate asyncapi`, one AsyncAPI 3.0 document per service of the tree that an `http.binding` or a `ws.socket` binds, as `.heron/asyncapi/<service path>.json`</must>
</rule>

<rule id="asyncapi_channels" refs="system.generator">
<must>describe each call and notification those bindings expose as a channel at its path, the binding's base path included, with a `send` operation whose message is its request body and a `receive` operation whose message is its response</must>
</rule>

<rule id="asyncapi_channels_streams" refs="system.generator">
<must>describe a stream's elements each as one message, and a socket's messages in both directions</must>
</rule>

<rule id="asyncapi_schemas" refs="system.generator">
<must>describe every type the calls and notifications name as a JSON-Schema object under the document's components, with its docs as the description, its optional fields left out of `required`, and its errors as messages of the operations that throw them</must>
</rule>

<rule id="asyncapi_extra" refs="system.generator">
<must_not>generate the description unless asked for its target, or read it back</must_not>
<then>it never drifts into a second source of truth</then>
</rule>
