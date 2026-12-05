package main

import (
	"context"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/web"
)

func TestIssuerIDs(t *testing.T) {
	t.Parallel()
	c := &Config{Issuers: []IssuerConfig{
		{Issuer: "https://Login.Example.com/"},
		{Issuer: "https://idp.example.com/tenant-b", ID: "tenant-b"},
	}}
	if err := c.normalizeIssuers(); err != nil {
		t.Fatal(err)
	}
	if c.Issuers[0].ID != "login.example.com" || c.Issuers[0].Issuer != "https://Login.Example.com" || c.Issuers[1].ID != "tenant-b" {
		t.Fatalf("%+v", c.Issuers)
	}
	for name, is := range map[string][]IssuerConfig{
		"same host":    {{Issuer: "https://idp.example.com/a"}, {Issuer: "https://idp.example.com/b"}},
		"same url":     {{Issuer: "https://idp.example.com", ID: "a"}, {Issuer: "https://idp.example.com/", ID: "b"}},
		"bad id":       {{Issuer: "https://idp.example.com", ID: "IdP One"}},
		"no url":       {{ID: "a"}},
		"no host":      {{Issuer: "idp"}},
		"upper in set": {{Issuer: "https://idp.example.com", ID: "Login"}},
	} {
		if err := (&Config{Issuers: is}).normalizeIssuers(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestPickIssuer(t *testing.T) {
	t.Parallel()
	d := &web.AuthDiscovery{Issuers: []web.OIDCDiscoveryInfo{{ID: "a", Issuer: "https://a"}, {ID: "b", Issuer: "https://b"}}}
	if is, err := pickIssuer(d, ""); err != nil || is.ID != "a" {
		t.Fatalf("%+v %v", is, err)
	}
	if is, err := pickIssuer(d, "b"); err != nil || is.ID != "b" {
		t.Fatalf("%+v %v", is, err)
	}
	if _, err := pickIssuer(d, "c"); err == nil || !strings.Contains(err.Error(), "a, b") {
		t.Fatalf("%v", err)
	}
	// A hub that lists only the first issuer as oidc.
	old := &web.AuthDiscovery{OIDC: &web.OIDCDiscoveryInfo{Issuer: "https://a"}}
	if is, err := pickIssuer(old, ""); err != nil || is.Issuer != "https://a" {
		t.Fatalf("%+v %v", is, err)
	}
	if _, err := pickIssuer(&web.AuthDiscovery{Modes: []string{"bearer"}}, ""); err == nil {
		t.Fatal("no issuer")
	}
}

// TestRunRefusesStaticPrincipalOfTrustedIssuer: only an issuer vouches for
// its people.
func TestRunRefusesStaticPrincipalOfTrustedIssuer(t *testing.T) {
	t.Parallel()
	cfg := &Config{WebSocket: "127.0.0.1:0", WebSocketPlain: true, DataDir: t.TempDir(),
		Issuers:   []IssuerConfig{{Issuer: "https://login.example.com"}},
		Bootstrap: []BootstrapAdmin{{Principal: "user:ada@login.example.com", Credential: "adm"}}}
	err := Run(context.Background(), cfg, newLogger("error"), func(Addrs) { t.Error("started") })
	if err == nil || !strings.Contains(err.Error(), "vouches") {
		t.Fatalf("%v", err)
	}
}
