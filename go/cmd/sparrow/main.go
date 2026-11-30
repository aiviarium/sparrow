// Command sparrow is Sparrow in one program: the hub, its administration,
// the web client, and the client and node modes that let any program talk
// to a hub.
//
//	sparrow hub -config hub.json          run a hub (serves the web client at /)
//	sparrow admin -url URL COMMAND        drive a hub's sparrow.hub.admin
//	sparrow web export DIR|FILE.zip       write the web client's files
//	sparrow echo -hub URL ...             an example node
//	sparrow version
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
		{"web", "export the web client (web export DIR|FILE.zip)", webMain},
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
