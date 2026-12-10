# Sparrow {#sparrow}

An extra for outside tooling, like [Protobuf](#language.exports.proto): the tree's [Sparrow facets](#language.apis.sparrow.sparrow_facet)
and [interfaces](#language.apis.sparrow.sparrow_interface), generated on demand, as the canonical
CBOR a Sparrow peer publishes and hashes, so a server built on Sparrow's reference library serves a
Heron service as its facet binds it, and a client checks it against the facet hash the docs show.
Every name, id and tag in them is the one [Sparrow](#language.apis.sparrow) gives.

<rule id="sparrow_target" refs="system.generator">
<must>write, for `sparrow generate sparrow`, each facet of the tree, every [default facet](#language.apis.sparrow.projection.default_facet) included, as `.heron/sparrow/<facet>.sparrow`, the facet's canonical CBOR, beside `<facet>.json`, each `sparrow.interface` and [service interface](#language.apis.sparrow.interfaces.service_interface) as `<interface>.interface.sparrow` and `<interface>.interface.json`, and every facet together, as Sparrow's `schema` document, as `schema.sparrow` and `schema.json`</must>
<example>`acme.notes` is written to `.heron/sparrow/acme.notes.sparrow`</example>
</rule>

<rule id="sparrow_contents" refs="system.generator">
<must>write each `.sparrow` file in Sparrow's Core Deterministic encoding of the canonical facet, interface or `schema` document, without the self-described CBOR tag, and the file's bytes decode to it and hash to the hash the docs show</must>
</rule>

<rule id="sparrow_json" refs="system.generator">
<must>write each facet's or interface's JSON as its name, version and hash in hex, its services with their methods' ids, shapes, inputs, outputs, error sigils and flags</must>
</rule>

<rule id="sparrow_json_types" refs="system.generator">
<must>write its types by TypeId with their fields by tag, [tombstones](#language.apis.sparrow.tombstone) marked, its sigils and its retired ids</must>
</rule>

<rule id="sparrow_json_schema" refs="system.generator">
<must>write `schema.json` as the document's name, version and hash in hex and its facets with their ids and hashes</must>
</rule>

<rule id="sparrow_assets" refs="system.generator">
<must>write, for a facet with [view assets](#language.apis.sparrow.descriptions), its manifest and each view asset as `.heron/sparrow/assets/<hash>`, the hash in hex, each file's bytes the asset's</must>
<then>a hub whose `assetsDir` is that folder serves them, since it finds a file by the hash of its contents</then>
</rule>

<rule id="sparrow_lock" refs="system.generator">
<must>write `sparrow.lock` beside the tree's entry file, adding each facet's JSON where the lock has no entry for its version, and keeping an entry while the facet's version stays the same, as [releases](#language.apis.sparrow.releases) says</must>
<then>committed with the tree, the lock records what peers of each released version read, and the checker compares the facet with it</then>
</rule>

<rule id="sparrow_extra" refs="system.generator">
<must_not>generate the files unless asked for their target, or read them back, apart from `sparrow.lock`, which the checker reads</must_not>
<then>the tree stays the one source of the facet</then>
</rule>

<example id="sparrow_lock_example">

The lock after generating the notes facet of [the example](#language.apis.sparrow.sparrow_example),
cut to one type and one method:

```json
{
  "//": "Written by sparrow generate sparrow: each facet as released, which the checker compares the facet with. A facet's entry is kept while its version stays the same.",
  "facets": [
    {
      "name": "acme.notes",
      "version": "1.0.0",
      "hash": "01…",
      "services": [
        {"id": 0, "name": "Notes", "methods": [
          {"id": 0, "name": "getNote", "shape": "unary", "input": "GetNoteInput", "output": "Note", "errors": [64], "flags": ["idempotent"]}
        ]}
      ],
      "types": [
        {"id": 64, "kind": "struct", "name": "Note", "fields": [
          {"tag": 0, "name": "id", "type": "string"},
          {"tag": 3, "name": "pinned", "type": "bool", "optional": true, "removed": true}
        ]}
      ],
      "sigils": [{"id": 64, "name": "NoteNotFound", "kind": "error"}]
    }
  ]
}
```

</example>
