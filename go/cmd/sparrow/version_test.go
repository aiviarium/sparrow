package main

import (
	"strings"
	"testing"
)

func TestManifest(t *testing.T) {
	m := manifest()
	if m.Schema != 1 || m.Component != "sparrow" {
		t.Fatalf("manifest = %+v", m)
	}
	if m.Provides["sparrow.protocol"] != "2.0.0" || m.Provides["sparrow.host-api"] == "" {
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
