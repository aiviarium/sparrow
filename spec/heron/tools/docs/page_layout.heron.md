# Page layout {#page_layout}

Pages share one frame, after Fumadocs: the top bar, the navigation, the page
and a right pane.

<rule id="frame" refs="system.docs_generator">
<must>lay out a page as a top bar with the logo, the tabs of the [site areas](#tools.docs.site.site_area), the lens switcher, search with its shortcut, the version switch and the theme switch</must>
</rule>

<rule id="frame_left" refs="system.docs_generator">
<must>lay out on the left the [area switcher](#tools.docs.site.area_switcher), on a page of one of its areas, above the navigation tree of its [site area](#tools.docs.site.site_area)</must>
</rule>

<rule id="frame_middle" refs="system.docs_generator">
<must>lay out a breadcrumb and the page in the middle</must>
</rule>

<rule id="frame_right" refs="system.docs_generator">
<must>lay out on the right the page's outline, above a call's examples on a page that has them, sticky as the page scrolls</must>
</rule>

<rule id="default_mark" refs="system.docs_generator">
<must>show the site's title alone in the top bar where no [theme package](#tools.docs.extending.theme_package) gives a logo, and link a page icon only where a [theme package](#tools.docs.extending.theme_package) gives one</must>
<then>a site shows its own project's brand, and one without a theme shows none</then>
</rule>

<rule id="nav_pages_only" refs="system.docs_generator">
<must>list in the navigation only pages, the nodes with a page of their own at the lens's depth, and never a node that's an anchor on a page, in every lens</must>
</rule>

<rule id="outline_entries" refs="system.docs_generator">
<must>list in a page's outline the headings it renders, its sections and the nodes it shows as headings, two levels deep, in the order the page shows them</must>
<then>every entry is an anchor on the page, and a term or a rule is never an entry of its own</then>
<example>a page's outline lists a section, and under it the group headed Checker and the example The refund window</example>
</rule>

<rule id="outline_groups" refs="system.docs_generator">
<must>add to the outline, under each section, its headed [subject groups](#tools.docs.rendering.subject_group) and its examples, and the Glossary and Diagnostics headings at any depth</must>
</rule>

<rule id="outline_marks_view" refs="system.docs_generator">
<must>mark the outline's entry of what's in view as the page scrolls, its marker drawn on the outline's rail</must>
</rule>

<rule id="no_outline_of_one" refs="system.docs_generator">
<while>a page's outline would have fewer than two entries</while>
<must_not>show an outline</must_not>
</rule>

<rule id="outline_marks_at_end" refs="system.docs_generator">
<while>the page is scrolled to its end</while>
<must>mark in the outline the last entry whose anchor is on screen</must>
<then>the last parts of a short page are marked as the reader reaches them, though their anchors never reach the top of the window</then>
</rule>

<rule id="outline_first" refs="system.docs_generator">
<while>the right pane contains more than the page's outline, such as a call's request and response examples</while>
<must>show the outline first in the pane</must>
<then>the reader finds where they are on the page in the same place on every page, whatever stands beside it</then>
</rule>

<rule id="outline_fits_window" refs="system.docs_generator">
<must>make a page's outline a scroll area of its own, never taller than the window below the top bar and the right pane's margins</must>
<then>a long outline scrolls inside its own frame, never off the bottom of the screen</then>
</rule>

<rule id="outline_fits_window_screen" refs="system.docs_generator">
<must>show the whole outline on screen while the pane is at its top, with what stands below it in the pane after it</must>
</rule>

<rule id="outline_follows_scroll" refs="system.docs_generator">
<must>keep the outline's marked entry in the outline's view as the page scrolls</must>
<then>scrolling the page always shows where the reader is in the outline, and the outline yields to a reader who scrolls it</then>
</rule>

<rule id="outline_follows_scroll_into_view" refs="system.docs_generator">
<if>the entry marked changes and it isn't in view</if>
<must>scroll the outline, never the page, by as little as brings it into view with an entry's room beside it</must>
</rule>

<rule id="outline_follows_scroll_motion" refs="system.docs_generator">
<if>the entry marked changes and it isn't in view</if>
<must>scroll smoothly while the reader allows motion and at once otherwise</must>
</rule>

<rule id="outline_follows_scroll_manual" refs="system.docs_generator">
<must>leave a scroll of the outline by hand as the reader left it until the entry marked changes</must>
</rule>

<rule id="outline_marker_slides" refs="system.docs_generator">
<while>the reader allows motion</while>
<must>move the outline's marker along the rail when the entry marked changes, sliding it from the entry it marked to the new one's place</must>
</rule>

<rule id="outline_marker_slides_height" refs="system.docs_generator">
<while>the reader allows motion</while>
<must>stretch or shrink it to the new one's height, rather than drawing it there at once</must>
</rule>

<rule id="area_tabs" refs="system.docs_generator">
<while>the site has more than one tab</while>
<must>show in the top bar a tab for each [site area](#tools.docs.site.site_area) in their order, the current one marked, each linking to its area's first page</must>
</rule>

<rule id="area_tabs_groups" refs="system.docs_generator">
<must>show one entry for each [area group](#tools.docs.site.area_group) that opens a menu of its areas</must>
</rule>

<rule id="area_tabs_switcher" refs="system.docs_generator">
<must>show one tab for the [area switcher](#tools.docs.site.area_switcher)'s areas, in the place of the first of them, titled with the area the page is in when it's one of them, else with the first</must>
</rule>

<rule id="area_switcher_shown" refs="system.docs_generator">
<while>a page is in an area of the [area switcher](#tools.docs.site.area_switcher)</while>
<must>show the switcher at the top of the sidebar, above the navigation tree, as the page's area with its icon</must>
<then>a site that documents more than one product lets a reader pick one and see only its navigation</then>
</rule>

<rule id="area_switcher_shown_list" refs="system.docs_generator">
<while>a page is in an area of the [area switcher](#tools.docs.site.area_switcher)</while>
<must>open it to the list of the switcher's areas, each a plain link to its area's first page with its icon, its title and its description, as the [declared area](#tools.docs.site.declared_area) says, the current one marked, that works without a script</must>
</rule>

<rule id="nav_tree" refs="system.docs_generator">
<must>write the navigation of a [site area](#tools.docs.site.site_area) as one tree on every page, in every lens: every page's entry</must>
<then>moving between pages never closes a branch and leaves an entry followed where it was</then>
</rule>

<rule id="nav_tree_branches" refs="system.docs_generator">
<must>make each branch a disclosure whose label links to its page and whose chevron opens and closes it in place without leaving the page, the current page's ancestors open</must>
</rule>

<rule id="nav_tree_links" refs="system.docs_generator">
<must>make every entry a link away without a script</must>
</rule>

<rule id="nav_children_aligned" refs="system.docs_generator">
<while>an entry of the navigation's tree shows an icon, or keeps an icon's space</while>
<must>start the text of each entry of its branch where its own text starts, after the icon and the gap beside it, and draw the branch's guide line down through the middle of the icon</must>
<then>an entry's children, which don't show icons, start at its label's text and still read as its own</then>
</rule>

<rule id="nav_children_nested" refs="system.docs_generator">
<while>an entry of the navigation's tree doesn't show an icon or keep an icon's space, as a sub-item doesn't</while>
<must>start the text of each entry of its branch an icon and its gap right of its own text, and draw the branch's guide line where the middle of an icon would stand at the start of its text</must>
<then>each level below the first steps right by the same amount, with its guide, and a deep tree reads as nested</then>
</rule>

<rule id="nav_tree_keyboard" refs="system.docs_generator">
<must>let the keyboard move through the navigation's tree as the WAI-ARIA tree view pattern does: one tab stop, the up and down arrows between the entries in view</must>
</rule>

<rule id="nav_tree_keyboard_branches" refs="system.docs_generator">
<must>let the right arrow open a branch or enter it, the left arrow close a branch or leave it, Home and End, and type-ahead by an entry's first letters</must>
</rule>

<rule id="nav_scroll_kept" refs="system.docs_generator">
<must>keep the navigation as the reader left it, from one page of a site to the next and across a reload, for each lens's site and [site area](#tools.docs.site.site_area) apart</must>
<then>following a link far down the navigation leaves the navigation where it was</then>
</rule>

<rule id="nav_scroll_kept_branches" refs="system.docs_generator">
<must>keep the branches the reader left open, in `localStorage`</must>
</rule>

<rule id="nav_scroll_kept_entry" refs="system.docs_generator">
<must>keep the entry the reader followed where it was on screen, or else the scroll position, in `sessionStorage`, restored before the page paints</must>
</rule>

<rule id="nav_scroll_kept_default" refs="system.docs_generator">
<must>scroll the current page's entry into view where nothing is kept</must>
</rule>

<rule id="lens_switcher" refs="system.docs_generator">
<while>the site builds more than one [lens](#tools.docs.lenses.lens_kind)</while>
<must>show in the top bar, right beside the version switch, a dropdown captioned as the view, its options the `title` of each lens in the order of the site block's `lenses`, the current one selected</must>
</rule>

<rule id="lens_switcher_script" refs="system.docs_generator">
<while>the site builds more than one [lens](#tools.docs.lenses.lens_kind)</while>
<must>make each a plain link that works without a script, drawn as the version switch's select once a script runs</must>
</rule>

<rule id="no_switcher_alone" refs="system.docs_generator">
<while>the site builds one lens</while>
<must_not>show a lens switcher</must_not>
</rule>

<rule id="narrow_screens" refs="system.docs_generator">
<when>the window is 1180 px wide or less</when>
<must>drop the right pane below the page, and at 820 px or less show the page alone, with the navigation behind a button</must>
</rule>

<rule id="theme_before_paint" refs="system.docs_generator">
<must>apply the theme the reader chose, kept in `localStorage` as `heron-theme`, before the page paints, and follow the system's light or dark preference until one is chosen</must>
</rule>

<rule id="theme_before_paint_head" refs="system.docs_generator">
<must>declare the page's colour schemes and set the canvas to the theme's page colour in the page's head, to give the canvas the theme before the stylesheet loads, in every browser</must>
</rule>

<rule id="frame_uses_window" refs="system.docs_generator">
<while>the window is wider than 1180 px</while>
<must>lay the frame out as three panes inside the window's width, up to a maximum of 1920 px and centred beyond it</must>
<then>the content has the same width and the same x on every page at any window width, so moving between pages never changes it, and the room on either side of it is equal</then>
</rule>

<rule id="frame_uses_window_sides" refs="system.docs_generator">
<must>put the navigation at the frame's left edge and the right pane at its right edge, each as wide on every page at any window width</must>
</rule>

<rule id="frame_uses_window_right" refs="system.docs_generator">
<must>keep the right pane as wide whether it has an outline, an outline above a call's examples, the examples alone or nothing</must>
</rule>

<rule id="frame_uses_window_page" refs="system.docs_generator">
<must>put the page in the space between them, at one width that depends only on the window, clamped between about 560 and 760 px, centred in that space</must>
</rule>

<rule id="stable_frame" refs="system.docs_generator">
<must>give the content the same width and start it at the same distance from the window's left edge on every page that has the navigation, whatever the page or the right side of it holds</must>
<then>moving between pages never slides the content sideways or shows a half-built page</then>
</rule>

<rule id="stable_frame_paint" refs="system.docs_generator">
<must>paint a page whole, never before its frame, the navigation, the page and what stands beside it, is parsed</must>
</rule>

<rule id="pages_in_place" refs="system.docs_generator">
<while>a script runs and the page is served over HTTP</while>
<must>show a page that a link, the search or going back or forward leads to within the same lens's site in place</must>
<then>moving between pages never shows a blank or light canvas between two pages, in any browser</then>
</rule>

<rule id="pages_in_place_swap" refs="system.docs_generator">
<while>a script runs and the page is served over HTTP</while>
<must>fetch it and swap in its top bar and frame in one step, without loading a new document, and update the address, the title and the history</must>
</rule>

<rule id="pages_in_place_links" refs="system.docs_generator">
<while>a script runs and the page is served over HTTP</while>
<must>keep every link a plain link that works without a script</must>
</rule>

<rule id="page_focus_in_place" refs="system.docs_generator">
<when>a page is shown in place</when>
<must>move the focus to the page's main pane, as a load leaves it, and draw no focus ring around it, whether the link was followed by the pointer or the keyboard</must>
<then>a screen reader and the next Tab start at the new page, and focus rings stay on controls and links</then>
</rule>

<rule id="page_transitions" refs="system.docs_generator">
<while>the reader allows motion</while>
<must>move between pages of a site with a view transition that keeps the top bar and the navigation in place, where the browser supports one</must>
</rule>

<rule id="page_transitions_kind" refs="system.docs_generator">
<must>use a same-document transition for a page shown in place and a cross-document one for a page loaded whole</must>
</rule>

<rule id="quiet_scrollers" refs="system.docs_generator">
<must>keep the scroll areas inside a page, the navigation, the right pane, code blocks and wide [tables](#sparrow.language.markup.components.table), quiet: a thin scrollbar that shows only while the pointer or focus is on its area, never a scrollbar at rest</must>
</rule>

<rule id="quiet_scrollers_nav" refs="system.docs_generator">
<must>keep the navigation's at its pane's outer edge, the whole height under the top bar, clear of its entries and their chevrons</must>
</rule>

<rule id="quiet_scrollers_example" refs="system.docs_generator">
<must>show a long example in a panel by its start with a button for the rest, rather than as a scroll area inside the scrolling pane</must>
</rule>

<rule id="controls_look_like_controls" refs="system.docs_generator">
<must>make every control of the top bar read as one at rest, not only on hover</must>
</rule>

<rule id="controls_look_like_controls_tabs" refs="system.docs_generator">
<must>draw the tabs of the [site areas](#tools.docs.site.site_area) with the current one's name in the [project colour](#tools.docs.design_system.project_colour)</must>
</rule>

<rule id="controls_look_like_controls_selects" refs="system.docs_generator">
<must>draw the lens switcher and the version switch as selects in the theme on a grey fill, that the keyboard opens and moves through</must>
</rule>

<rule id="controls_look_like_controls_search" refs="system.docs_generator">
<must>draw search as a field on a grey fill with a prompt and its shortcut in a key cap, and the theme switch as an icon button</must>
</rule>

<rule id="controls_look_like_controls_focus" refs="system.docs_generator">
<must>give each a focus ring on keyboard focus</must>
</rule>

<rule id="steps_joined" refs="system.docs_generator">
<must>join the number of each step of an [authored page](#language.markup.authored_pages.authored_page)'s steps to the next step's number with a vertical line, as a stepper does</must>
</rule>

<rule id="asset_versions" refs="system.docs_generator">
<must>link the theme's stylesheet and script with a version of their content in the URL, so a changed asset has a new URL</must>
</rule>

<rule id="prefetch_links" refs="system.docs_generator">
<should>prefetch a page of the same site as the reader is about to follow a link to it</should>
</rule>
