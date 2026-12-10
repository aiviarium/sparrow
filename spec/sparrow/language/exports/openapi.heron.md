# OpenAPI {#openapi}

An extra for outside tooling, like [OpenRPC](#language.exports.openrpc): an OpenAPI 3.1
document of each `http.binding` of the tree, generated on demand, which API explorers,
client generators and mock servers read. It is the document the hub's HTTP bridge serves
for the binding's facet ([OpenAPI](#sparrow.bridges.http.openapi)), so a server built from
the tree and a hub that bridges its facet describe it alike.

<rule id="openapi_target" refs="system.generator">
<must>write, for `sparrow generate openapi`, one OpenAPI 3.1 document per `http.binding`, as `.heron/openapi/<binding path>.json`, with the binding's servers, its routes and the [default mapping](#language.apis.transports.default_mapping)'s routes of the calls it has no entry for</must>
</rule>

<rule id="openapi_same_document" refs="system.generator">
<must>describe each route, its operation, parameters, bodies, responses, examples and schemas as the hub's [OpenAPI document](#sparrow.bridges.http.openapi) does for the binding's facet, with the paths relative to each server rather than to the facet's root</must>
</rule>
