// Command sparrow is Sparrow in one program: the hub, its administration,
// the web client, and the client and node modes that let any program talk
// to a hub.
//
//	sparrow hub -config hub.json          run a hub (serves the web client at /)
//	sparrow admin -url URL COMMAND        drive a hub's sparrow.hub.admin
//	sparrow login https://hub.example     sign in and keep the sign-in
//	sparrow facets | describe FACET       what the hub offers you
//	sparrow call FACET METHOD [JSON]      call a method, JSON in and out (streams followed)
//	sparrow watch                         the facets now, then each change as it happens
//	sparrow rpc                           JSON-RPC over standard input and output
//	sparrow key new | show | upgrade FILE  key files for key sign-in
//	sparrow node init | run node.json     a node made of commands, joined by enrollment
//	sparrow echo -hub URL ...             an example node
//	sparrow check | fmt | generate | install   the language's commands, on Sparrow trees
//	sparrow version [--json]             the version, or the release manifest
//
// Client commands find the hub in -hub or SPARROW_HUB.
//
// Run a command with -h for its flags.
package main

import (
	"fmt"
	"os"
)

type command struct {
	name, usage string
	run         func(args []string)
}

var commands []command

func init() {
	commands = []command{
		{"hub", "run a hub", hubMain},
		{"admin", "drive a hub's sparrow.hub.admin", adminMain},
		{"login", "sign in to a hub (login [-token T|-] [-issuer ID] URL)", loginMain},
		{"logout", "forget the sign-in for a hub", logoutMain},
		{"facets", "list the facets the hub offers you", facetsMain},
		{"describe", "show a facet's methods and types", describeMain},
		{"call", "call a method (call FACET METHOD [JSON])", callMain},
		{"watch", "follow the facets the hub offers you as they change", watchMain},
		{"rpc", "JSON-RPC 2.0 over standard input and output", rpcMain},
		{"key", "make and upgrade key files (key new|show|upgrade)", keyMain},
		{"node", "run a node made of commands (node init|check|run)", nodeMain},
		{"echo", "run the example echo node", echoMain},
		{"check", "check the trees of entry points (check [--json] [--watch] [--profile NAME] [ENTRY…])", langCommand("check")},
		{"fmt", "format Sparrow files (fmt [--check] [--stdout] [PATH…])", langCommand("fmt")},
		{"generate", "write the files of generation targets (generate [--entry FILE] [--profile NAME] [TARGET…])", langCommand("generate")},
		{"install", "install the packages a tree imports as spar.lock pins them (install [--update])", langCommand("install")},
		{"version", "print the version (version [--json] for the release manifest)", versionMain},
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: sparrow COMMAND [ARGS]\n\ncommands:")
	for _, c := range commands {
		fmt.Fprintf(os.Stderr, "  %-10s %s\n", c.name, c.usage)
	}
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	name := os.Args[1]
	for _, c := range commands {
		if c.name == name {
			c.run(os.Args[2:])
			return
		}
	}
	if name == "-h" || name == "--help" || name == "help" {
		usage()
		return
	}
	fmt.Fprintf(os.Stderr, "sparrow: unknown command %q\n", name)
	usage()
	os.Exit(2)
}
