<tutorial id="getting_started" @display="Getting started">
Install `heron`, write a first tree, check it and build its documentation site, in a few
minutes and four steps.

<step id="install">
Heron is one command, `heron`, with the checker, the formatter, the linter, the task
runner, the docs generator and the language server in it. [Install it](#learn.howtos.install),
then run ${tools.cli.help.name}: it lists the commands you have.
</step>

<step id="first_file">
Make an empty folder and write this as `index.heron` in it. The folder's
`index.heron` is where every command starts reading. Its `import(…)` brings in the
standard packages whose kinds the file uses: `rule`, `actor` and `term` from `std/spec`.
`section` doesn't need an import: it's part of the core.

<example id="first_tree" @display="index.heron">
```heron
import("std/spec@3")

shopper: actor {{ Someone who buys from the shop. }}

checkout: section {
  | How a shopper pays for an order.

  total: term {{ The sum of an order's lines, with tax, in the order's currency. }}

  total_shown: rule(shopper) {
    must {{ see the order's [total](#checkout.total) before paying }}
  }
}
```
</example>
</step>

<step id="check">
Run ${tools.cli.check.name} in the folder. It is silent and exits with status 0: the
tree checks. Now change `rule(shopper)` to `rule(shoper)` and run it again. It prints one
line, the file, line and [column](#sparrow.language.grammar.lexical.column), then the message ${sparrow.language.core_format.naming.errors.unknown_name.title}
with the closest name it found, and exits with status 1. Put the name back.
</step>

<step id="docs">
Run ${tools.cli.generate.name} with the target `docs`. It writes the documentation site under `.heron/docs/`;
open `.heron/docs/index.html` in a browser. The pages are plain files, so they open
from disk and can be published on any static host.

To edit the tree with a preview that follows as you type, [edit_in_vs_code].
</step>
</tutorial>
