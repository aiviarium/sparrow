# Heron for Eclipse Theia

Both builds use the same Sparrow sign-in, project picker and view renderer.
The hub describes the areas, commands and collections at runtime. Pick a
project, then open **Explorer** (Ctrl+Shift+E) for its declared file roots.
Save with Ctrl+S. A revision conflict preserves your edits. Save a copy
before reopening the newer version. Use **Go to** for hub navigation and
F1 for the IDE command palette.

Both include Monaco, search, syntax highlighting for JavaScript, TypeScript,
JSON and Markdown, and the Sparrow and Heron language server. Opening a
`.spar` or `.spar.md` file starts the bundled WebAssembly server.
The language extension includes **Heron: Restart Language Server**.
Use Node 22, Bun and the Go version from the repository. Run the following
commands at the repository root. Builds fetch extensions from Open VSX and
verify the registry checksums. Keep the licences and notices with the build.

## Browser

```sh
bun install --frozen-lockfile
bun run --cwd heron/editors/theia build
```

Set the hub’s `webDir` to the absolute path of
`heron/editors/theia/dist/browser/lib/frontend` and `webIsolated` to true.
Serve only that directory alongside the hub’s HTTP bridge. With another
static host, use the same origin as the hub, serve `.wasm` as
`application/wasm` and send these headers for pages and workers.

```http
Cross-Origin-Opener-Policy: same-origin
Cross-Origin-Embedder-Policy: require-corp
```

Use HTTPS or localhost. The WebAssembly worker needs a secure, cross-origin
isolated page. Files in the browser's private storage stay with that origin
and browser profile. Clearing site data removes those files. In browsers
that allow it, **File → Open Local Folder** can open a folder you grant
access to. The browser build runs bundled web extensions. It has no
machine shell, extension installer or access to the hub's filesystem.

## Workspace

Use a dedicated Linux environment per user. Anyone who can unlock the IDE
has the workspace account's permissions, including its terminal. Install
Git, Python 3, make, a C++ compiler and Node with npm for native dependencies.
Install ripgrep for search and OpenSSL for the token. Run as the workspace
user and keep the build outside the folder you intend to edit.

```sh
bun install --frozen-lockfile
bun run --cwd heron/editors/theia build:workspace
export IDE_WORKSPACE="$HOME/projects"
export IDE_TOKEN_FILE="$HOME/.config/heron/workspace-token"
mkdir -p "$IDE_WORKSPACE" "$(dirname "$IDE_TOKEN_FILE")"
if [ ! -e "$IDE_TOKEN_FILE" ]; then
  (umask 077 && openssl rand -hex 32 > "$IDE_TOKEN_FILE")
fi
node heron/editors/theia/workspace.mjs
```

The service binds to 127.0.0.1 on port 3100 (override with `PORT`).
Forward the port privately and open the forwarded loopback address.
Paste the contents of the owner-only file in **Workspace token**.
The generated backend uses a private Unix socket. Launch it only through
`workspace.mjs`. Restarting invalidates the browser's workspace ticket.

To use a hub as well, set `SPARROW_HUB` to its HTTP(S) origin before
starting the service. **Connect to hub** signs in separately. The hub
needs the Web Profile with a WebSocket listener. For issuer sign-in,
register the forwarded loopback callback URL, including its port, with
the issuer. A hub bearer token also works. Signing out disconnects the
hub and closes its views and files. The local workspace remains open.

Trust a folder only if you trust its code. Use **Terminal → New Terminal**,
**Source Control**, **Run → Start Debugging** and **Extensions**. The build
includes Git, the TypeScript server and JavaScript debugger. Install
compatible extensions through Open VSX or **Extensions: Install from VSIX**.
Native language servers and tools run inside the workspace. Extensions that
require proprietary APIs, separate runtimes or their own webview hosts may
need additional setup. Theia application extensions are build dependencies.

Run `scripts/check ts shell` to check both builds and the shared renderer.
For a repeat build after downloading the same set of plugins, set
`HERON_SKIP_DOWNLOADS=1` to reuse the local copies.
