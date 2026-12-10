<howto id="install" @display="Install heron">
Heron is one binary, `heron`, with the standard packages built in. Each release on
[the releases page](https://github.com/aiviarium/heron/releases) has it for Linux, macOS
and Windows, on amd64 and arm64, with a `SHA256SUMS` file and the VS Code extension.

<step id="install_it">
Download the archive of the latest release for your machine, check it against `SHA256SUMS`
and put `heron` in a folder on your `PATH`, such as `~/.local/bin`. On Windows, unpack
`heron-windows-amd64.zip` from the release and put `heron.exe` on your `PATH`.
</step>

<step id="check_it">
Run ${heron.tools.cli.version.name}. It prints the release, the version of the Sparrow spec the release
implements, and the commit it was built from. A tree that imports packages from Git also
needs `git` on your `PATH`, and no other tool.
</step>

<step id="pin_it">
Before 1.0, a release can change the language and the standard packages in ways that make
a tree that checked before fail. In a project's CI, install the release the project was
written for. Its checks then change only when you move it: download that release from the releases
page by its version, as `0.21.0`.

The version switch at the top of these pages opens the docs of the release you use.
</step>

<step id="editor">
For VS Code, take `heron.vsix` from the same release and
[install the extension](#learn.howtos.edit_in_vs_code).
</step>
</howto>
