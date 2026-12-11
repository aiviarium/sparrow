# Language client {#client}

<rule id="starts_the_server" refs="system.editor_extension">
<must>start its language client, for every `heron` and `sparrow-md` document saved as a file or not yet saved, on the language server it carries: a WebAssembly build of `heron lsp` that the editor's WASI host runs, so that the editor needs no `heron` binary</must>
<while>the server starts</while>
<then>diagnostics, completion, hover, definition, references, rename, formatting, fixes and [semantic highlighting](#tools.highlighting.semantic_highlighting) come from the language server</then>
</rule>

<rule id="bundled_server_sees_the_tree" refs="system.editor_extension">
<must>mount every workspace folder into the carried server's file system, the folders of a virtual workspace too, restart the server when the folders change, and give the server the addresses of the documents and folders as paths of that file system</must>
<then>the server reads the tree's files and imports as `heron lsp` does in the folder, and every address it answers with is the editor's own</then>
</rule>

<rule id="bundled_server_in_the_browser" refs="system.editor_extension">
<while>the editor runs in a browser, as VS Code for the Web does</while>
<must>run the carried server there too, in a language client of the browser</must>
<then>the editor's features are the desktop's, though the commands that run `heron` as a task need the desktop editor</then>
</rule>

<rule id="starts_the_server_override" refs="system.editor_extension">
<while>the `heron.path` setting is set and the editor runs on the desktop</while>
<must>start `heron lsp --stdio` from that binary, in the first workspace folder, in place of the carried server</must>
</rule>

<rule id="starts_the_server_otherwise" refs="system.editor_extension">
<if>the server can't be started: the command `heron.path` names, or the WASI host the carried server needs</if>
<must>show an error message that names what it tried, with an action that opens the `heron.path` setting where the editor runs on the desktop, and stay stopped until the server is restarted</must>
</rule>

<rule id="restart_command" refs="system.editor_extension">
<must>stop the language client and start it again on `Heron: Restart Language Server`, choosing the carried server or `heron.path` afresh, and do the same when `heron.path` changes</must>
</rule>
