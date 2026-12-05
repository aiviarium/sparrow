package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"strconv"

	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/web"
)

// version is the release version, stamped by the release build with
//
//	-X main.version=X.Y.Z
//
// A build without it reports 0.0.0-dev+<commit>, which is not a release.
var version string

// commit is the full commit hash, stamped with -X main.commit=<hash>. Without
// it the commit comes from the build's VCS information, when it has any.
var commit string

// Manifest is the release.json of a build: what it is, and the contracts it
// provides and requires. Every value is generated from the code.
type Manifest struct {
	Schema    int               `json:"schema"`
	Component string            `json:"component"`
	Version   string            `json:"version"`
	Commit    string            `json:"commit,omitempty"`
	Provides  map[string]string `json:"provides"`
	Requires  map[string]string `json:"requires"`
}

func vcsCommit() string {
	if commit != "" {
		return commit
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" {
				return s.Value
			}
		}
	}
	return ""
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if c := vcsCommit(); len(c) >= 12 {
		return "0.0.0-dev+" + c[:12]
	}
	return "0.0.0-dev"
}

func manifest() Manifest {
	return Manifest{
		Schema:    1,
		Component: "sparrow",
		Version:   buildVersion(),
		Commit:    vcsCommit(),
		Provides: map[string]string{
			"sparrow.protocol": strconv.Itoa(session.ProtocolVersion) + ".0.0",
			"sparrow.host-api": web.HostAPIVersion,
		},
		Requires: map[string]string{},
	}
}

func versionMain(args []string) {
	fs := flag.NewFlagSet("version", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "print the release manifest as JSON")
	fs.Parse(args)
	if !*asJSON {
		fmt.Println("sparrow " + buildVersion())
		return
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(manifest()); err != nil {
		fmt.Fprintln(os.Stderr, "sparrow:", err)
		os.Exit(1)
	}
}
