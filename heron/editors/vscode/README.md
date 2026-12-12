# Sparrow and Heron for VS Code

The Sparrow language and Heron in VS Code and the editors built on it, such as Cursor and
VSCodium: the language server's diagnostics, completion, hover, navigation, rename,
formatting and fixes, instant highlighting, and a live preview of the docs page of the node
under the cursor. It is also a client of Sparrow hubs. Choose a project in the Activity Bar
and open its resources, conversations and jobs in VS Code.

The language features are a client of `heron lsp`, so they never disagree with `heron check`
and `heron lint`. The extension carries that server as WebAssembly, so nothing else needs
installing: not on the desktop, not in the browser. Only the commands that run `heron` in a
terminal need the binary. The hub client needs nothing but a hub.

## Install

The extension is built as a `.vsix` file; it isn't on a marketplace.

1. Get `heron.vsix`: the `vscode` job of the repository's CI uploads it as the `heron-vsix`
   artifact, or build it yourself (below).
2. In VS Code run **Extensions: Install from VSIX…** and pick the file, or run
   `code --install-extension heron.vsix` (`cursor` and `codium` take the same flag).
   VS Code installs the extension it depends on, **WebAssembly Execution Engine**
   (`ms-vscode.wasm-wasi-core`), from the marketplace; where there is none, install it
   from its own `.vsix` first.
3. Nothing else: the language server is in the extension. To run a `heron` of your own
   instead, set `heron.path` to it; the commands that run `heron` use that binary, or
   `heron` from `PATH` when it is empty.

To build it, with Node 22, run `bun install` at the repository's root, then in `editors/vscode`:

```sh
npm run package   # writes heron.vsix
```

### Give a hub its own Activity Bar icons

The standard package shows live navigation under **Places**. VS Code takes
Activity Bar icons and separate collapsible views from an extension's manifest.
To publish a package with those contributions, use the hub's OpenAPI document
and its `sparrow.views` navigation response (`{ "nodes": [...] }` or the array).
Run these commands in the same directory as the standard build.

```sh
npm run build
node package-navigation.mjs openapi.json navigation.json --list
node package-navigation.mjs openapi.json navigation.json team.vsix --panel acme.builds:pipeline
```

`--list` prints the native view IDs and their source nodes for both hub and
project navigation. The optional `--panel facet:node` puts that node's area
in the panel. Every other area gets an Activity Bar icon. The project picker
and its pages stay in **Projects**. A section with a list or nested places has
its own collapsible view. Use **Open View** in its header for the full page.

The command stages a copy and leaves the installed extension alone. Use
declarations whose titles can be distributed with the package. The package
includes the contributions and icons, never the input documents or caller's
data. At runtime the connected hub determines the available places, entries
and actions. New areas or sections appear under **Places** immediately.

## Settings

| Setting      | Default | What it does                                                                 |
| ------------ | ------- | ---------------------------------------------------------------------------- |
| `heron.path` | empty   | A `heron` binary to run as the language server in place of the one the extension carries, and for the commands; empty runs the carried server, and `heron` from `PATH` for the commands. Changing it restarts the server. |
| `sparrow.hubs` | none  | The hub addresses listed under **Hubs**. `Sparrow: Add Hub…` and `Sparrow: Remove Hub` change this user setting. |
| `sparrow.code.approve` | `ask` | Whether to run the code facets bring: `ask` before each new build, `always`, or `never`. |
| `sparrow.window` | none  | Set in the workspace file of a window that was opened on a place of a hub (`{ "hub": "…", "at": "…" }`): the hub and location the window belongs to. The extension writes it; **Sparrow: Open Files in New Window** makes such a window. |

When the carried server can't start, or `heron.path` names a binary that can't be found, the
extension says so with a button that opens the setting, and stays stopped until you run
**Heron: Restart Language Server**.

## Features

- **Languages.** `heron` for `.spar` files and `sparrow-md` for `.spar.md` prose files, with
  Heron's TextMate grammars, so a file is coloured before the server answers; the Heron
  code in a `sparrow-md` file's `heron` fences is Heron. Line comments, brackets,
  auto-closing pairs and folding are configured for both.
- **Language server.** `heron lsp --stdio`, carried in the extension as a WebAssembly module
  (`dist/heron-lsp.wasm`, about 23 MB, built from `cmd/heron-lsp` for Go's WASI target) and
  run by `ms-vscode.wasm-wasi-core`, which mounts the workspace's folders for it, virtual
  ones too: diagnostics with their fixes as code actions, completion, hover, go to
  definition, references, rename, formatting, document symbols, folding and semantic
  highlighting. It starts in under a second. It can't run Vale, so prose lints
  that need it appear only with `heron.path` set to a native `heron`.
- **Live preview.** **Heron: Open Preview to the Side** (also the preview button in the
  editor's title bar) shows the node under the cursor as its docs page shows it, from the
  server's `heron/preview` request, and follows your edits and the cursor. A render that
  fails shows its error above the last page. The webview runs under a strict content
  security policy: no network, and only its own script and stylesheet.
- **Commands.** **Heron: Check**, **Heron: Lint**, **Heron: Generate Docs** and
  **Heron: Generate…** (pick the targets; none runs them all) run `heron` as a task in the
  terminal. **Heron: Restart Language Server** restarts the server.
- **Projects.** Open **Projects** in the Activity Bar and use **Sparrow: Add Hub…**.
  Sign in if the hub asks. In an empty window, choose a project with files to
  open its virtual workspace. Its folders appear in Explorer and its pages in
  **Projects**. Click **Sparrow** at the lower left and choose **Switch Project…**,
  or use the swap arrows in **Projects**. A switch reuses an idle window. With
  a terminal, unsaved changes or an open webview, it opens a separate window.
  In a local workspace or when starting with a project without files, the
  sidebar switches in place. Click the project name in the status bar to switch.
  The **Projects** menu lets you pin a project or open its own workspace.
  In a view, click the name above the title for its overview or sibling projects.
- **Places.** Open a hub's area in the Activity Bar or under **Places**.
  Expand a collection to see its entries and creation commands. Open an
  entry for details or the collection for its full page. Choosing a project
  shows its own sections alongside the other hub areas. To leave an in-place
  selection, click the project name in the status bar and choose **All resources**.
- **Messages.** When a project offers channels, click one to open its conversation.
  Opening a channel or following a link leaves its unread count alone.
  Use **Mark read** to acknowledge the messages shown.
- **Jobs.** Open a job in the project's queue to
  follow its progress. For jobs with a live log, **Show Job Output** follows the
  same log in **Output**. Closing a view leaves the job running.
- **Hubs.** Choose **Hubs** in the Activity Bar to browse the full navigation and
  collections. **Facets** lists the services you can open,
  grouped by interface. The entries under an expanded collection update as its data changes.
  Use an entry's inline buttons or **Actions…** to act on it. Open a place to see its views
  in an editor, with the trail at the top and the view's commands beside the title. A simple
  dialog uses an input box or a quick pick. Longer forms open in the editor and can have
  several steps.
  The editors are webviews under a strict content
  security policy: no network, only their own script and style; every call is made by the
  extension, over the hub's HTTP bridge, never by the webview. **Sparrow: Sign In** signs in as
  `sparrow login` does, with the hub's identity provider in your browser; the tokens stay in
  the editor's secret storage and are renewed before they run out, and **Sparrow: Sign Out**
  revokes the refresh token and forgets both. A hub that offers no sign-in is used without one.
- **Files.** A facet that implements `sparrow.files` is a file system, `sparrow://<hub>/<facet>/<path>`,
  and VS Code opens it as any folder: the explorer, search, editors, saving, creating, renaming
  and deleting, and watching, so an open file follows a change made elsewhere. A facet's files
  are in **Hubs** too. **Open Files in New Window** opens a window on them with the
  facet's name, **Add Facet Files to Workspace** adds them to the folders you have. A hub that
  needs a login asks to sign in on the first use, and one you haven't added asks to be added.
  For a text download linked to a versioned file, choose **Open Current File** to edit,
  **Open Read-Only Revision** to inspect the download or **Compare with Current File**
  to see the differences. With revision checks, a conflicting save leaves the draft
  open and the newer file untouched.
- **Links and windows.** **Open as Workspace** opens a workspace with its own sidebar and folders.
  **Switch Workspace…** moves between sibling workspaces in the same window.
  **Sparrow: Go to…** finds a place or a loaded collection entry.
  **Sparrow: Copy Link** copies `vscode://aiviarium.heron/open?hub=…&at=…` for a facet or the
  view in the editor, and **Sparrow: Open Link…** (or opening that link anywhere) takes you to
  the place: the view opens in the editor, after asking to add a hub the settings don't list.
- **Code facets bring.** A facet can bring its own editor, which a view embeds, and a module
  for VS Code. The extension asks before it runs either, for each hub and build (`Run`, or
  `Always`, which sets `sparrow.code.approve`). An editor runs in a sandboxed frame of the view's
  editor, in VS Code's theme, and makes its calls through the extension; a module runs in the
  extension host with the `vscode` API, so it can add commands, status bar items, editors and
  anything else an extension can. Both can call any facet the person can, with streams and
  bytes ([below](#code-a-facet-brings)).
- **VS Code for the Web.** The languages, the grammars, the language server and the preview
  work in the browser, with the same module in a worker (the page must be cross-origin
  isolated, as vscode.dev is); the commands that run the `heron` binary say they need the
  desktop editor, and the hub client is left out.

## Code a facet brings

A facet's `sparrow.web` asset is one HTML document that runs in a sandboxed frame of a view's
editor (the view's `embed` names it); its `sparrow.module` asset is an ES module for VS Code
(`meta.hosts` lists `vscode`) that exports `activate(bridge, vscode)` and returns what to
dispose of. Both ask the extension for what they need through one bridge, and the extension
makes the calls as the person who is signed in: code can call every method of every facet that
person can call, and holds no credential. A call is `bridge.call(method, input, facet)`, with
the facet's own as the default and `input` in the JSON form of the method's input; it answers
the result. The other requests are `open({ facet, view, input })`, `notify({ text, tone })`,
`getState()` and `setState(state)` (kept for the hub, the facet and the asset), `context()` for
where the code runs and its theme, and `on('theme' | 'context', handler)`, which returns what
to dispose of.

In VS Code an approved module can use `bridge.registerCommand(id, run, options)` to share
one command across hubs. The handler gets `{ hub, facet, view?, input? }` from an explicit
target or the active editor for `options.view`. A hub alone selects that hub's handler.
A command with a title appears in **Sparrow: Facet Commands…**. Add an `entry` predicate
to offer it on matching rows in Resources instead. The row must open this facet's named
view with a typed input. Check the record again before acting on it.

```js
export function activate(bridge) {
  return bridge.registerCommand('acme.notes.preview', async ({ input }) => {
    if (input) await bridge.open({ view: 'preview', input: input.value })
  }, { title: 'Preview Note', view: 'note', entry: note => note.published === true })
}
```

**Calls of any other shape** are made with `bridge.stream(method, input, facet)`, which returns
the call at once: a server stream, a client stream, a bidirectional one, an upload, a download,
and a method whose input has a `sparrow.ByteStream` field (a TCP connection as bytes both
ways, a terminal session).

| On the call | |
| --- | --- |
| `for await (const item of call)` | The output's items. Leaving the loop cancels the call. |
| `call.send(value)` | An item of the input stream. |
| `call.write(path, bytes, fin?)` | Bytes of an input byte stream, found by the JSON pointer of its field in the input (`/data`), or `''` where the whole input is bytes; `fin` ends that stream. The bytes are copied. Returns a promise that settles once the call's credit has let them go, and rejects where the call is over. |
| `call.close()` | Ends the input: its items, and each byte stream not yet ended. |
| `call.ondata = (path, bytes, fin) => ...` | The output's bytes, at the pointer of their field, or `''` where the whole output is bytes. What came before it was set is handed to it at once. |
| `call.done` | A promise of the end: the result where the output is a single value, else nothing, or the error the call failed with. |
| `call.cancel()` | Ends the call both ways; `done` then settles without an error. |

Bytes are `Uint8Array`s both ways. What the code writes is kept in order, and each write waits
for the call's credit: code that writes faster than the facet reads is slowed, never cut off,
and awaiting each write keeps it to one chunk ahead. A call the facet refuses, or that fails
later, rejects `done` and the iteration with the problem's title. Every call ends when the
editor, or the module, ends.

The extension makes a `stream` over a Sparrow session of its own, signed in as the person with
the access token of the login, as the hub's Web Profile connects one. It opens the session when
the first call needs it, renews it with the login, and lets it go at sign-out; `call` and the
rest stay on the hub's HTTP bridge. The input and output are in the JSON form of the method's
types, with the names the HTTP bridge uses, and their byte streams go at the JSON pointer of
their field. A method whose result holds byte streams inside it, as a field of a unary result,
is refused with an error; the bytes of an output that is bytes (`call(Bytes)`) or a stream of
items are carried. The hub needs its Web Profile on, as any Sparrow client of the web does.

A terminal session, as a module adds it:

```js
export function activate(bridge, vscode) {
  const open = bridge.registerCommand('acme.shells.open', () => {
    const out = new vscode.EventEmitter()
    const text = new TextDecoder()
    let call
    vscode.window.createTerminal({
      name: 'Shell',
      pty: {
        onDidWrite: out.event,
        open() {
          call = bridge.stream('shell', { command: 'sh' }, 'acme.shells') // shell(ShellOpen): call(Bytes), ShellOpen { command, data: sparrow.ByteStream }
          call.ondata = (_path, bytes) => out.fire(text.decode(bytes, { stream: true }))
          call.done.then(() => out.fire('\r\n[ended]\r\n'), (e) => out.fire(`\r\n${e.message}\r\n`))
        },
        handleInput: (data) => call.write('/data', new TextEncoder().encode(data)),
        close: () => call?.cancel(),
      },
    }).show()
  }, { title: 'Open Shell' })
  return { dispose: () => open.dispose() }
}
```

A web asset reaches the bridge through JSON-RPC 2.0 over `postMessage`, which
`@aiviarium/sparrow-client/code` speaks for it: bundle it into the document. `connect()` asks
`initialize` and returns the same bridge a module gets, with `resize(height)` as well and the
call object as above (`on('theme')` and `on('context')` tell VS Code's theme and the item at
hand as they change). For a library that takes a `WebSocket`, `socketOf(call, input = '',
output = input)` is a stand-in for one over a call's bytes: open as soon as it is made, `send`
writing at the `input` pointer, the output at the `output` pointer arriving as `message`
events (`ArrayBuffer`s, or `Blob`s until `binaryType` is set), and a `close` event when the call
ends. noVNC takes it unmodified, to show a desktop:

```js
import { connect, socketOf } from '@aiviarium/sparrow-client/code'
import RFB from '@novnc/novnc/lib/rfb' // MPL-2.0: bundled with the asset, with its notices

const bridge = await connect()
const call = bridge.stream('connect', { port: 5900 }) // connect(PortConnect): call(Bytes), PortConnect { port, data: sparrow.ByteStream }
const rfb = new RFB(document.body, socketOf(call, '/data', ''))
rfb.addEventListener('disconnect', () => call.cancel())
```

The bridge's messages are the services `code_bridge` and `code_events` of
`spec/sparrow/views/bridge.spar`, and the rules the extension follows are
`sparrow.views.code.bridge_section` and `sparrow.views.code.channels`. A webview passes the bytes
as typed arrays, which VS Code moves between the extension and the webview as binary buffers.

To read the whole docs site live, run `heron serve` in the tree's folder and open the
address it prints; a reload shows your latest saved edits.

## Development

```sh
bun install                                 # at the repository root, once
npm run typecheck
npm test                                    # unit tests, no VS Code needed
npm run test:web                            # the browser extension, in headless Chromium
HERON_BIN=/path/to/heron xvfb-run -a npm run test:e2e
```
`scripts/ci.sh vscode` runs the same under `xvfb-run` where it is installed, and skips the
end-to-end suite where it isn't, so no VS Code window opens on your desktop.

`npm run test:e2e` downloads VS Code with `@vscode/test-electron`, opens a copy of
`test/fixture/tree` and checks diagnostics, hover, completion, the preview and a restart
against the real `heron lsp`. The grammars are copied from `grammar/textmate` at build time,
where `go run ./internal/tools/textmate/write` publishes them.

The webviews draw VS Code's icons with the codicon font of `@vscode/codicons`, which is
Copyright (c) Microsoft Corporation, under CC BY 4.0; see `THIRD_PARTY_NOTICES.md`.
