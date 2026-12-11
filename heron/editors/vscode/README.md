# Sparrow and Heron for VS Code

The Sparrow language and Heron in VS Code and the editors built on it, such as Cursor and
VSCodium: the language server's diagnostics, completion, hover, navigation, rename,
formatting and fixes, instant highlighting, and a live preview of the docs page of the node
under the cursor. It is also a client of Sparrow hubs: it lists their facets in the side bar
and draws their views in VS Code's own widgets and theme.

The language features are a client of `heron lsp`, so they never disagree with `heron check`
and `heron lint`. They need the `heron` binary; the hub client needs nothing but a hub.

## Install

The extension is built as a `.vsix` file; it isn't on a marketplace.

1. Get `heron.vsix`: the `vscode` job of the repository's CI uploads it as the `heron-vsix`
   artifact, or build it yourself (below).
2. In VS Code run **Extensions: Install from VSIX…** and pick the file, or run
   `code --install-extension heron.vsix` (`cursor` and `codium` take the same flag).
3. Put `heron` on your `PATH`, or set `heron.path` to it.

To build it, with Node 22, run `bun install` at the repository's root, then in `editors/vscode`:

```sh
npm run package   # writes heron.vsix
```

## Settings

| Setting      | Default | What it does                                                                 |
| ------------ | ------- | ---------------------------------------------------------------------------- |
| `heron.path` | empty   | The `heron` binary to run for the language server and the commands; empty runs `heron` from `PATH`. Changing it restarts the server. |
| `sparrow.hubs` | none  | The web addresses of the hubs the Sparrow side bar lists, in your user settings. `Sparrow: Add Hub…` and `Sparrow: Remove Hub` change it. |
| `sparrow.code.approve` | `ask` | Whether to run the code facets bring: `ask` before each new build, `always`, or `never`. |

When the binary can't be found, the extension says so with a button that opens the setting,
and stays stopped until you run **Heron: Restart Language Server**.

## Features

- **Languages.** `heron` for `.spar` files and `sparrow-md` for `.spar.md` prose files, with
  Heron's TextMate grammars, so a file is coloured before the server answers; the Heron
  code in a `sparrow-md` file's `heron` fences is Heron. Line comments, brackets,
  auto-closing pairs and folding are configured for both.
- **Language server.** `heron lsp --stdio`, started in the first workspace folder:
  diagnostics with their fixes as code actions, completion, hover, go to definition,
  references, rename, formatting, document symbols, folding and semantic highlighting.
- **Live preview.** **Heron: Open Preview to the Side** (also the preview button in the
  editor's title bar) shows the node under the cursor as its docs page shows it, from the
  server's `heron/preview` request, and follows your edits and the cursor. A render that
  fails shows its error above the last page. The webview runs under a strict content
  security policy: no network, and only its own script and stylesheet.
- **Commands.** **Heron: Check**, **Heron: Lint**, **Heron: Generate Docs** and
  **Heron: Generate…** (pick the targets; none runs them all) run `heron` as a task in the
  terminal. **Heron: Restart Language Server** restarts the server.
- **Hubs.** The **Sparrow** view of the activity bar lists the hubs you added (**Sparrow: Add
  Hub…**) and their facets, by title, with their versions and icons. Under a facet are the
  collections of its main view, and in them the things, drawn as tree items: the title, the
  subtitle or else the status and time, the summary as the tooltip, and an icon coloured by the
  status's tone. They stay up to date while the node is expanded. A thing's commands are
  inline buttons (the primary and the destructive one) and the **Actions…** menu; a
  confirmation is a modal, a form of one text or choice entry an input box or a quick pick.
  A facet, a thing or a link opens the view as an editor (the view's `actions` are in the
  editor's title); forms of more entries, records, content, metrics and notices are drawn in
  it with VS Code's colours, fonts and codicons. The editors are webviews under a strict content
  security policy: no network, only their own script and style; every call is made by the
  extension, over the hub's HTTP bridge, never by the webview. **Sparrow: Sign In** signs in as
  `sparrow login` does, with the hub's identity provider in your browser; the tokens stay in
  the editor's secret storage and are renewed before they run out, and **Sparrow: Sign Out**
  revokes the refresh token and forgets both. A hub that offers no sign-in is used without one.
- **Code facets bring.** A facet can bring its own editor, which a view embeds, and a module
  for VS Code. The extension asks before it runs either, for each hub and build (`Run`, or
  `Always`, which sets `sparrow.code.approve`). An editor runs in a sandboxed frame of the view's
  editor, in VS Code's theme, and makes its calls through the extension; a module runs in the
  extension host with the `vscode` API, so it can add commands, status bar items, editors and
  anything else an extension can.
- **VS Code for the Web.** The languages and grammars work in the browser; the commands that
  need the `heron` binary say they need the desktop editor, and the hub client is left out.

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
