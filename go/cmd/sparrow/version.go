package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/aiviarium/sparrow/go/adminiface"
	"os"
	"runtime/debug"

	"github.com/aiviarium/sparrow/go/compat"
	"github.com/aiviarium/sparrow/go/session"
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

func manifest() compat.Manifest {
	return compat.Manifest{
		Schema:    compat.SchemaVersion,
		Component: "sparrow",
		Version:   buildVersion(),
		Commit:    vcsCommit(),
		Provides: map[string]string{
			"sparrow.protocol": compat.ProtocolVersion(session.ProtocolVersion),
			// The hub serves the admin interface: a component that adds its
			// slice to a hub's document checks it before it picks a release.
			adminiface.Name: adminiface.Version,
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
