package main

import (
	"context"
	"encoding/hex"
	"net/http"
	"slices"
	"sort"
	"testing"

	"connectrpc.com/connect"
	"connectrpc.com/grpcreflect"
)

// A hub answers gRPC server reflection over TLS and HTTP/2 with the
// services the caller sees (sparrow.bridges.grpc.host.reflection).
func TestHubAnswersReflection(t *testing.T) {
	t.Parallel()
	cfg := &Config{Listen: []ListenConfig{{Addr: "127.0.0.1:0"}}, Web: WebConfig{Enabled: true}, SelfSigned: true,
		Anonymous: true, DataDir: t.TempDir(), hostAll: true, Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}}}
	a := runHub(t, cfg)
	hash, _ := hex.DecodeString(a.CertHash)
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: clientTLS(hash), ForceAttemptHTTP2: true}}
	cs := grpcreflect.NewClient(c, a.Web, connect.WithGRPC()).NewStream(context.Background())
	defer cs.Close()
	names, err := cs.ListServices()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range names {
		got = append(got, string(n))
	}
	sort.Strings(got)
	for _, want := range []string{"sparrow.nodes.v1.NodesService", "grpc.reflection.v1.ServerReflection"} {
		if !slices.Contains(got, want) {
			t.Errorf("the hub lists %v, not %s", got, want)
		}
	}
}
