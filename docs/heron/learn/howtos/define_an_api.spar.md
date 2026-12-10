<howto id="define_an_api" @display="Define an API with an example">
A `service` declares the calls it offers, each a `call` with typed parameters and a
result, and a binding says how they travel, such as an `http.binding` with a route per
call. Examples on a call are checked against its types, and the docs show each one as a
request and its response.

<step id="declare_types">
Declare the types the call takes and returns with `type`, and each error it can
return with `error`, its HTTP status first, as `error(404)`, and its message as its
`title`.
</step>

<step id="declare_the_op">
Declare the `service` with each call's parameters, its [result_type] and `@throws` for its
errors. Then bind it with an `http.binding(…, base_path = …)` right after it, an entry for
each call that has a route of its own, with its method and path, as `get_pet = get("/pets/:id")`.
A call with no entry has the default route, and the flag `<only>` leaves it out.
</step>

<step id="add_examples">
Give the call an `example` per case a reader needs to see: its parameters by name, and either
`returns` or `throws`.

<example id="pets_api" @display="An API with examples">
```sparrow
import("std/http@3")

Pet: type {
  id: String
  name: String
}

PetNotFound: error(404) {
  title = "No pet has the id {id}."
  id: String
}

pets: service {
  @throws(PetNotFound)
  get_pet(id: String): call(Pet) {
    | Returns one pet by its id.

    found: example {
      id = "p1"
      returns = Pet(id = "p1", name = "Rex")
    }

    missing: example {
      id = "p9"
      throws = PetNotFound(id = "p9")
    }
  }
}

pets_http: http.binding(pets, base_path = "/v1") {
  get_pet = get("/pets/:id", id = path())
}
```
</example>
</step>

<step id="check_and_publish">
Run ${heron.tools.cli.check.name}: an example with a field the call doesn't take, or a value of the
wrong type, is an error. Then run ${heron.tools.cli.generate.name} with the target `docs`; the
call's page shows each example as a `curl` call, a Heron call and the raw request,
with its response.
</step>
</howto>
