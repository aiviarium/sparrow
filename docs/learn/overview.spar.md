<concept id="overview" @display="Sparrow at a glance">
Sparrow is a binary, bidirectional, streaming RPC protocol. Messages are CBOR, the primary
transport is WebTransport, with WebSocket as a fallback and a pipe binding for peers on one
machine, and the reference server is Go. Browsers can be full clients, but servers and
services call each other just as well, with no browser involved.

At session start the server sends a [schema](#sparrow.overview.terminology.schema) describing
its services and types. A schema is a set of [facets](#sparrow.schema.facet), each one plugin
or facility with its own types, services, methods and sigils. After that, every message
names its method by facet ID and method ID, structs travel as arrays by field tag, and enum
values as sigils, so a client that reads the schema can call services it was never compiled
against.

The spec has three layers:

- **The core protocol**: [encoding](#sparrow.encoding), [streams and transport bindings](#sparrow.streams),
  the [session lifecycle](#sparrow.session), the [schema model](#sparrow.schema),
  [RPC messages](#sparrow.rpc) and [status codes](#sparrow.status). It says nothing about
  authentication methods, HTTP endpoints or UI.
- **Profiles**, which bind the core to an environment: the [Sparrow Web Profile](#sparrow.web)
  for browsers, with tickets, cacheable schemas and [assets](#sparrow.assets), and the
  [Sparrow Hub Profile](#sparrow.hub), where a hub combines the facets of many nodes and
  forwards calls without decoding their payloads.
- **Companion**: [Sparrow Hub Administration](#sparrow.hub_admin), the interface through which
  a controller configures any hub.
- **Reaching facets**: [views](#sparrow.views), descriptions a stock renderer draws a facet
  from, which may embed [code](#sparrow.views.code) the facet brings, its own editors and
  commands, and [bridges](#sparrow.bridges), through which a hub hosts HTTP, JSON-RPC, gRPC and
  Connect and serves facets of servers that speak them. Sparrow defines no UI of its own.

To put a facet’s calls in a view, build a field journal with the
[seven core elements](#learn.view_elements) and explore the
[built-in enhancements](#learn.built_in_elements).

The [design note on the reference server](#sparrow.reference_server) describes how the Go
hub is built. It isn't part of the spec.

**Status: draft.** The spec is a working draft that is changing, and so are the test vectors.
This site follows commit `3028c7b` of the Sparrow repository.
</concept>
