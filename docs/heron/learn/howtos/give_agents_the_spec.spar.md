<howto id="give_agents_the_spec" @display="Give an agent your spec">
An agent that builds or reviews your system reads the spec as plain files sized for
it: an index it loads first, then the one file its task needs. ${heron.tools.cli.agents.name} writes
those files from the same tree as your docs, so they never drift from it.

<step id="write_the_export">
Run `heron agents` in the folder of your tree. Among the agent files it writes is
`.agents/context/`: `INDEX.md`, which says what the product is, how to read the files and
what each file contains, with each file's size, and one Markdown file per area of the tree,
every requirement under a heading with its full id. Git ignores the files, so run
`heron agents` again after a clone or a pull.
</step>

<step id="point_the_agent">
The `AGENTS.md` block that `heron agents` writes tells the agent to read `.agents/AGENTS.md`
first, which leads into the context files. An agent that should know one part well gets a
[context pack](#heron.tools.agents.context.context_pack) instead: `heron agents --pack orders` writes
`.agents/context/packs/orders.md`, that part in full and one line for each thing it links.

<tip>`heron serve` serves the same files at `/agents/`, current with every edit, and
`heron generate docs` puts them in the site under `agents/`, with `llms.txt` at its root.</tip>
</step>

<step id="choose_what_it_reads">
To change what agents read, declare a lens named `agent` in your tree, written as
Markdown, as `std/site`'s is: its `hide` and `show` lists choose the kinds, and `budget`
the size each file is split at.

<example id="own_agent_lens" @display="An agent lens of your own">
```sparrow
import("std/site@2")

agent: lens {
  title = "Agents"
  format = LensFormat.MARKDOWN
  marks = false
  hide = [site.authored, example]
  budget = 4000
  prefix = "agents"
}
```
</example>
</step>
</howto>
