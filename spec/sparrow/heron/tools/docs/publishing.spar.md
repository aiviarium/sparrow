# Publishing {#publishing}

What a site tells search engines and link previews about its pages, so a page found or
shared outside the site reads as it does inside it.

<term id="site_url">
The [site block](#tools.docs.extending.site_block)'s `url`: the absolute address the site's root is served at, ending in `/`,
as `https://example.com/shop/`.
</term>

<term id="page_url">
A page's absolute address is the [site URL](#tools.docs.publishing.site_url) followed by the page's link from the site's root, its
lens's folder included.
</term>

<term id="social_image">
The [site block](#tools.docs.extending.site_block)'s `image`: a file relative to the file that names it, copied under `_assets/`
and shown when a page of the site is shared.
</term>

<rule id="page_description" refs="system.docs_generator">
<must>write in the head of each page a description, the first sentence of its node's prose as plain text, or else the first sentence of the home page's, and none where neither has prose</must>
</rule>

<rule id="link_preview" refs="system.docs_generator">
<must>write in the head of each page the Open Graph properties `og:title`, the page's title, and `og:description`, its description</must>
</rule>

<rule id="link_preview_site" refs="system.docs_generator">
<must>write `og:site_name`, the site's title, and `og:type`, `website` for a home page and `article` for every other</must>
</rule>

<rule id="link_preview_twitter" refs="system.docs_generator">
<must>write `twitter:card`, `summary_large_image` with a [social image](#tools.docs.publishing.social_image) and `summary` without one</must>
</rule>

<rule id="canonical_url" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block) sets `url`</while>
<must>write in the head of each page a canonical link and `og:url`, both the [page URL](#tools.docs.publishing.page_url) of the same page in the default lens where that lens keeps it, else of the page itself</must>
<then>a search engine indexes each node once, in the lens most readers use, whichever lenses show it</then>
</rule>

<rule id="canonical_url_image" refs="system.docs_generator">
<must>write `og:image`, the [social image](#tools.docs.publishing.social_image)'s absolute address, where the [site block](#tools.docs.extending.site_block) sets `image`</must>
</rule>

<rule id="sitemap" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block) sets `url`</while>
<must>write `sitemap.xml` at the site's root, listing the [page URL](#tools.docs.publishing.page_url) of every page whose canonical link is its own, and `robots.txt`, which lets every crawler in and names the sitemap</must>
</rule>

<rule id="no_address_without_url" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block) sets no `url`</while>
<must_not>write `sitemap.xml`, `robots.txt`, a canonical link, `og:url` or `og:image`</must_not>
<instead>write the other properties alone</instead>
<then>a site opened from disk names only addresses it has</then>
</rule>

<rule id="redirects_unindexed" refs="system.docs_generator">
<must>mark each page that sends the reader to a page's folder under `"clean"` URLs as one search engines don't index</must>
</rule>
