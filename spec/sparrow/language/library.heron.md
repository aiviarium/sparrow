# Library {#library}

Another program can take [Heron files](#language.core_format.files.heron_file) as its own input,
such as a definition its users write in a package of kinds the program provides. The
[library](#system.library) lets it check and evaluate such a tree in its own process, without
the `heron` command, the network or a file outside what it hands over. The tree's code runs only
when the program calls a task, and then without any
[grant](#language.scripting.permissions.grant).

<rule id="library_package" refs="system.library">
<must>offer a Go package that a program outside Heron's own module can import, at the same version as the `heron` command it's released with</must>
</rule>

<rule id="library_same_checks" refs="system.library">
<must>check a tree with the same parser, checker and interpreter as the `heron` command, so the same files and packages give the same diagnostics</must>
</rule>

<rule id="library_given_files" refs="system.library">
<must>read a tree only from a file system and an entry file in it that the caller gives</must>
<then>an include or a file import that leads out of that file system is reported as no such file</then>
</rule>

<rule id="library_supplied_packages" refs="system.library">
<must>resolve an import entry the caller supplies a package for to the files the caller gives for it, checked like any package, without installing anything</must>
<example>a program that supplies `git+https://example.com/acme//kinds@v1` lets a tree import it without `heron.lock` or the network</example>
</rule>

<rule id="library_no_std_override" refs="system.library">
<must_not>let a supplied package take the name of a standard package</must_not>
</rule>

<rule id="library_closed_imports" refs="system.library">
<must>resolve only the standard packages the caller allows, the packages it supplies and the tree's own files, and report any other import as an unknown package</must>
<then>the library doesn't read `heron.lock` or fetch a package</then>
</rule>

<rule id="library_nodes" refs="system.library">
<must>answer the nodes of a checked tree, each with its path, its kind and the package that declares the kind, its parameters, its arguments and members as plain values, its annotations and its doc comment</must>
</rule>

<rule id="library_plain_values" refs="system.library">
<must>give a value as null, a boolean, an integer, a float, a string, bytes, a list or a map with string keys, and a reference as the path of the node it names</must>
</rule>

<rule id="library_types" refs="system.library">
<must>answer a record type's members, and a node's parameters, in order, each with its name as written, its type, its default, whether it's optional, its annotations and its doc comment</must>
</rule>

<rule id="library_diagnostics" refs="system.library">
<must>answer a tree's diagnostics with its nodes, each with its file, line and [column](#language.grammar.lexical.column), its severity and its message</must>
<then>the caller decides whether a tree with errors is usable</then>
</rule>

<rule id="library_task_calls" refs="system.library">
<must>call a task of a checked tree by its path with argument values the caller gives, and answer its return value as a plain value or the error it throws</must>
</rule>

<rule id="library_no_grants" refs="system.library">
<must>run the code it calls without any [grant](#language.scripting.permissions.grant), so that reading or writing a file, the tree's own files included, starting a program or sending a request throws the func's error as a missing [grant](#language.scripting.permissions.grant) does</must>
<then>the library doesn't ask for a [grant](#language.scripting.permissions.grant) or read the [permissions file](#language.scripting.permissions.permissions_file)</then>
</rule>

<rule id="library_no_environment" refs="system.library">
<must>hide environment variables, the clock and randomness from the code it calls</must>
<then>two calls with the same arguments return the same value</then>
</rule>

<rule id="library_no_output" refs="system.library">
<must>return what the code it calls prints with the call's result, and write it neither to standard output, standard error nor a file</must>
</rule>

<rule id="library_no_records" refs="system.library">
<must_not>keep a run record of a task it calls</must_not>
</rule>

<rule id="library_bounded" refs="system.library">
<must>stop checking or running when the caller's context ends, or once a run takes more steps than a budget the caller sets, and say which of the two stopped it</must>
</rule>
