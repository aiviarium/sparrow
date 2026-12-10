# Project and organization sites {#sites}

The kinds a site's own pages are written with, beside the pages derived from a spec: a
home page, free-standing pages, articles gathered in blogs, and other sites mounted under
one root, so one tree can be an organization's or a project's whole site.

<term id="home_kind">
`home { … }`, `std/site`'s kind for the site's home page: its [display name](#sparrow.language.core_format.naming.display_name) as the heading,
its `tagline` under it, its prose and blocks, its [actions](#tools.docs.sites.action_kind), and a card for each
[mounted site](#tools.docs.sites.mounted_site).
</term>

<term id="action_kind">
`name: action { … }`, a link a [home](#tools.docs.sites.home_kind) shows as a button: labelled with its
[display name](#sparrow.language.core_format.naming.display_name), and leads to the page of the node `to` names or to the address `href` gives.
</term>

<term id="page_kind">
`name: page { … }`, an [authored page](#language.markup.authored_pages.authored_page) that's none of the others: an about page, a
community page, a policy.
</term>

<term id="article_kind">
`name: article { … }`, an [authored page](#language.markup.authored_pages.authored_page) published on a `date`, as `2026-11-29`, by its
`authors`.
</term>

<term id="blog_kind">
`name: blog { … }`, a page that lists the [articles](#tools.docs.sites.article_kind) it holds.
</term>

<term id="mounted_site">
A site the [site block](#tools.docs.extending.site_block)'s `mount(path, entry)` builds into the folder `path` of this
one, from the tree at `entry`, a file or a folder's `index.heron` relative to the file
that names it.
</term>

<rule id="home_page" refs="system.docs_generator">
<while>the tree has a [home](#tools.docs.sites.home_kind)</while>
<must>show the home on the home page of each lens, in place of the root's prose and the cards of the first area's pages</must>
<then>an organization's or a project's site opens on the page its authors wrote</then>
</rule>

<rule id="one_home" refs="sparrow.language.system.checker">
<if>a tree has more than one [home](#tools.docs.sites.home_kind)</if>
<must>report each after the first as a second home page</must>
</rule>

<rule id="action_target" refs="sparrow.language.system.checker">
<if>an [action](#tools.docs.sites.action_kind) sets both `to` and `href`, or neither</if>
<must>report that an action leads to one place</must>
</rule>

<rule id="article_byline" refs="system.docs_generator">
<must>show an [article](#tools.docs.sites.article_kind)'s date and authors under its title</must>
</rule>

<rule id="blog_list" refs="system.docs_generator">
<must>list on a [blog](#tools.docs.sites.blog_kind)'s page its articles, newest first, each with its title linking its page, its date and the first sentence of its prose</must>
</rule>

<rule id="blog_feed" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block) sets `url`</while>
<must>write for each [blog](#tools.docs.sites.blog_kind) an Atom feed of its articles, newest first, beside its page as `feed.xml`, and link it from the head of the blog's page and of each of its articles</must>
</rule>

<rule id="mount_build" refs="system.docs_generator">
<must>build each [mounted site](#tools.docs.sites.mounted_site) as `heron generate docs` builds the tree at its entry, into its folder, with the [site URL](#tools.docs.publishing.site_url) followed by its `path` as its own where its tree sets no `url`</must>
<then>an organization's root site and its projects' sites are built by one command and served from one root</then>
</rule>

<rule id="mount_errors" refs="system.docs_generator">
<if>the tree at a [mounted site](#tools.docs.sites.mounted_site)'s entry is missing or doesn't check</if>
<must>fail with the mount's `path` and the tree's first error</must>
</rule>

<rule id="mount_cards" refs="system.docs_generator">
<must>show on the home page a card for each [mounted site](#tools.docs.sites.mounted_site), in the order the [site block](#tools.docs.extending.site_block) writes them, titled with that site's title, with the first sentence of its home page's prose, and linking its folder</must>
</rule>

<rule id="mount_sitemaps" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block) sets `url`</while>
<must>name each [mounted site](#tools.docs.sites.mounted_site)'s sitemap in the root's `robots.txt`, after the root's own</must>
</rule>

<example id="organization_site">
```heron
import("std/schema@1", "std/site@2")

@display("Acme")
acme: package(version = "1.0") {
  @display("Acme")
  front: home {
    tagline = "Specs and docs for every Acme project"
    | Each project's spec, with the docs built from it.

    @display("Read the blog")
    read_blog: action { to = news }
  }

  @display("News")
  news: blog {
    @display("Specs are public")
    public_specs: article {
      date = "2026-11-29"
      authors = ["Acme"]
      | Every project's spec is now published here.
    }
  }

  @display("About")
  about: page {
    | Who builds these projects.
  }
}

site {
  subject = acme
  url = "https://acme.example/"
  mount("shop", "./shop/docs/")
}
```
</example>
