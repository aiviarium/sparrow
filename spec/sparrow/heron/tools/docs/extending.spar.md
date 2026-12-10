# Extending {#extending}

The generator is a set of parts a package can restyle, replace or add to, configured
once per tree by `std/site`.

<term id="site_block">
A tree's `site { … }` block from `std/site`: its [theme package](#tools.docs.extending.theme_package), its
`subject`, its `urls`, its [site URL](#tools.docs.publishing.site_url) and [social image](#tools.docs.publishing.social_image), its `depth`, the `lenses` its site builds, its [mounted sites](#tools.docs.sites.mounted_site), whether it writes the `reference`, the imported packages its [schema reference](#tools.docs.reference.schema_reference) lists, its [declared areas](#tools.docs.site.declared_area) and [area groups](#tools.docs.site.area_group), a `layout` per group of sections and its `slot`
nodes.
</term>

<term id="theme_package">
A package of design tokens, fonts, logos, stylesheets and scripts, `npm:<name>@<major>` found in a
`node_modules` folder at or above the file naming it, a folder, or `heron:flair`, the
[built-in Flair theme](#tools.docs.extending.flair). Its
`heron-theme.json` names the theme it `extends`, if any, as a site names its theme, a folder relative to its own, and lists a token file in the format of the design system's `tokens.json`, its font faces, its
logo, the logo's version for the light theme, its page icon and that icon's version for light backgrounds, whether the logo includes the site's name, as a lockup does, its lockup, the large logo a home
page's heading shows, and that lockup's version for the light theme, its stylesheets, and its scripts, JavaScript or
TypeScript modules.
</term>

<term id="flair">
The [theme package](#tools.docs.extending.theme_package) built into `heron generate docs`, named `heron:flair`: a compact one-row
top bar with the areas as tabs, content flat on the page, the current page tinted with the
[project colour](#tools.docs.design_system.project_colour), and a faint wash of it at the top of every page. It sets
the [surfaces](#tools.docs.design_system.surfaces), radii and sizes, and leaves the accent, the logos and the fonts to a theme that extends it.
</term>

<rule id="theme_layer" refs="system.docs_generator">
<must>compose a [theme package](#tools.docs.extending.theme_package) into `_assets/theme/theme.css` in `@layer theme`, after the built-in theme in `@layer heron`, and copy its fonts, logos and icons beside it</must>
<then>a theme changes the look without touching structure</then>
</rule>

<rule id="theme_layer_logo" refs="system.docs_generator">
<must>show its logo in the top bar, its light version in the light theme where it has one, with the site's title beside it, or for screen readers alone where the logo includes the name</must>
</rule>

<rule id="theme_layer_icon" refs="system.docs_generator">
<must>link its icon as every page's icon, its light version where the reader's system prefers light</must>
</rule>

<rule id="theme_bundles" refs="system.docs_generator">
<must>bundle a [theme package](#tools.docs.extending.theme_package)'s stylesheets, in order, with the stylesheets they import and the files they reference, into its `theme.css`</must>
<then>a site is customized with a theme's own CSS and code, built by `heron generate docs` alone</then>
</rule>

<rule id="theme_bundles_scripts" refs="system.docs_generator">
<must>bundle the theme's scripts, in order, with the modules they import and TypeScript compiled, into `_assets/theme/theme.js`, loaded as a module by every page, each file referenced copied beside them</must>
</rule>

<rule id="theme_extends" refs="system.docs_generator">
<while>a [theme package](#tools.docs.extending.theme_package) `extends` another</while>
<must>compose the theme it extends first, and the themes that one extends before it: their font faces, tokens, stylesheets and scripts ahead of the theme's own, so a token or rule the theme sets overrides theirs</must>
<then>sites that share a look keep one base theme and set only what differs, as their accent and their logos</then>
<example>`{"extends": "heron:flair", "tokens": "./tokens.json", "logo": "lockup.svg"}` is [Flair](#tools.docs.extending.flair) with the site's accent and lockup</example>
</rule>

<rule id="theme_extends_unset" refs="system.docs_generator">
<must>take each logo, icon and lockup the theme leaves unset from the nearest theme below it that sets one, its light version with it</must>
</rule>

<rule id="theme_extends_files" refs="system.docs_generator">
<must>serve the files of a theme it extends under `_assets/theme/base/`, one `base/` deeper for each further theme</must>
</rule>

<rule id="theme_extends_fail" refs="system.docs_generator">
<must>fail where a theme extends itself, directly or through others</must>
</rule>

<rule id="flair_builtin" refs="system.docs_generator">
<must>resolve `heron:flair` as a site's `theme` or as a theme's `extends` to the [Flair](#tools.docs.extending.flair) theme built into the generator, without reading `node_modules` or the disk</must>
<then>every site built by one heron shares one copy of [Flair](#tools.docs.extending.flair), which changes with heron</then>
</rule>

<rule id="flair_builtin_fails" refs="system.docs_generator">
<must>fail on `heron:` and any other name</must>
</rule>

<rule id="theme_bundle_errors" refs="system.docs_generator">
<if>a [theme package](#tools.docs.extending.theme_package)'s stylesheet or script doesn't parse, or imports a file that isn't there</if>
<must>fail with the file, the line and the error</must>
</rule>

<rule id="home_lockup" refs="system.docs_generator">
<while>the [theme package](#tools.docs.extending.theme_package) has a lockup</while>
<must>show the lockup as the heading of the home page, labelled with the heading's text, its light version in the light theme where it has one</must>
</rule>

<rule id="layouts_per_section" refs="system.docs_generator">
<must>give the sections a `layout` names, and the pages below them, that layout</must>
</rule>

<rule id="layouts_per_section_names" refs="system.docs_generator">
<must>read `docs` as the default, `api` as the page joining the API reference, `changelog` as each child section an entry on one page, in the order written</must>
</rule>

<rule id="layouts_per_section_landing" refs="system.docs_generator">
<must>read `landing` as no sidebar, the prose as a lead and a tile per page below</must>
</rule>

<rule id="changelog_entries" refs="system.docs_generator">
<while>a section takes the `changelog` layout</while>
<must>show each child section as an entry, its title in the margin and its notes beside it</must>
</rule>

<rule id="slots" refs="system.docs_generator">
<must>show a `slot`'s prose and nodes, each through its kind's renderer, in the page `header`, the `sidebar`, or `before` and `after` the content</must>
</rule>

<rule id="slots_of" refs="system.docs_generator">
<must>with `of = <kind>`, show `before` and `after` around every node of that kind, and hand its other names to the kind's renderer to place</must>
</rule>

<example id="docs_configuration">
```sparrow
site {
  theme = "npm:@acme/heron-theme@2"

  layout("api") {
    sections = [store_api]
  }

  lenses = [user, contributor, explore]
}
```
</example>
