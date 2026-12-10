<feature id="mcp" @display="MCP" refs="tools.tools_agree">
The Model Context Protocol server `heron mcp` and the commands of `heron query` give an
[implementer](#actors.implementer) agent the checked tree as tools: find the spec sections for a
file or a task, read a node with its rules, check the tree, look up a term, see what a change
touches and read a workflow's plan. Both fronts call one [query layer](#tools.mcp.query_op), so
they answer the same facts.

<term id="query_op">
One of the five query operations both fronts offer, `search`, `read`, `check`, `term` and
`impact`. Each takes the inputs its rule names and returns the result there, as the MCP
server's structured content and as the `heron query` command's JSON.
</term>

<term id="next_cursor">
The decimal offset of the next item of a paged result, returned as `next_cursor` when more
remain; a paged operation's `cursor` input starts from it.
</term>

<rule id="one_query_layer" refs="system.server">
<must>answer every operation from one shared query implementation over the checked tree, used by `heron mcp` and `heron query`, and return its structs. Both never disagree.</must>
</rule>

<rule id="recheck_on_change" refs="system.server">
<while>a file of the tree, or of a package it imports, has changed by size or modification time since the last check</while>
<must>check the tree again before answering, reusing the session's memo, and never answer from facts of the earlier check</must>
</rule>

<rule id="search_op" refs="system.server">
<must>take `query`, an optional `kind` and `file`, a `limit` of 10 by default and a `cursor`, and return `hits`, each with the node's [stable id](#tools.agents.context.stable_id), kind, title, line, file and position, and `next_cursor` when more remain</must>
<then>an agent finds a node by its id, a term, its title or a word of its prose, or finds the sections for a source file</then>
</rule>

<rule id="read_op" refs="system.server">
<must>take an `id` and return the node as `markdown`, with its `refs` and the nodes that `referenced_by` names, and for a rule a `checklist`</must>
<then>an agent reads the [context pack](#tools.agents.context.context_pack) of a feature, part or section, or the agent-export lines of another node, and compares its code against the rule</then>
</rule>

<rule id="check_op" refs="system.server">
<must>take optional `paths`, a `limit` of 50 by default and a `cursor`, and return the diagnostics `heron check` reports, those under the paths alone when given, errors first, each with `file`, `line`, `col`, `severity`, `code` and `message`</must>
</rule>

<rule id="term_op" refs="system.server">
<must>take a `name` and return the term's id, term, [aliases](#sparrow.language.data.values.alias) and definition, or the five closest names when no term or [alias](#sparrow.language.data.values.alias) has the name</must>
</rule>

<rule id="impact_op" refs="system.server">
<must>take an `id` or a `file` and return the nodes that `referenced_by`, `covered_by`, `implemented_by` and `surfaces` name</must>
<then>an agent knows what a change to a node or file touches before it changes it</then>
</rule>

<rule id="workflow_op" refs="system.server">
<must>take an optional `name`, and without one return the name and description of each workflow, and with one return that workflow's [plan](#tools.workflows.workflow_plan) as structured content and as short text, one line per step</must>
<then>the tool's description is `Call to read a Heron workflow's roles, steps and gates before running it.`</then>
</rule>

<rule id="search_score" refs="system.server">
<must>score a hit by a deterministic rule with no index file: an exact [stable id](#tools.agents.context.stable_id) 100, an id ending in the query's name 80, a term name or [alias](#sparrow.language.data.values.alias) equal to the query 70, a title containing it 40</must>
</rule>

<rule id="search_score_prose" refs="system.server">
<must>score each word of the query in the node's own prose 5 up to 30</must>
<then>the same query returns the same order on every run, ties in the order of the tree</then>
</rule>

<rule id="search_by_file" refs="system.server">
<when>`search` is given a `file` instead of a `query`</when>
<must>return the nodes the std/impl projects say they implement for it: the projects whose `path` contains the file, narrowed by their `paths` patterns</must>
<then>an agent that starts from a source file finds the features and rules written for it</then>
</rule>

<rule id="read_checklist" refs="system.server">
<while>the node `read` names is a rule</while>
<must>return a checklist of its strength and text, each `when`, `while`, `if`, `then` and `instead`, and each example, one line each, besides the Markdown</must>
</rule>

<rule id="paging" refs="system.server">
<must>return the first `limit` items from the `cursor`, a decimal offset that starts at 0, and `next_cursor` with the offset of the next item when more remain</must>
</rule>

<rule id="not_found_suggestions" refs="system.server">
<if>an operation names an id, a term or a file that resolves to nothing</if>
<must>answer not found with up to five nearest names, ranked by common prefix and then edit distance</must>
</rule>

<rule id="answers_without_check" refs="system.server">
<while>the tree has errors</while>
<must>still answer `search`, `read`, `term` and `impact` from what resolved, and mark each result `tree_checks: false`</must>
</rule>

<rule id="mcp_tools" refs="system.server">
<must>offer the tools `search`, `read`, `check`, `term`, `impact` and `workflow` on the server named `heron`, each with a typed [JSON Schema](#sparrow.language.schemas.kinds.schema) for its inputs and a description saying when to call it</must>
</rule>

<rule id="mcp_tools_result" refs="system.server">
<must>return its result as structured content and as short text</must>
</rule>

<rule id="mcp_sdk" refs="system.server">
<must>speak the Model Context Protocol through the official Go SDK's `mcp` package, the latest release, and not write the protocol itself</must>
<then>the server follows the protocol's changes without a copy of its wire format in this repository</then>
</rule>

<rule id="no_resources_yet" refs="system.server">
<must_not>serve resources, prompts or sampling, or a transport other than standard input and output</must_not>
<instead>expose the tree through the six tools on stdio alone, until a resource has a use the tools don't cover</instead>
</rule>

</feature>
