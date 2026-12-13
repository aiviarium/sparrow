# Project files in Theia {#virtual}

<rule id="roots" refs="system.editor_extension">
<must>in either IDE mode add the selected project’s declared file folders to Explorer alongside the person’s workspace. Resolve each folder against the selected entry and the caller’s schema. Distinguish a linked facet from a path with the same name in a local facet, even when links change. Mount only visible file facets with valid absolute paths. Switching projects replaces these folders, stops their watches and keeps open files and edits bound to their original addresses. Keep the workspace path separate from the hub’s view address and keep project folders out of saved workspace files</must>
<then>on reload restore local editors immediately. Wait for sign-in before restoring project files from their addresses, even if the person has yet to select a project. Skip files the caller can no longer read</then>
</rule>

<rule id="editing" refs="system.editor_extension">
<must>use [the files interface](#sparrow.files) with the signed-in caller for listing, opening, saving and managing files. Observe changes through the declared watch. When a file has revisions, save against the revision read or last saved by the editor. A refresh or a failed save must never silently advance an unsaved edit to a newer revision. On sign-out cancel outstanding operations and remove the caller’s roots, file editors and saved revisions</must>
</rule>
