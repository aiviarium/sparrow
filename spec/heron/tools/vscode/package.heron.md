# Package {#package}

<rule id="one_bundle" refs="system.editor_extension">
<must>build the extension with esbuild into one bundle for the desktop and one for the browser, and package it as one `.vsix` file with the grammars, the language configuration and a README of its install, settings and features</must>
</rule>

<rule id="not_published" refs="actors.implementer">
<must_not>publish the extension to a marketplace from the build</must_not>
<instead>leave the `.vsix` as the build's output, and publishing by whoever is responsible for the product</instead>
</rule>

<rule id="extension_icon" refs="system.editor_extension">
<must>carry Heron's icon as the extension's icon, a 128 by 128 px PNG drawn from the icon in full, named by the manifest's `icon` and packaged in the `.vsix`</must>
</rule>
