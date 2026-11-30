// Command sparrow is Sparrow in one program: the hub, its administration,
// the web client, and the client and node modes that let any program talk
// to a hub.
//
//	sparrow hub -config hub.json          run a hub (serves the web client at /)
//	sparrow admin -url URL COMMAND        drive a hub's sparrow.hub.admin
//	sparrow login https://hub.example     sign in and keep the sign-in
//	sparrow facets | describe FACET       what the hub offers you
//	sparrow call FACET METHOD [JSON]      call a method, JSON in and out
//	sparrow rpc                           JSON-RPC over standard input and output
//	sparrow node init | run node.json     a node made of commands, joined by enrollment
//	sparrow web export DIR|FILE.zip       write the web client's files
//	sparrow app install | update | open   the desktop app, from GitHub releases
//	sparrow echo -hub URL ...             an example node
//	sparrow version
//
// Client commands find the hub in -hub or SPARROW_HUB.
//
// Run a command with -h for its flags.
package main

import (
	"fmt"
	"os"
	"runtime/debug"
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
		{"login", "sign in to a hub (login [-token T|-] URL)", loginMain},
		{"logout", "forget the sign-in for a hub", logoutMain},
		{"facets", "list the facets the hub offers you", facetsMain},
		{"describe", "show a facet's methods and types", describeMain},
		{"call", "call a method (call FACET METHOD [JSON])", callMain},
		{"rpc", "JSON-RPC 2.0 over standard input and output", rpcMain},
		{"node", "run a node made of commands (node init|check|run)", nodeMain},
		{"web", "export the web client (web export DIR|FILE.zip)", webMain},
		{"app", "install, update or open the desktop app", appMain},
		{"echo", "run the example echo node", echoMain},
		{"version", "print the version", func([]string) { fmt.Println(version()) }},
	}
}

func version() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		v := bi.Main.Version
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 12 {
				v += " " + s.Value[:12]
			}
		}
		return "sparrow " + v
	}
	return "sparrow (unknown version)"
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
