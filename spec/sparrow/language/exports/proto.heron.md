# Protobuf {#proto}

An extra for outside tooling, like [OpenAPI](#language.exports.openapi): the `.proto` files of the
tree's `proto.service` bindings, generated on demand, so `buf`, `protoc` and the code generators built
on them read a Heron service as they read any protobuf package. Every name and number in them
is the one [gRPC and Connect](#language.apis.grpc) gives, the same the docs show.

<rule id="proto_target" refs="system.generator">
<must>write, for `sparrow generate proto`, one file per protobuf package of the tree's `proto.service` bindings, at `.heron/proto/` and then the package's path with its dots as folders and its last segment that isn't a version as the file's name</must>
<example>`acme.parcels.v1` is written to `.heron/proto/acme/parcels/v1/parcels.proto`</example>
</rule>

<rule id="proto_target_buf" refs="system.generator">
<must>write beside them a `buf.yaml` that lints with the `STANDARD` rules of `buf`</must>
</rule>

<rule id="proto_contents" refs="system.generator">
<must>write each file as `proto3` with its `package`, an import of each well-known type it uses, and every gRPC service of the package with its methods, their streams and idempotency levels</must>
</rule>

<rule id="proto_contents_types" refs="system.generator">
<must>write every message and enum the methods use, in the order they're first used, each with its docs as comments</must>
</rule>

<rule id="proto_lint_clean" refs="system.generator">
<must>write files that `buf build` compiles and `buf lint` passes with the `STANDARD` rules, but the package's version suffix, which is the author's</must>
</rule>

<rule id="proto_extra" refs="system.generator">
<must_not>generate the files unless asked for their target, or read them back</must_not>
<then>the tree stays the one source of the service</then>
</rule>
