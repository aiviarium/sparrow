# Theia browser client {#theia}

<rule id="workbench" refs="system.editor_extension">
<must>let a person open a hub through the browser in an Eclipse Theia workbench. Use the same sign-in and HTTP calls as the shell, without giving the browser a server terminal or local file access. Open views as editor tabs under their declared names and entries under the chosen entry's name. Keep the hub's view renderer, links, forms, confirmations and follow-up calls. Keep an editor with its own inputs and drafts when switching between tabs</must>
<then>set the navigation and editor on separate rounded surfaces. Follow the system colour scheme. Wait for automatic sign-in before offering a token field. Keep the active area and tab distinct and keyboard focus visible</then>
</rule>

<rule id="sidebar" refs="system.editor_extension">
<must>follow the caller's [navigation](#sparrow.views.navigation) with the same plan as the VS Code client. Give each area a native left sidebar icon and each place in it an independently collapsible section with its tree, available commands and entries. Expand nested keyed collections on demand and stop their reads when folded. Open ordinary leaves by their declared links. Follow changes to the places, including a new area or a change of access, without an installation or reload. Resolve the names, icons, order, nesting and targets from the declarations. Offer a project choice and a return to the hub. Keep a project read bound to the selected key, discard obsolete results and stop its subscriptions on a switch. When a followed log ends, refresh visible inventories without reopening streams. Leave the API explorer available separately</must>
<then>group commands as buttons apart from records. Keep expanded sections live when switching areas within the same scope, without replaying their lists. When folding or reopening a section, share the space between the expanded sections and let each scroll independently</then>
</rule>
