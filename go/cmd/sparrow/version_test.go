package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/compat"
)

func TestManifest(t *testing.T) {
	m := manifest()
	if m.Schema != 1 || m.Component != "sparrow" {
		t.Fatalf("manifest = %+v", m)
	}
	if m.Provides["sparrow.protocol"] != "2.0.0" || m.Provides["sparrow.hub.admin"] == "" || len(m.Provides) != 2 {
		t.Fatalf("provides = %v", m.Provides)
	}
}

func TestBuildVersion(t *testing.T) {
	old := version
	defer func() { version = old }()
	version = ""
	if v := buildVersion(); !strings.HasPrefix(v, "0.0.0-dev") {
		t.Fatalf("dev build reports %q", v)
	}
	version = "1.2.3"
	if v := buildVersion(); v != "1.2.3" {
		t.Fatalf("stamped build reports %q", v)
	}
}

func TestManifestIsValid(t *testing.T) {
	oldV, oldC := version, commit
	defer func() { version, commit = oldV, oldC }()
	version, commit = "1.2.3", strings.Repeat("ab", 20)
	data, err := json.Marshal(manifest())
	if err != nil {
		t.Fatal(err)
	}
	m, err := compat.ParseManifest(data)
	if err != nil {
		t.Fatalf("the manifest of a release build is not valid: %v", err)
	}
	if m.Version != "1.2.3" {
		t.Fatalf("version %q", m.Version)
	}
}
