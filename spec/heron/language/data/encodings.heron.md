# Encodings {#encodings}

A value has one model and several encodings. JSON is what `std/json` reads and writes, and
CSV what `std/csv` does.
Further wire formats are packages of their own. An encoding's options are statements of the
binding or [format](#language.data.formats) that writes in it, never annotations on the
contract's types, so one type can have several wire forms.

| Package     | Annotations and rules                                                                                     |
| ----------- | --------------------------------------------------------------------------------------------------------- |
| `std/json`  | Field names and casing with the statements `json.key(Type.member, "name")` and `json.keys(case)` in a binding or format |
| `std/csv`   | A header row naming the fields, and every cell a `String` |
| `std/cbor`  | [CBOR](#language.data.formats.cbor_mapping) in the forms CDDL states: `@cbor.array`, `@cbor.key` and `@cbor.tag` on a format's own types, and `cbor.keys(case)`, `cbor.deterministic()` and `cbor.as_array(Type)` statements |
| `std/proto` | [Field numbers](#language.apis.grpc.field_number) `@field(3)`, `@reserved(4, 5)`, wire encodings `@field<sint>` and `@field<fixed>`, and an enum's zero value, as [gRPC and Connect](#language.apis.grpc.types) maps each type. `api` and `op` map to services and methods, and `Stream(T)` to streaming |
| `std/xml`   | `@xml(attribute = true)`, element names, namespaces, and wrapped or unwrapped lists. Mixed content maps to prose bodies |

<section id="json">
`json.encode(value)` writes a value as JSON text and `json.decode(Type, text)` reads one
back as the type.

| Heron value                  | JSON                                  |
| ---------------------------- | ------------------------------------- |
| `String`, `Bool`, `null`     | a string, `true` or `false`, `null`   |
| `Int`, `Float`               | a number                              |
| `List(T)`, `Set(T)`          | an array                              |
| `Map(String, V)`, a record   | an object, keyed by member name       |
| `Timestamp`                  | an RFC 3339 string                    |

<rule id="json_encode" refs="system.interpreter">
<must>write a value as one line of JSON by the [table](#heron.language.markup.components.table), with a map's keys in sorted order and `<`, `>` and `&` written as themselves</must>
</rule>

<rule id="json_encode_errors" refs="system.interpreter">
<must>throw `std/json`'s `EncodeError` for a value JSON can't hold</must>
</rule>

<rule id="json_decode" refs="system.interpreter">
<must>read JSON text as a value of the type given, building records of declared types inside lists and maps, with numbers kept exact</must>
</rule>

<rule id="json_decode_errors" refs="system.interpreter">
<must>throw `std/json`'s `DecodeError` with the parser's message where the text isn't JSON or a list is expected and something else is found</must>
</rule>


<rule id="json_names" refs="system.interpreter">
<must>write and read each field of a record by its member's name as written</must>
<example>`json.encode(Position(line_number = 1))` is `{"line_number": 1}`, and a binding with `json.keys(camel)` sends the same value as `{"lineNumber": 1}`</example>
</rule>

<rule id="json_names_binding" refs="system.interpreter">
<must>write and read it in a binding or format by the names its `std/json` statements give: a `json.key(Type.member, "name")` statement's name, or else the name in the case `json.keys(case)` sets, `camel` for lower camel case</must>
</rule>

<rule id="json_annotations" refs="system.interpreter">
<must>apply the rest of `std/json`'s annotations when a value is written or read: a union's discriminator field, and 64-bit integers as strings</must>
</rule>
</section>

<section id="csv">
`csv.decode(Type, text)` reads rows of comma-separated values and `csv.encode(rows)` writes
them, for rows kept as files or answered by a service.

<rule id="csv_decode" refs="system.interpreter">
<must>read the first row as the field names and each row after it as a map from them to its cells, each a `String`, or a record of the type given</must>
<example>`csv.decode(List(Row), "name,size\nx,1\n")` is one `Row` with `name = "x"` and `size = "1"`</example>
</rule>

<rule id="csv_decode_errors" refs="system.interpreter">
<must>throw `std/csv`'s `DecodeError` with the parser's message where the text isn't CSV</must>
</rule>

<rule id="csv_encode" refs="system.interpreter">
<must>write a list of records or maps as a header row of every field any of them has, in sorted order, then a row for each, an absent field as an empty cell</must>
</rule>

<rule id="csv_encode_quoting" refs="system.interpreter">
<must>quote a cell as CSV does</must>
</rule>

<rule id="csv_encode_errors" refs="system.interpreter">
<must>throw `std/csv`'s `EncodeError` for anything else</must>
</rule>
</section>
