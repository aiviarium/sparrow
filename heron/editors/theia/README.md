# Heron for Eclipse Theia

From the repository root run `bun install --frozen-lockfile` and
`bun run --cwd heron/editors/theia build`. Set the hub’s `webDir` to
the absolute path of `heron/editors/theia/dist`. Serve that directory
at the hub origin alongside its HTTP bridge. Keep the generated licence
files with the build. Open the hub in a browser and sign in as usual.

Theia Core provides the application shell, resizable sidebar, view containers
and editor tabs. Its session stays in the browser. The hub provides sign-in,
data, and navigation. No IDE server, local workspace, or shell access is needed.

The browser and VS Code use the shell’s navigation planner and typed view
operations. Theia builds its areas from each caller’s navigation at runtime.
The browser reuses the shell’s page renderer and connection. The project
picker scopes future reads while open tabs retain the input they opened with.

Run `scripts/check ts shell` to build the workbench and test link identity,
navigation, scope, subscriptions, command inputs and the renderer.
