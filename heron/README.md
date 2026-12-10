# Heron

The layer on the Sparrow language for writing down what a system does: the tool that checks a
spec, runs its tasks and builds its docs.

A Sparrow tree is plain text that a team reviews like code: rules, scenarios, APIs, data and
prose, in files that refer to each other. `heron` checks that the references hold and the
data has its types. It formats the files and lints the prose, and `heron run` runs the
tree's tasks. It also writes a documentation site with a page for each part of the tree, and an export of the
tree in Markdown for coding agents. The language server and the VS Code extension show the
same diagnostics while you edit.

This folder holds the `heron` binary, its standard packages, the docs theme and the VS
Code extension. The language itself (parser, checker, formatter, `fmt` and `check`) is in
Sparrow's Go module, [`go/lang`](../go/lang), which `heron` builds on. What Heron does is
specified in Sparrow, in [`spec/sparrow/heron`](../spec/sparrow/heron).

Heron is a draft, like the Sparrow spec. A release can still break a tree that checked
before, so pin the release a project uses.

## Install

On Linux or macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/aiviarium/sparrow/main/heron/scripts/install.sh | sh
```

The script installs the latest release to `~/.local/bin` after checking its SHA-256.
`HERON_VERSION=0.1.0` picks a release, which is what a project's CI should do. On Windows, take
`heron-windows-amd64.exe` from the [releases](https://github.com/aiviarium/sparrow/releases) and put
it on your `PATH` as `heron.exe`.

The standard packages are built in. A tree that imports packages from Git also needs `git`.
To build `heron` yourself, run `scripts/build.sh` in this folder (it needs Go) or
`go build ./cmd/heron`.

## Quick start

In an empty folder, write `index.spar`:

```sparrow
shopper: actor {{ Someone who buys from the shop. }}

checkout: section {
  | How a shopper pays for an order.

  total: term {{ The sum of an order's lines, with tax, in the order's currency. }}

  total_shown: rule(shopper) {
    must {{ see the order's [total](#checkout.total) before paying }}
  }
}
```

Then, in the folder:

```bash
heron check          # no output and exit 0: the tree checks
heron lint           # the lints and the prose checks
heron serve          # the docs at http://127.0.0.1:7340/docs/, following your edits
heron generate docs  # the same site as files, in .spar/docs/
```

[`examples/`](examples) has larger trees, such as `parcels`, one API served over HTTP, gRPC, Connect and Sparrow.
`scripts/spec-docs.sh` serves Heron's own docs from `../docs/heron`.

## Documentation

The documentation is at [aiviarium.github.io/sparrow/heron](https://aiviarium.github.io/sparrow/heron/),
the site Heron builds from its own spec. Its sources are [`docs/heron`](../docs/heron) and
[`spec/sparrow/heron`](../spec/sparrow/heron).

- [Getting started](https://aiviarium.github.io/sparrow/heron/heron_docs.learn.getting_started.html)
  installs `heron` and builds a first tree and its site.
- [How-to guides](https://aiviarium.github.io/sparrow/heron/heron_docs.learn.howtos.html) take one
  task each, from installing to giving agents the spec.
- The [agent export](https://aiviarium.github.io/sparrow/heron/agents/INDEX.md) is the spec as
  Markdown for coding agents, with [llms.txt](https://aiviarium.github.io/sparrow/heron/llms.txt).

## Contributing

See [`.github/CONTRIBUTING.md`](../.github/CONTRIBUTING.md) at the repository's root. A change to what
Heron does starts in `spec/sparrow/heron`, and the checks are `scripts/check heron`.

## License

Licensed under either of the [Apache License, Version 2.0](LICENSE-APACHE) or the
[MIT license](LICENSE-MIT), at your option. Contributions are licensed the same way.

The icons under [`std/site/icons`](std/site/icons) are from [Lucide](https://lucide.dev), under its ISC license.
