package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An issuer's caFile: none is the system's roots, and a file must hold a
// PEM certificate.
func TestIssuerRoots(t *testing.T) {
	if p, err := issuerRoots(""); p != nil || err != nil {
		t.Fatalf("no caFile: %v %v", p, err)
	}
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.pem")
	if err := os.WriteFile(bad, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := issuerRoots(bad); err == nil || !strings.Contains(err.Error(), "no PEM certificate") {
		t.Fatalf("a file without a certificate: %v", err)
	}
	if _, err := issuerRoots(filepath.Join(dir, "missing.pem")); err == nil {
		t.Fatal("a missing caFile was accepted")
	}
}
