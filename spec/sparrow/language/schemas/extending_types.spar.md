# Example: extending std/types from std/http {#extending_types}

Part of `std/types` infers its members: a type's body accepts `member`, a kind with
`typed = true`, so `amount: Money?` doesn't need a kind written. `std/http` then declares
a kind of binding whose entries are named after the calls of a `std/types` service, with
`entries_from` and `accept(binding = …)`, so a service and its binding read as one
vocabulary while HTTP is written in the binding.

<example id="std_types_schema" @display="Part of std/types">
```sparrow
// Part of std/types: members are inferred, and their : holds a type.
types: package(version = "2.0") {
  type: kind {
    accept(kind = member, infer = true)
  }

  member: kind(typed = true)

  service: kind {
    accept(prose)
    accept(kind = call)
    accept(kind = notification)
  }

  call(returns?: Any): kind {
    accept(prose)
    accept(kind = example)
  }

  notification: kind {
    accept(prose)
  }

  // An example sets its call's parameters as fields and states the outcome,
  // or is only text, as in example {{ … }}.
  example: kind(fields_from = call, modes = [structure]) {
    accept(prose)
    accept(binding = returns, max = 1)
    accept(binding = throws, max = 1)
  }
}
```
</example>

<example id="std_http_schema" @display="std/http">
```sparrow
import("std/schema@1")

http: package(version = "2.0", requires = ["std/types@2"]) {
  /// Binds a service's calls to routes: each entry is named after a call
  /// and says its method and route, as get_note = get("/notes/:id").
  binding(service: Ref(types.service), base_path?: String): kind(entries_from = service) {
    accept(binding = types.call, kind = route)
  }

  /// A method and route, with path parameters written :name.
  route(path: String): kind

  get: kind(extends = route)
  post: kind(extends = route)
  put: kind(extends = route)
  patch: kind(extends = route)
  delete: kind(extends = route)

  // Placements, named arguments of an entry that name a parameter.
  path: kind
  query: kind
  header(name?: String): kind
  body: kind
}
```
</example>
