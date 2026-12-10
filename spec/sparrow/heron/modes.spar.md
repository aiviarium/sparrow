<section id="modes" @display="Usage modes" @icon="route">
Heron supports three ways of using it. A repository can start in any of them and move toward
the spec-first mode as its spec grows.

<term id="setup_mode" @display="Setup only">
A repository that uses Heron for its tasks, CI and development setup, with no spec or docs
tree. Its tree holds [tasks](#sparrow.language.scripting.tasks) and `std/impl` projects, and nothing
from `std/spec`.
</term>

<term id="derived_mode" @display="Derived spec">
A repository that writes a spec and docs after the fact, describing a system that already
exists. It's supported for importing a system and adopting Heron gradually, but it's an
anti-pattern as a steady state: the spec follows the code, so it can't prevent drift.
</term>

<term id="spec_first_mode" @display="Spec first">
The intended mode. The spec describes the whole system, and a feature enters the spec before
its code. Implementation trees point up at the spec they implement, and Heron checks them
against it, so the spec and the code can't drift apart.
</term>

<rule id="setup_mode_works" refs="sparrow.language.system.checker">
<must>check, run and generate agent setup for a tree without a spec node, as fully as for a spec tree</must>
<then>a [setup-only](#modes.setup_mode) repository doesn't need a spec to use Heron's tasks, CI and agent output</then>
</rule>

<rule id="modes_share_kinds" refs="sparrow.language.system.checker">
<must>read a [derived](#modes.derived_mode) and a [spec-first](#modes.spec_first_mode) tree with the same kinds and rules</must>
<then>a derived tree becomes spec-first by changing how it's written, never by changing its format</then>
</rule>

<rule id="spec_points_nowhere_down" refs="actors.author">
<must_not>name an implementation's directory, file, task or check in a spec node</must_not>
<instead>the implementation tree points up at the spec, with `std/impl` projects and the tasks that check its rules</instead>
</rule>
</section>
