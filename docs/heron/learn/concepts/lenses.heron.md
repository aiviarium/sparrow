<concept id="lenses" @display="Lenses">
A tree has more than one kind of reader, and the docs show each the part it needs. Each
lens is one of these views. The site you're reading has three: `user`, at the site's root,
for you as a developer who uses Heron: the pages written for you and the full reference,
each rule on one line you open when you need it; `contributor`, for the people who work on
Heron itself: every rule in full, with the parts of the system, the gaps and the
[contract coverage](#heron.language.specifications.traceability.contract_coverage); and `explore`, the whole tree.
Each has the same navigation, of the pages it shows. The switcher in the top bar moves
between them and keeps your place.

The lenses are built from the same tree in the same run. No view can say something
another contradicts. A tree chooses its lenses in its [site_block], as
`site { lenses = [user, contributor, explore] }`, can declare its own with `lens`, and
marks a node or a run of prose `@lens(contributor)` to keep it to the lenses it names.
</concept>
