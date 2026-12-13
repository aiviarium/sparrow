# Theia browser client {#theia}

<rule id="workbench" refs="system.editor_extension">
<must>let a person open a hub through the browser in an Eclipse Theia workbench. Use the same sign-in and HTTP calls as the shell, without giving the browser access to the hub server’s terminal or local files. Open views as editor tabs under their declared names and entries under the chosen entry's name. Keep the hub's view renderer, links, forms, confirmations and follow-up calls. Reevaluate the header on every update, including the first response. A named record can omit a redundant title while its summary and commands stay reachable. Give a sheet with a single multiline entry room to edit the text and keep its controls within reach. When a successful call takes the person back to an existing editor, refresh its reads in place unless it holds unsaved edits. On narrow screens fold the sidebar when opening an editor and leave its icons available. Keep an editor with its own inputs and drafts when switching between tabs</must>
<then>set the navigation and editor on separate rounded surfaces. Use neutral surfaces and text in the system colour scheme. Reserve colour for accents and status. Wait for automatic sign-in before offering a token field. Keep the active area and tab distinct and keyboard focus visible</then>
</rule>

<rule id="toolbar" refs="system.editor_extension">
<must>let the person click the current project name to switch scope, including a return to All resources. Show the current choice, filter projects by name and keep the query while the catalogue updates. Give the workbench a search of its open editors and the places in the current navigation. Identify the scope of each tab. For equally good matches, place the current scope’s tabs and places before other tabs. Open it from the toolbar or the platform shortcut for Control K. Keep the API explorer separate and filter its entries by title or facet name. Show the hub name and Sign out together in a menu</must>
<then>use the workbench colours for the pickers. Support pointer selection, arrow keys, Enter and Escape. Keep the controls reachable on narrow screens and return focus on dismissal. Opening or filtering a picker never navigates or discards edits</then>
</rule>

<rule id="editor_tabs" refs="system.editor_extension">
<must>give each main editor tab a context menu by pointer and keyboard. Act on the tab addressed, in its group's current order. Offer to close it, the others, those to its right or all tabs in that group. Ask before discarding edited forms and let cancellation keep the entire group. Offer Copy Link when the addressed tab has a location the client can reopen. Use that tab's own target and typed input, without form drafts or credentials</must>
<then>keep the selected tab and its close button in view when opening an editor or resizing the group. Moving a tab changes which tabs are to its right. Opening a menu on a background tab neither replaces the active editor nor copies its address</then>
</rule>

<rule id="sidebar" refs="system.editor_extension">
<must>follow the caller's [navigation](#sparrow.views.navigation) with the same plan as the VS Code client. Give each area a native left sidebar icon and each tree or collection in it an independently collapsible section. Show a page without entries or children as a direct link in the same order, without an empty pane. Expand nested keyed collections on demand and stop their reads when folded. Open ordinary leaves by their declared links. Follow changes to the places, including a new area or a change of access, without an installation or reload. Resolve the names, icons, order, nesting and targets from the declarations. Offer a project choice and a return to the hub. Keep a project read bound to the selected key, discard obsolete results and stop its subscriptions on a switch. When a followed log ends, refresh visible inventories without reopening streams. Leave the API explorer available separately</must>
<then>place commands in the section header or alongside a direct link as icon buttons with accessible names and tooltips. Keep additional commands in a menu and provide a way to open the full page. Keep expanded sections live when switching areas within the same scope, without replaying their lists. When folding or reopening a section, share the space between the expanded sections and let each scroll independently</then>
</rule>

<rule id="ide" refs="system.editor_extension">
<must>run the workbench inside the Theia application with the Monaco editor, Explorer, command palette, workspace and language services. In either mode let a person edit files, use bundled language extensions, navigate hub views and switch projects in the same window. Ask before discarding unsaved project files or forms on a deliberate sign-out or account change. Keep the hub’s routes distinct from workspace paths and keep the editor usable when the hub is offline</must>
<then>in the browser alone, a local workspace uses browser storage and bundled web extensions. It has no server terminal or runtime extension installer</then>
</rule>

<rule id="workspace_ide" refs="system.editor_extension">
<must>offer a workspace build whose Theia backend runs with the workspace user's permissions inside a dedicated environment. Give that user the workspace files, terminal, version control, debugger and installation of compatible extensions through Open VSX or VSIX. When a hub is configured, carry its calls and native WebSocket session over the same authenticated forward, keeping the advertised hub endpoint for session refresh. Multiplex live reads over the IDE connection so long-lived subscriptions cannot block new requests through the HTTP forward. Keep the hub and workspace separate. Keep the backend private to that user, including its websocket connections. Never launch a process in a workspace as a result of visiting the hub in browser mode</must>
</rule>
