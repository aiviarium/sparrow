# go/webclient

The web client the hub serves at `/` and the desktop apps show in their window, embedded with `//go:embed` so
Go builds need no Node.

- `page/`: the sources: `index.html` (the boot page, its import map without the runtime's entries) and `host.js`
  (the hub's `window.sparrowHost` for plain browsers).
- `build.mjs`: builds `dist/` from `page/` and the three packages in `../../packages`, filling in the import map.
- `dist/`: **generated**. Never edit or commit it from a branch.

## Who writes `dist/`

`.github/workflows/web.yml` rebuilds `dist/` on every push to `main` and commits it when it changed. A pull request
that changes `dist/` fails the `dist` job in `ci.yml`; drop the change with
`git checkout origin/main -- go/webclient/dist`. CI jobs that embed the client (go, desktop, electron, browser)
build it first, so they test the client of their own commit.

Locally:

```sh
npm ci && npm run web                       # at the repository root: rebuild dist/ to try a Go build with it
git checkout -- go/webclient/dist            # and put it back before committing
cd desktop-electron && npm run dev           # or skip dist/ entirely: the Electron app on a live client
```

`node build.mjs --out <dir>` writes the same tree somewhere else; `npm run dev` uses that for `-web-dir`.
