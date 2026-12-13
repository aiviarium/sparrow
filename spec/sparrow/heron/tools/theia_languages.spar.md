# Language support in Theia {#theia_languages}

<rule id="bundled" refs="system.editor_extension">
<must>register `.spar` and `.spar.md` in both the browser and workspace editions. Use the grammars, language configuration and WebAssembly language server of the VS Code extension. Bundle the WASI host and the language client so that opening a source file needs no separate installation. Let the workbench supply its own hub integration</must>
<then>opening a file with an unknown type shows a diagnostic. Editing the type to a known one clears it. Resolve sibling files through the editor's workspace. Offer a command to restart the language server</then>
</rule>

<rule id="plugins" refs="system.editor_extension">
<must>include JavaScript, TypeScript, JSON and Markdown grammars in both editions. Add Git, the JavaScript debugger and the TypeScript and JavaScript language service to the workspace edition. Take the published extensions from Open VSX and verify each checksum before unpacking. Keep their licenses and notices</must>
<then>installing the browser edition requires no Git executable or local Node language server. In a workspace the Git extension has its base dependency and the TypeScript extension carries its server</then>
</rule>

<rule id="browser_services" refs="system.editor_extension">
<must>in the browser alone offer only work that the browser or a bundled web extension can do. Hide server terminal, task execution, debugging, test execution and server extension installation from menus, commands and views. Keep the web extension host, local files and editor services available without a backend</must>
</rule>
