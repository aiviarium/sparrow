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
<must>offer a `Sign In` item first under a hub that offers sign-in while the person is signed out, even when it lists places anonymously. Choosing the item signs in to that hub without asking which one. On the item or `Sparrow: Sign In`, sign in as `sparrow login` does: read the hub's `/sparrow/auth` discovery, make an OIDC authorization code request with PKCE (S256) for the client the hub names, with a loopback redirect on `127.0.0.1` (RFC 8252), opened with `vscode.env.openExternal`, and keep the tokens in the extension's secret storage, never in settings, logs or files</must>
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
<must>keep in the `Hubs` container a browsable tree of the hubs, each holding its [navigation](#sparrow.views.navigation.drawing) as the hub's views facet merges it: the root nodes in order, siblings of one `group` under a heading of it, the `configure` nodes apart after the others under a heading `Settings`, and last the node `Facets`; each node a tree item of its title and icon, with its badge as the description, an area that opens its home when chosen and a page its view, the nodes in a node under it, and under a thing of a collection node or a set the nodes `for` its kind, and a workspace's `operate` nodes under a heading `Operate` and its `configure` nodes under `Settings`</must>
<then>a person moves through a hub as through one application, whichever facets it holds</then>
</rule>

<rule id="hub_facets_node" refs="system.editor_extension">
<must>hold under the node `Facets` of a hub the facets a person may open, as the hub lists them by their titles, each opening its main view when chosen, and the facets of a [shared interface](#sparrow.views.navigation.merging.shared_interface) under a node of the interface, as the merged navigation titles it</must>
<then>a facet that has no place in the navigation can still be opened, and a hub that gives no navigation is a list of its facets</then>
</rule>

<rule id="hub_entries" refs="system.editor_extension">
<must>hold the things of a collection node, and of a set, as the children of its tree item, read when the node is first expanded: the first 25, then an item `Show more…` that shows 25 more, and an item `Load more…` where the hub's page has a next token; each thing's [entry](#sparrow.views.rendering.collections.thing_entry) a tree item labelled with its title, described by its subtitle, or else its status and time, with its summary as the tooltip and its status's tone as the colour of its icon, that opens the thing as the collection's `open` says</must>
</rule>

<rule id="hub_open" refs="system.editor_extension">
<must>open a view, from a node, from an entry's `open` or from a link, in an editor, using the ordinary webview when there is no compatible native editor. Name an entry's editor for the thing it opens. Otherwise use the view's title, including the area name for its home view. Keep one editor for each facet, view and input, drawn with VS Code's theme colours, fonts and codicons only, and open the same editor again when chosen. Present a `sheet` beside the editor it is chosen from. Follow a node's `opens` in the preview editor for `tab`, a pinned one for `keep`, and in the group beside for `split`</must>
</rule>

<rule id="hub_keep" refs="system.editor_extension">
<must>offer `Open in New Tab` on a place in the tree to keep that view in its own tab, keeping the existing editor when the view is already open</must>
</rule>

<rule id="hub_commands" refs="system.editor_extension">
<must>use the same commands in every destination and offer an entry's commands as the tree item's inline buttons for its `primary` and `danger` ones that have no `menu`, and in its context menu for all of them, and a view's `actions` in the head of its editor, those with `menu` in its menu of more commands</must>
</rule>

<rule id="hub_native_dialogs" refs="system.editor_extension">
<must>ask a command's `confirm`, and before a `danger` one without it and without an `undo`, with a modal warning message, ask for a form presented as a `dialog` of one `text` or `choice` entry with an input box or a quick pick, draw any other form presented as a `dialog` as a dialog over its webview, and offer an action's `undo` in the notification that says it succeeded</must>
</rule>

<rule id="hub_form_kept" refs="system.editor_extension">
<must>keep the values a form sends without asking in the extension host for that edit, whether the entries are asked in native dialogs or a webview</must>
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

<rule id="hub_module_commands" refs="system.editor_extension">
<must>let an approved module use `bridge.registerCommand(id, run, options)` to share one VS Code command across hubs. Keep a handler for each hub and facet until its registration or its module ends. An explicit target names the hub and may name the facet, view and typed input. Route a command without a target to the active editor of the matching facet and `options.view` when possible. Ask which hub only where the choice is still open</must>
<then>the handler receives the chosen hub and facet and, for a matching view, its name and input. An invalid target or a choice that has since gone away runs nothing. Removing a hub keeps the command on the others</then>
</rule>

<rule id="hub_module_entries" refs="system.editor_extension">
<must>offer a registered command with a title and an `entry` predicate alongside a resource's actions only when its collection belongs to that module's hub and facet, the entry opens the named view there with a typed input and the predicate accepts the entry. Pass that same target on selection. Offer titled commands without a predicate in `Facet Commands`</must>
<then>the module can check the selected record again before it acts. The ordinary actions and links work whether or not a module runs. A view alone cannot register or invoke an editor command</then>
</rule>

<rule id="hub_modules_at_start" refs="system.editor_extension">
<must>start with every window once it has started, connect the hubs the person keeps and run their approved modules then, as again whenever the extension host starts over</must>
<then>what a module adds, as a file system a workspace folder names, is there in a window that opens with it and after VS Code restarts its extension host, as it does when a window's first folder is added</then>
</rule>

<rule id="hub_follow" refs="system.editor_extension">
<must>share a [log follow](#sparrow.views.rendering.collections) among open readers on the same hub and account for the same method and input. Offer the work in Jobs, report progress and keep a bounded tail in Output. Reopen only the read at the last sequence, and let go of it when the last reader leaves or the declaration or permission goes away</must>
<then>restoring an editor or switching to the ordinary view cannot repeat the action that opened it. Only the view's own commands can retry or cancel the work, with their ordinary confirmation and follow-up link</then>
</rule>

<rule id="hub_live" refs="system.editor_extension">
<must>keep the calls of an open view's streams open while it's shown, and in the tree the hub's navigation, the things of a collection node and the badges of the nodes shown for as long as the node that holds them is expanded, and close them when the editor closes or the node folds</must>
</rule>

<rule id="hub_desktop_only" refs="system.editor_extension">
<must>offer the hub client in the desktop extension host only, and leave it out of the web build</must>
<then>a call never depends on a hub's CORS policy</then>
</rule>

<rule id="hub_tested_as_messages" refs="system.editor_extension">
<must>test the hub client by the tree items, commands, webview messages and calls it makes from given schemas, views and results, with no screenshots</must>
</rule>

<rule id="hub_go_to" refs="system.editor_extension">
<must>offer `Sparrow: Go to…`, a quick pick of the places of every hub's navigation and of the things of the collection nodes read so far, each by its title, its icon and the titles of the places it stands under, ranked by their titles, keywords and facets' titles as a [navigation's](#sparrow.views.navigation.drawing) palette finds them, and kept in that order as the person types, with the places they opened last first while nothing is typed, that opens the place chosen</must>
<then>every place is a few keys away, with no mouse</then>
</rule>

<rule id="hub_uri" refs="system.editor_extension">
<must>open, from a URI `vscode://aiviarium.heron/open` whose query holds `hub`, the URL of a hub the person keeps, and `at`, a [location text](#sparrow.views.navigation.location_text), the place the location names on that hub, offering to add the hub where the person doesn't keep it, with a modal question that names its address, and offer `Copy Link` on a place, a thing and an open view, which copies such a URI of it</must>
<then>a link to a place, sent to someone with access, opens the place in their editor</then>
</rule>

<rule id="hub_uri_query" refs="system.editor_extension">
<must>write `hub` first and `at` last in a link's query, each percent-encoded, and read `at` as all of the query after `hub=…&at=`, as VS Code gives a URI's query decoded, which leaves a location's own `&` no different from the link's</must>
<then>a location with a view's input and state opens as it was copied</then>
</rule>

<rule id="hub_open_link" refs="system.editor_extension">
<must>offer `Sparrow: Open Link…`, which opens a link a person pastes as a click on it does</must>
<then>a link opens in an editor that can't take a click on one, as one in a container</then>
</rule>

<rule id="hub_files" refs="system.editor_extension">
<must>register, in its manifest and when it starts, a file system provider for the scheme `sparrow` that serves the [files URI](#sparrow.files.clients.files_uri) of every hub the person keeps through the `sparrow.files` facet the URI names, activating on `onFileSystem:sparrow`, signing in as for every other call, and watching a folder with `watch` while VS Code watches it</must>
<then>a window opened straight onto a facet's folder works on a cold start, before any hub's tree is shown</then>
</rule>

<rule id="hub_steady" refs="system.editor_extension">
<must>keep the last usable content of a view and its parts in place during an update, including reads after a write. Replace it when the new result is ready. Remove withdrawn content and commands immediately. For a brief load or a quick change of selection, avoid flashing intermediate placeholders or moving focus between controls. Preserve keyboard focus cues and the person's scroll and drafts</must>
<then>sending a message leaves the conversation and composer in place. Following several choices quickly settles on the last one</then>
</rule>

<rule id="hub_projects" refs="system.editor_extension">
<must>offer Projects even in an empty window, with sign-in, a switcher, recent and pinned projects from the current navigation. Remember choices by hub, account, facet, kind and key. In an empty window, open a project with file roots as a virtual workspace. In a project workspace, switch the workspace with the project. In a window with unrelated folders, or for a project without files in an empty window, scope the views in place. Keep explicit workspace and new window actions</must>
<then>in the trail of an open view, the project name offers its own page and its sibling projects together. Follow the same project choice there. Opening another kind of thing leaves the choice alone. Keep open editors with their original inputs. When switching would interrupt work in a terminal or lose a draft, open the workspace in another window</then>
</rule>

<rule id="hub_form_entries" refs="system.editor_extension">
<must>show a form opened on its own with a single title. Keep optional groups folded until enabled. Offer [keys](#sparrow.views.rendering) by title as soon as the person turns to the entry, support pointer and keyboard selection, and submit the selected key. Allow typing a key directly</must>
</rule>

<rule id="hub_inventories" refs="system.editor_extension">
<must>draw the sections of the current [navigation](#sparrow.views.navigation) from their own pages. Keep the section's commands available even with an empty list. Use the same forms, defaults, confirmation, results and follow-up links as the page. A row opens its own target where it has one. Otherwise, a single choice opens the page with its selection. Keep the page itself within reach for bulk commands and other content. When a job log ends, refresh visible inventories of that hub whose lists do not stream. Follow the project and hub places the navigation gives in the current scope. Do not retain the old commands across a change of scope</must>
<then>a newly listed collection offers its things and commands directly, without editor code for its facet or a trip through the facet list</then>
</rule>

<rule id="hub_containers" refs="system.editor_extension">
<must>keep Projects, the places of the current [navigation](#sparrow.views.navigation) and general browsing in Hubs within reach from the Activity Bar, with distinct icons. Identify a Sparrow virtual workspace in the native Remote indicator and offer the project picker in its menu. Where a project scopes the views in place, put its name at the left of the status bar to open the picker. Respect the person's arrangement. Offer the caller's hub places with no project or workspace. Distinguish hubs where needed</must>
<then>before a choice, Projects lists the projects and offers their collection’s creation commands. With a project chosen, the sidebar has no repeated project root. Keep recent and pinned choices, sign-in, paging and workspace actions within reach. Clear the active name when the project leaves the caller's navigation</then>
</rule>

<rule id="hub_native_areas" refs="system.editor_extension">
<must>derive the areas and sections to offer from the caller's [navigation](#sparrow.views.navigation), without a fixed list of destinations. Where the extension's manifest contributes containers for those areas, give their sections separate collapsible views. Show all the remaining areas as trees in Places, including ones published after installation. A change to a declaration takes effect in the running editor without changing the installed extension</must>
<then>a newly published area, its nested collections and their commands work in an installed editor. A package can derive Activity Bar and panel contributions, icons and view identities from a publisher's navigation. These contributions grant no access, contain no calls and replace none of the live navigation</then>
</rule>

<rule id="hub_destinations" refs="system.editor_extension">
<must>offer the places and things within each area in the [navigation](#sparrow.views.navigation) as a tree. Expand nested places and the children of a keyed thing in their declared order and scope. Release reads on collapse or withdrawal. Keep the ordinary pages, scoped paging and row commands available. In navigation trees show places, things and commands. Never insert explanatory or loading messages as rows. Keep existing rows through a refresh while their scope and access hold</must>
<then>choosing a channel with an open target opens that channel by name, without a repeated heading, a second channel list or a read acknowledgement. A copied link keeps its typed target. Changing projects leaves the open conversation with its project</then>
</rule>

<rule id="hub_access" refs="system.editor_extension">
<must>on a change of login retire the previous caller's reads and commands, including those in open views. A refresh checks access again with the current caller, preserving the inputs of open views. Neither replays an action or discards unsaved files</must>
</rule>

<rule id="hub_bound_commands" refs="system.editor_extension">
<must>keep a webview button or form tied to the call and input shown. When its target changes, retire the old command and keep any late presses and drafts from reaching the replacement. Keep controls stable through updates of the same target</must>
<then>acknowledging a newsletter or submitting a reply just as the selection changes cannot mark or post to the new selection</then>
</rule>

<rule id="hub_workspace_files" refs="system.editor_extension">
<must>offer `Open Files in New Window` on a place whose node, or whose collection node for a thing, names `files`, explicitly opening a window whose folders are the files URIs of its roots, each named by its `label`</must>
</rule>

<rule id="hub_files_calls" refs="system.editor_extension">
<must>make the calls of the `sparrow` file system over the person's Sparrow session, by the numbers of the interface's service and its methods in the session's schema, as a facet that implements `sparrow.files` may name them as it likes, send a file's bytes to `write` and read them from `read` as a byte stream in chunks, fail a call that waits ten seconds for the session as `Unavailable`, and make a call again, after a wait, that failed because the hub wasn't there, where it only reads or where the session never sent it</must>
<then>a file of any size is read and written whole, as VS Code asks, and a hub that restarts is a wait, not a failure</then>
</rule>

<rule id="hub_file_revisions" refs="system.editor_extension">
<must>where a file supplies a revision, keep the revision of the bytes read for the draft, checking that it matches on both sides of the read. Pass it to each save and advance it on success. A background read while the editor holds changes must leave the draft's revision alone. Keep it across a rename within the facet. Where the editor restores a dirty draft without its revision, never replace a file that offers checked writes. Surface a conflict and keep the draft without retrying the write</must>
</rule>

<rule id="hub_compare_download" refs="system.editor_extension">
<must>for a UTF-8 text download of at most 1 MiB whose [roles](#sparrow.views.descriptions.roles) name a file and its revision, offer to open the file in the text editor, read the download as a read-only revision, or compare the two in the diff editor. Keep Save As available. Use a private URI for the read-only text, forgetting it when the editor closes</must>
</rule>

<rule id="hub_files_errors" refs="system.editor_extension">
<must>tell VS Code a failed call as [a client of files](#sparrow.files.clients) is to, as `FileNotFound`, `FileExists`, `FileIsADirectory`, `FileNotADirectory` and `NoPermissions`, and a hub that isn't there as `Unavailable`; offer `Sign In` for a call that fails as `unauthenticated`, and `Add Hub` for a URI whose authority names no hub the person keeps, once in a while for each hub</must>
<then>a window opened before the person has signed in says what to do about it, and the files come once they have</then>
</rule>

<rule id="hub_files_watch" refs="system.editor_extension">
<must>keep one `watch` of a facet for all the watches VS Code asks of a path, tell VS Code the changes of a moment together, once each, leaving out the paths the watch's excludes name, open the call again where the hub ends it for a reason that passes or as `resource_exhausted` and then tell that the path changed, and open it again once the person has signed in or a hub has been added</must>
</rule>

<rule id="hub_files_reach" refs="system.editor_extension">
<must>show under a hub's authority, and under each step of the names of facets that hold a `/`, the facets that implement `sparrow.files` as read-only folders, move a path between two facets or hubs by copying it and deleting what was copied, and leave a facet's top folder to the facet</must>
<then>a window opened onto a hub, a breadcrumb above a facet's folder and a drag from one facet to another work as in any file system</then>
</rule>

<rule id="hub_add_facet_files" refs="system.editor_extension">
<must>offer `Add Facet Files to Workspace` on a facet that implements `sparrow.files` and as a command that asks for the hub and the facet, adding the facet's top folder to the folders of the window</must>
</rule>

<rule id="hub_window_context" refs="system.editor_extension">
<must>write into the workspace file `Open Files in New Window` and `Open as Workspace` make the setting `sparrow.window`, holding the hub's URL, the place's location text and its title, and answer, for the extension's parts that scope themselves to a place, which hub and which place the window belongs to, from that setting, or else the hub whose files all of the window's folders are, and again when either changes</must>
<then>a window opened for a project shows that project's things, and stays that project's after a restart. A project choice records its account-specific key in the workspace. Restore it only from the caller's current navigation, including a project on a later page. The workspace takes precedence over an earlier choice made in place. Reopening the same project with the same roots keeps the person's workspace settings</then>
</rule>

<rule id="hub_open_workspace" refs="system.editor_extension">
<must>offer `Open as Workspace` both beside the name and in the context menu of a place that is a [workspace](#sparrow.views.navigation.workspace), and on a thing of a kind with nodes to browse under it, opening a window of its own whose workspace file holds the place in `sparrow.window` and, where its node or collection node names `files`, their folders, none where it names none</must>
<then>a project is a window of its own, with its places and, where it has them, its files</then>
</rule>

<rule id="hub_workspace_scope" refs="system.editor_extension">
<must>show, in a window whose `sparrow.window` names a place that is a workspace, that workspace's places in the Hubs tree in place of the hub's whole tree and its title beside the tree's name: its `home` first, its `browse` nodes, its `operate` nodes under `Operate` and its `configure` nodes under `Settings`; and offer `Switch Workspace…`, which lists its siblings, the other things of its collection or the sibling workspaces, and opens the one chosen with the same protection for work in progress as switching projects. Both follow the window's context as it changes</must>
<then>a window opened for a project shows only that project's places. An idle window moves to another project without a window for each</then>
</rule>
