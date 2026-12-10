<tutorial id="getting_started" @display="Getting started">
Build the Go reference implementation, start a hub, and connect a node that dials in and one
the hub dials, in four steps. The module is `github.com/aiviarium/sparrow/go` and needs Go
1.24 or later.

<step id="build">
Clone the Sparrow repository and build the `sparrow` program in its `go/` directory. One
binary is the hub (`sparrow hub`), a controller for it (`sparrow admin`), an example node
(`sparrow echo`) and the client commands.

```sh
cd go
go build -o bin/ ./cmd/sparrow
```

To use the library from another module, `go get github.com/aiviarium/sparrow/go@latest`.
The module's release tags are named `go/vX.Y.Z`.
</step>

<step id="hub">
Write a small static configuration and start the hub. The static file holds listen
addresses, TLS (here a self-signed certificate), the data directory, a
[bootstrap administrator](#sparrow.hub_admin.facet.bootstrap_administrator) and an optional
static bearer token; everything else arrives through
[`sparrow.hub.admin`](#sparrow.hub_admin).

```sh
cat > hub.json <<'JSON'
{ "webtransport": "127.0.0.1:4433", "websocket": "127.0.0.1:4434", "selfSigned": true,
  "dataDir": "./data", "bootstrap": [{"principal": "user:admin", "credential": "change-me"}],
  "tokens": [{"token": "alice", "principal": "user:alice"}] }
JSON
bin/sparrow hub -config hub.json -addr-file addrs.json
```

The hub logs the certificate hash and its SPKI pin.
</step>

<step id="register">
Store the link credentials as secrets, start a node that waits to be dialed, and commit a
[document](#sparrow.hub_admin.document) that registers both nodes. The hub doesn't start nodes, so
whatever runs them, here a shell, starts them and registers them with the hub.

```sh
A="bin/sparrow admin -url https://127.0.0.1:4433/sparrow/wt -token change-me -cert-hash <hash>"
$A set-secret echo-link echo-credential
$A set-secret notes-link hub-credential
bin/sparrow echo -id notes -listen 127.0.0.1:5533 -credential hub-credential -key-file notes.key &
cat > doc.json <<'JSON'
{ "nodes": {"echo":  {"link": {"credential": "echo-link"}},
            "notes": {"link": {"dial": {"url": "https://127.0.0.1:5533/sparrow/node", "pin": "<hex>", "credential": "notes-link"}}}},
  "grants": [{"principal": "user:alice", "target": "echo", "level": "use"},
             {"principal": "user:alice", "target": "notes", "level": "use"}] }
JSON
$A commit -confirm-within 10000 -confirm doc.json
```

The node prints the URL and pin to put in its `dial` link. `-confirm` confirms the commit
over a new session, as [confirmation and rollback](#sparrow.hub_admin.configuration.confirmation)
recommends.
</step>

<step id="dial_in">
Start the second node, which dials in to the hub and presents its credential:

```sh
bin/sparrow echo -id echo -hub https://127.0.0.1:4433/sparrow/wt -hub-pin <pin> -credential echo-credential &
```

Both nodes' facets are now in the schema of every session that may see them.
`sparrow facets` and `sparrow describe FACET` show what the hub offers, and
`sparrow call FACET METHOD [JSON]` calls a method.
</step>
</tutorial>
