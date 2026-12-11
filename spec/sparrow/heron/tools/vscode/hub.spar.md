# The hub client {#hub}

The extension is also a [renderer](#sparrow.parts.renderer) of a hub's facets: it signs in to
a hub, lists the facets the person may open, and draws their [views](#sparrow.views) in VS
Code's own widgets and theme, as VS Code draws its own lists, pages and dialogs. It knows
nothing of any facet but its schema and its views, and makes every call through the hub's
[HTTP bridge](#sparrow.bridges.http), as the hub's own shell does, with the same resolver of
views, so the two draw one view each in their own way and make the same calls.

<rule id="hubs_setting" refs="system.editor_extension">
<must>keep the hubs a person has added as the URLs of the `sparrow.hubs` setting, add one on `Sparrow: Add Hub…`, which asks for its URL, and remove one on `Sparrow: Remove Hub`</must>
</rule>

<rule id="hub_sign_in" refs="system.editor_extension">
<must>sign in to a hub on `Sparrow: Sign In` as `sparrow login` does: read the hub's `/sparrow/auth` discovery, make an OIDC authorization code request with PKCE (S256) for the client the hub names, with a loopback redirect on `127.0.0.1` (RFC 8252), opened with `vscode.env.openExternal`, and keep the tokens in the extension's secret storage, never in settings, logs or files</must>
</rule>

<rule id="hub_tokens" refs="system.editor_extension">
<must>renew the access token with its refresh token once it has less than two minutes left, so the ticket the person's Sparrow session asks for at the hub's expiry warning carries the new one, send it as `Authorization: Bearer` on every call, open again with the renewed token a view whose stream the hub ends as `unauthenticated` once the token that opened it runs out, and on `Sparrow: Sign Out` revoke the refresh token where the provider offers revocation and forget both</must>
</rule>

<rule id="hub_stream_reopen" refs="system.editor_extension">
<must>open again, as a renderer does where [a view's calls](#sparrow.views.rendering.calls) fail for a reason that passes, the stream of a view and those of its elements' calls, in the tree and in an editor, with its waits, keeping the tree's nodes and the editor's blocks as they are, and, where the failure stays, say so as a message of the tree with a `Retry` that reads it all again, and beside the block in an editor with a `Try again` that opens the view again</must>
<then>a hub that restarts, or a session it ends for being idle, no longer shows "Can't open the view" in a tree the person left expanded</then>
</rule>

<rule id="hub_anonymous" refs="system.editor_extension">
<must>call a hub that offers no sign-in, or one the person hasn't signed in to, without a credential, and offer `Sparrow: Sign In` where a call fails with `unauthenticated`</must>
</rule>

<rule id="hub_tree" refs="system.editor_extension">
<must>show in a `Sparrow` view container of the activity bar a tree of the hubs, each holding its facets from the hub's OpenAPI document by their titles, with their versions as the description and an icon for their `sparrow.icon`, the facets of one interface under a node of it as the [list of facets](#sparrow.views.rendering.finding) has them and without the hub's `sparrow.views`, and under each facet the collections of its main view, each holding its things</must>
</rule>

<rule id="hub_entries" refs="system.editor_extension">
<must>draw a thing's [entry](#sparrow.views.rendering.collections.thing_entry) as a tree item labelled with its title, described by its subtitle, or else its status and time, with its summary as the tooltip, its status's tone as the colour of its icon, and the things under it in a `tree` layout as its children</must>
</rule>

<rule id="hub_open" refs="system.editor_extension">
<must>open a view, from a facet, from an entry's `open` or from a link, in a webview editor named after the view's title, one for each facet, view and input, drawn with VS Code's theme colours, fonts and codicons only, and open the same editor again rather than a second one</must>
</rule>

<rule id="hub_commands" refs="system.editor_extension">
<must>offer an entry's commands as the tree item's inline buttons for its `primary` and `destructive` ones and in its context menu for all of them, and a view's `actions` as the buttons of its editor's title</must>
</rule>

<rule id="hub_native_dialogs" refs="system.editor_extension">
<must>ask a command's `confirm`, and before a `destructive` one without it, with a modal warning message, ask for a form of one `text` or `choice` entry with an input box or a quick pick, and draw any other form in a webview</must>
</rule>

<rule id="hub_icons" refs="system.editor_extension">
<must>draw a Lucide icon a facet names as the codicon a table in the extension gives for it, and as `symbol-misc` where the table has none</must>
</rule>

<rule id="hub_webview_csp" refs="system.editor_extension">
<must>give each view's webview a content security policy of `default-src 'none'`, styles and its one script only by a nonce made afresh for each webview, images only from the extension's own files, `data:` and blobs the extension hands it, frames only from the loopback address on which the extension serves [approved code](#sparrow.views.code.approval), and no network, and make every call in the extension host, never in the webview</must>
<then>a view, or a value it shows, can't run code or reach the network from the webview; only code the person approved runs, in a frame of its own</then>
</rule>

<rule id="hub_code_approval" refs="system.editor_extension">
<must>ask before it runs a facet's [code](#sparrow.views.code) whose hash the person hasn't approved for that hub, with a modal message naming the facet, the asset and the hub, offering `Run` and `Always`, keep the hashes approved for each hub in the extension's global state, and follow the `sparrow.code.approve` setting: `ask`, the default, `always`, which `Always` sets, and `never`</must>
</rule>

<rule id="hub_embeds" refs="system.editor_extension">
<must>draw an embed by keeping its web asset's checked bytes in the extension's global storage, under their hash, serving them by hash on `127.0.0.1` with `Content-Security-Policy: sandbox`, as a webview's frames load nothing of the webview's own, and loading them in a sandboxed frame of the view's webview, without `allow-same-origin`, and pass its [bridge](#sparrow.views.code.bridge) messages through the webview to the extension host, which answers them and makes their calls</must>
<then>a facet's own editor runs in VS Code as in the hub's shell, and holds no token</then>
</rule>

<rule id="hub_modules" refs="system.editor_extension">
<must>run a facet's module asset whose `meta.hosts` names `vscode` in the extension host, from its checked bytes in the global storage, once the hub's facets are listed and the module is approved, calling `activate(bridge, vscode)`, and dispose of it when the facet leaves the list, its hash changes or the hub is removed</must>
<then>a facet can add commands, status bar items, editors and anything else the `vscode` API offers</then>
</rule>

<rule id="hub_modules_at_start" refs="system.editor_extension">
<must>start with every window once it has started, connect the hubs the person keeps and run their approved modules then, as again whenever the extension host starts over</must>
<then>what a module adds, as a file system a workspace folder names, is there in a window that opens with it and after VS Code restarts its extension host, as it does when a window's first folder is added</then>
</rule>

<rule id="hub_live" refs="system.editor_extension">
<must>keep the calls of an open view's streams open while it's shown, in the tree while its node is expanded, and close them when the editor closes or the node folds</must>
</rule>

<rule id="hub_desktop_only" refs="system.editor_extension">
<must>offer the hub client in the desktop extension host only, and leave it out of the web build</must>
<then>a call never depends on a hub's CORS policy</then>
</rule>

<rule id="hub_tested_as_messages" refs="system.editor_extension">
<must>test the hub client by the tree items, commands, webview messages and calls it makes from given schemas, views and results, with no screenshots</must>
</rule>
