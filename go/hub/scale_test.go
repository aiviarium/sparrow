//go:build hubbench

// The hub at fleet scale, over the mem binding (make bench-hub). Not part
// of the normal test run: it needs the hubbench build tag.
//
//	go test -tags hubbench -run TestHubScale -v -timeout 15m ./hub
//
// Two shapes, both with 20 client sessions that see everything (ops) and
// 20 that see 10 nodes (alice):
//
//   - features: HUBBENCH_NODES nodes (100) with HUBBENCH_FACETS feature
//     facets each (100), the same HUBBENCH_FACETS definitions on every
//     node, differing only in name and facet ID.
//   - hosts: HUBBENCH_HOSTS nodes (300) with three facets each that carry
//     the host's ID in an annotation, so no two are alike (the shape of
//     rookery spike 5).
//
// HUBBENCH_SHAPES picks the shapes (features,hosts).
package hub

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/wire"
)

func benchEnv(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil && v > 0 {
		return v
	}
	return def
}

const (
	benchOps   = 20 // sessions that see everything
	benchAlice = 20 // sessions that see 10 nodes
)

// Budgets of the features shape.
const (
	budgetSchemaBytes = 2 << 20
	budgetSessionMiB  = 30
	budgetCommit      = 2 * time.Second
)

func benchNop(context.Context, *session.ServerCall) (any, error) { return nil, nil }

var (
	benchUse    = nd.Annotate("sparrow.level", cbor.AppendText(nil, "use"))
	benchManage = nd.Annotate("sparrow.level", cbor.AppendText(nil, "manage"))
)

// featureFacet is feature k as node id publishes it: the same definition
// on every node, about 1.5 KB.
func featureFacet(id string, k int) *nd.Facet {
	b := nd.NewFacet(id+".feat-"+strconv.Itoa(k), "1.0.0")
	p := "F" + strconv.Itoa(k)
	state, _ := b.Enum(p+"State", "absent", "applying", "applied", "failed")
	status := b.Struct(p+"Status", nd.Field("state", state), nd.Field("version", nd.String), nd.Field("since", nd.Timestamp),
		nd.OptionalField("message", nd.String), nd.Field("settings", nd.Map(nd.String, nd.String)))
	cfg := b.Struct(p+"Config", nd.Field("enabled", nd.Bool), nd.Field("params", nd.Map(nd.String, nd.Dynamic)),
		nd.OptionalField("profile", nd.String))
	ev := b.Struct(p+"Event", nd.Field("time", nd.Timestamp), nd.Field("level", nd.String), nd.Field("text", nd.String))
	s := b.Service(p)
	s.Method("status", nd.Unit, status, benchNop, nd.Idempotent(), benchUse)
	s.Method("watch", nd.Unit, nd.Stream(status), benchNop, benchUse)
	s.Method("configure", cfg, nd.Unit, benchNop, benchManage)
	s.Method("apply", cfg, nd.Stream(ev), benchNop, benchManage)
	s.Method("logs", nd.Unit, nd.Stream(ev), benchNop, benchUse)
	for j := 0; j < k%5; j++ {
		s.Method("extra"+strconv.Itoa(j), nd.Unit, nd.String, benchNop, benchUse)
	}
	return b.MustBuild()
}

// hostFacets are the facets of rookery spike 5: host.<id> with about 23
// methods and two service facets, each annotated with the host ID.
func hostFacets(id string) []*nd.Facet {
	hid := strings.TrimPrefix(id, "host.")
	b := nd.NewFacet(id, "1.0.0").Annotation("rookery.host.id", cbor.AppendText(nil, hid))
	state, _ := b.Enum("HostState", "ready", "applying", "degraded", "offline")
	status := b.Struct("Status",
		nd.Field("state", state), nd.Field("hostname", nd.String), nd.Field("os", nd.String),
		nd.Field("kernel", nd.String), nd.Field("arch", nd.String), nd.Field("uptimeS", nd.Uint),
		nd.Field("load", nd.List(nd.Float64)), nd.Field("memTotal", nd.Uint), nd.Field("memFree", nd.Uint),
		nd.Field("diskTotal", nd.Uint), nd.Field("diskFree", nd.Uint), nd.Field("rookeryd", nd.String),
		nd.OptionalField("lastApply", nd.Timestamp), nd.Field("features", nd.List(nd.String)))
	action := b.Struct("Action", nd.Field("name", nd.String), nd.Field("title", nd.String),
		nd.OptionalField("description", nd.String), nd.Field("params", nd.Map(nd.String, nd.String)), nd.Field("level", nd.String))
	runIn := b.Struct("RunAction", nd.Field("name", nd.String), nd.Field("args", nd.Map(nd.String, nd.Dynamic)))
	jobRef := b.Struct("JobRef", nd.Field("job", nd.String))
	size := b.Struct("Size", nd.Field("rows", nd.Uint), nd.Field("cols", nd.Uint))
	open := b.Struct("OpenSession", nd.OptionalField("command", nd.List(nd.String)), nd.OptionalField("user", nd.String),
		nd.Field("size", size), nd.Field("env", nd.Map(nd.String, nd.String)), nd.Field("io", nd.ByteStream()))
	sessInfo := b.Struct("SessionInfo", nd.Field("id", nd.String), nd.Field("user", nd.String),
		nd.Field("command", nd.List(nd.String)), nd.Field("started", nd.Timestamp), nd.Field("attached", nd.Uint))
	resize := b.Struct("Resize", nd.Field("id", nd.String), nd.Field("size", size))
	attach := b.Struct("Attach", nd.Field("id", nd.String), nd.Field("io", nd.ByteStream()))
	path := b.Struct("Path", nd.Field("path", nd.String))
	entry := b.Struct("DirEntry", nd.Field("name", nd.String), nd.Field("size", nd.Uint), nd.Field("mode", nd.Uint),
		nd.Field("mtime", nd.Timestamp), nd.Field("dir", nd.Bool), nd.OptionalField("link", nd.String))
	write := b.Struct("WriteFile", nd.Field("path", nd.String), nd.Field("mode", nd.Uint), nd.Field("data", nd.ByteStream()))
	unit := b.Struct("Unit", nd.Field("name", nd.String), nd.Field("active", nd.String), nd.Field("sub", nd.String),
		nd.Field("description", nd.String))
	unitOp, _ := b.Enum("UnitOp", "start", "stop", "restart", "reload", "enable", "disable")
	unitCtl := b.Struct("UnitControl", nd.Field("name", nd.String), nd.Field("op", unitOp))
	logQ := b.Struct("LogQuery", nd.OptionalField("unit", nd.String), nd.OptionalField("since", nd.Timestamp),
		nd.OptionalField("lines", nd.Uint), nd.Field("follow", nd.Bool), nd.OptionalField("grep", nd.String))
	logLine := b.Struct("LogLine", nd.Field("time", nd.Timestamp), nd.Field("unit", nd.String), nd.Field("priority", nd.Uint),
		nd.Field("message", nd.String))
	secret := b.Struct("SecretPut", nd.Field("name", nd.String), nd.Field("value", nd.Bytes), nd.OptionalField("owner", nd.String))
	reg := b.Struct("RegistryLogin", nd.Field("registry", nd.String), nd.Field("user", nd.String), nd.Field("password", nd.Bytes))
	apply := b.Struct("Apply", nd.Field("job", nd.String), nd.Field("profile", nd.String), nd.Field("bundle", nd.ByteStream()),
		nd.Field("check", nd.Bool))
	applyEv := b.Struct("ApplyEvent", nd.Field("time", nd.Timestamp), nd.Field("task", nd.String), nd.Field("host", nd.String),
		nd.Field("status", nd.String), nd.OptionalField("output", nd.String))
	renew := b.Struct("MeshRenew", nd.Field("publicKey", nd.Bytes))
	cert := b.Struct("MeshCert", nd.Field("cert", nd.Bytes), nd.Field("cas", nd.List(nd.Bytes)), nd.Field("expires", nd.Timestamp))
	svcInfo := b.Struct("Service", nd.Field("facet", nd.String), nd.Field("plugin", nd.String), nd.Field("name", nd.String),
		nd.Field("state", nd.String))
	s := b.Service("Host")
	s.Method("status", nd.Unit, status, benchNop, nd.Idempotent(), benchUse)
	s.Method("watchStatus", nd.Unit, nd.Stream(status), benchNop, benchUse)
	s.Method("actions", nd.Unit, nd.List(action), benchNop, nd.Idempotent(), benchUse)
	s.Method("run", runIn, jobRef, benchNop, benchManage)
	s.Method("open", open, nd.ByteStream(), benchNop, benchManage)
	s.Method("openAgent", open, nd.ByteStream(), benchNop, benchUse)
	s.Method("sessions", nd.Unit, nd.List(sessInfo), benchNop, benchUse)
	s.Method("resize", resize, nd.Unit, benchNop, benchUse)
	s.Method("attach", attach, nd.ByteStream(), benchNop, benchManage)
	s.Method("list", path, nd.List(entry), benchNop, benchUse)
	s.Method("stat", path, entry, benchNop, benchUse)
	s.Method("read", path, nd.ByteStream(), benchNop, benchManage)
	s.Method("write", write, nd.Unit, benchNop, benchManage)
	s.Method("remove", path, nd.Unit, benchNop, benchManage)
	s.Method("units", nd.Unit, nd.List(unit), benchNop, benchUse)
	s.Method("control", unitCtl, nd.Unit, benchNop, benchManage)
	s.Method("logs", logQ, nd.Stream(logLine), benchNop, benchUse)
	s.Method("putSecret", secret, nd.Unit, benchNop, benchManage)
	s.Method("deleteSecret", path, nd.Unit, benchNop, benchManage)
	s.Method("registryLogin", reg, nd.Unit, benchNop, benchManage)
	s.Method("apply", apply, nd.Stream(applyEv), benchNop, benchManage)
	s.Method("renew", renew, cert, benchNop, benchManage)
	s.Method("services", nd.Unit, nd.List(svcInfo), benchNop, benchUse)
	out := []*nd.Facet{b.MustBuild()}
	for _, svc := range []string{"postgres-main", "caddy-web"} {
		sb := nd.NewFacet(id+".svc."+svc, "1.0.0").Annotation("rookery.host.id", cbor.AppendText(nil, hid))
		st := sb.Struct("ServiceStatus", nd.Field("state", nd.String), nd.Field("version", nd.String),
			nd.Field("since", nd.Timestamp), nd.Field("endpoints", nd.List(nd.String)))
		q := sb.Struct("Query", nd.Field("text", nd.String), nd.Field("params", nd.List(nd.Dynamic)))
		rows := sb.Struct("Rows", nd.Field("columns", nd.List(nd.String)), nd.Field("rows", nd.List(nd.List(nd.Dynamic))))
		ss := sb.Service("Service")
		ss.Method("status", nd.Unit, st, benchNop, nd.Idempotent(), benchUse)
		ss.Method("restart", nd.Unit, nd.Unit, benchNop, benchManage)
		ss.Method("logs", nd.Unit, nd.Stream(nd.String), benchNop, benchUse)
		ss.Method("query", q, rows, benchNop, benchUse)
		ss.Method("connect", nd.Unit, nd.ByteStream(), benchNop, benchManage)
		out = append(out, sb.MustBuild())
	}
	return out
}

func benchHeap() float64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapInuse) / (1 << 20)
}

func benchIDs(n int) []string {
	out := make([]string, n)
	for i := range out {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		out[i] = "host." + hex.EncodeToString(b)
	}
	return out
}

func benchWait(t *testing.T, what string, f func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for !f() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(200 * time.Microsecond)
	}
}

func TestHubScale(t *testing.T) {
	shapes := os.Getenv("HUBBENCH_SHAPES")
	if shapes == "" {
		shapes = "features,hosts"
	}
	for _, s := range strings.Split(shapes, ",") {
		switch strings.TrimSpace(s) {
		case "features":
			n, k := benchEnv("HUBBENCH_NODES", 100), benchEnv("HUBBENCH_FACETS", 100)
			t.Run(fmt.Sprintf("features/%dx%d", n, k), func(t *testing.T) {
				benchRun(t, n, func(id string) []*nd.Facet {
					fs := make([]*nd.Facet, k)
					for j := range fs {
						fs[j] = featureFacet(id, j)
					}
					return fs
				}, true)
			})
		case "hosts":
			n := benchEnv("HUBBENCH_HOSTS", 300)
			t.Run(fmt.Sprintf("hosts/%dx3", n), func(t *testing.T) { benchRun(t, n, hostFacets, false) })
		}
	}
}

func benchRun(t *testing.T, n int, facets func(id string) []*nd.Facet, budgets bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()
	base := benchHeap()
	store, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(Options{
		Store:     store,
		Bootstrap: []Credential{{Token: "admin", Principal: "user:admin"}},
		Tokens: []Credential{
			{Token: "ops", Principal: "user:ops", Groups: []string{"group:ops"}},
			{Token: "alice", Principal: "user:alice"},
		},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(5 * time.Second)
	auth := func(scheme, tok string) *wire.Auth {
		return &wire.Auth{Scheme: scheme, Credentials: cbor.AppendText(nil, tok)}
	}
	var params wire.Params
	params.Set(wire.ParamMaxMessageSize, 16<<20)
	quiet := func(c *session.Config) { c.Params = params }
	dial := func(x *nd.Node, trusted bool) error {
		c, s := mem.Pipe(mem.Options{})
		go h.ServeConn(ctx, s)
		return x.Connect(ctx, c, trusted)
	}

	adm := nd.New(nd.Options{Auth: auth("bearer", "admin")})
	defer adm.Close()
	if err := dial(adm, false); err != nil {
		t.Fatal(err)
	}
	ac, err := admin.NewClient(adm.Session(), "")
	if err != nil {
		t.Fatal(err)
	}
	hosts := benchIDs(n)
	for i, id := range hosts {
		if err := ac.SetSecret(ctx, "node-"+strconv.Itoa(i), []byte("cred-"+id)); err != nil {
			t.Fatal(err)
		}
	}
	grants := func(alice int) []admin.Grant {
		g := []admin.Grant{{Principal: "group:ops", Target: "*", Level: admin.LevelManage}}
		for _, id := range hosts[:alice] {
			g = append(g, admin.Grant{Principal: "user:alice", Target: id, Level: admin.LevelUse},
				admin.Grant{Principal: "user:alice", Target: id + ".*", Level: admin.LevelUse})
		}
		return g
	}
	doc := func(alice int, extra ...admin.Grant) *admin.Config {
		nodes := map[string]*admin.NodeConfig{}
		for i, id := range hosts {
			nodes[id] = &admin.NodeConfig{Link: admin.DialIn("node-" + strconv.Itoa(i))}
		}
		return &admin.Config{Nodes: nodes, Grants: append(grants(alice), extra...)}
	}
	commit := func(cfg *admin.Config) time.Duration {
		snap, err := ac.Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		s := time.Now()
		if _, err := ac.Commit(ctx, snap.Revision, cfg, 0); err != nil {
			t.Fatalf("commit: %v %v", err, admin.ProblemsOf(err))
		}
		return time.Since(s)
	}
	commit(doc(10))

	h0 := benchHeap()
	nodes := make([]*nd.Node, n)
	perNode := 0
	for i, id := range hosts {
		nodes[i] = nd.New(nd.Options{ID: id, Auth: auth("link", "cred-"+id), Session: quiet})
		fs := facets(id)
		perNode = len(fs)
		for _, f := range fs {
			if _, err := nodes[i].Add(ctx, f); err != nil {
				t.Fatal(err)
			}
		}
	}
	nodeHeap := benchHeap() - h0
	sz, _ := nodes[0].Schema().Encode()
	t.Logf("one node's schema (%d facets): %d bytes; %d nodes built: %.1f MiB heap", perNode, len(sz), n, nodeHeap)

	start := time.Now()
	var wg sync.WaitGroup
	sem := make(chan struct{}, 32)
	errs := make(chan error, n)
	for _, x := range nodes {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			if err := dial(x, true); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	t.Logf("%d nodes connected (32 at a time): %v", n, time.Since(start).Round(time.Millisecond))
	defer func() {
		for _, x := range nodes {
			x.Close()
		}
	}()
	hubNodes := benchHeap() - base - nodeHeap
	t.Logf("hub heap with %d connected nodes, without the nodes' own: %.1f MiB (%.0f KiB per node)", n, hubNodes, hubNodes*1024/float64(n))

	last := hosts[n-1] + ".feat-0"
	if !budgets {
		last = hosts[n-1]
	}
	h1 := benchHeap()
	var ops, alice []*nd.Node
	var hs []time.Duration
	for range benchOps {
		c := nd.New(nd.Options{Auth: auth("bearer", "ops"), Session: quiet})
		s := time.Now()
		if err := dial(c, false); err != nil {
			t.Fatal(err)
		}
		benchWait(t, "the ops session's schema", func() bool { return c.Session().PeerFacet(last) != nil })
		hs = append(hs, time.Since(s))
		ops = append(ops, c)
		defer c.Close()
	}
	opsHeap := benchHeap() - h1
	for range benchAlice {
		c := nd.New(nd.Options{Auth: auth("bearer", "alice"), Session: quiet})
		if err := dial(c, false); err != nil {
			t.Fatal(err)
		}
		alice = append(alice, c)
		defer c.Close()
	}
	sort.Slice(hs, func(i, j int) bool { return hs[i] < hs[j] })
	full := ops[0].Session().PeerSchema().Schema()
	fullB, _ := full.Encode()
	part := alice[0].Session().PeerSchema().Schema()
	partB, _ := part.Encode()
	perSession := opsHeap / benchOps
	t.Logf("see-everything schema: %d facets, %d bytes; alice (10 nodes): %d facets, %d bytes", len(full.Facets), len(fullB), len(part.Facets), len(partB))
	t.Logf("ops handshake to the full schema: p50 %v, max %v", hs[len(hs)/2].Round(time.Microsecond), hs[len(hs)-1].Round(time.Microsecond))
	t.Logf("heap per ops session, both ends: %.2f MiB", perSession)

	seen := func(cs []*nd.Node, name string, want bool) func() bool {
		return func() bool {
			for _, c := range cs {
				if (c.Session().PeerFacet(name) != nil) != want {
					return false
				}
			}
			return true
		}
	}
	probe := func(i int) string {
		if budgets {
			return hosts[i] + ".feat-0"
		}
		return hosts[i]
	}
	var worst time.Duration
	timed := func(label string, cfg *admin.Config, done func() bool) {
		s := time.Now()
		d := commit(cfg)
		benchWait(t, label, done)
		all := time.Since(s)
		worst = max(worst, all)
		t.Logf("%-52s commit %8v, every session updated after %8v", label, d.Round(time.Microsecond), all.Round(time.Microsecond))
	}
	timed("alice gets 10 more nodes", doc(20), seen(alice, probe(19), true))
	timed("alice loses them again", doc(10), seen(alice, probe(19), false))
	timed("a grant to bob, who has no session", doc(10, admin.Grant{Principal: "user:bob", Target: hosts[0], Level: admin.LevelUse}), func() bool { return true })
	everythingBut := doc(10)
	var g []admin.Grant
	for _, id := range hosts[1:] {
		g = append(g, admin.Grant{Principal: "group:ops", Target: id, Level: admin.LevelManage}, admin.Grant{Principal: "group:ops", Target: id + ".*", Level: admin.LevelManage})
	}
	everythingBut.Grants = append(g, grants(10)[1:]...)
	timed(fmt.Sprintf("ops loses one node (%d grants)", len(g)+20), everythingBut, seen(ops, probe(0), false))
	timed("ops gets it back (one '*' grant)", doc(10), seen(ops, probe(0), true))

	// One node changes a facet: only the sessions that see it are
	// recomputed and updated.
	change := func(i int, label string, wantViews, wantSessions int64) {
		benchWait(t, "the refresh after the last commit", func() bool { return h.nApplying.Load() == 0 })
		c0, r0 := h.counters()
		f := nd.NewFacet(hosts[i]+".extra", "1.0.0")
		f.Service("Extra").Method("ping", nd.Unit, nd.Unit, benchNop)
		s := time.Now()
		if _, err := nodes[i].Add(ctx, f.MustBuild()); err != nil {
			t.Fatal(err)
		}
		d := time.Since(s)
		c1, r1 := h.counters()
		t.Logf("%-52s acked after %8v; %d views composed, %d sessions updated", label, d.Round(time.Microsecond), c1-c0, r1-r0)
		if budgets && (c1-c0 != wantViews || r1-r0 != wantSessions) {
			t.Errorf("%s: %d views composed and %d sessions updated, want %d and %d", label, c1-c0, r1-r0, wantViews, wantSessions)
		}
	}
	change(n/2, "a node only ops sees adds a facet", 1, benchOps)
	change(5, "a node alice sees too adds a facet", 2, benchOps+benchAlice)
	t.Logf("heap at the end: %.1f MiB, goroutines %d", benchHeap()-base, runtime.NumGoroutine())

	if budgets {
		if len(fullB) > budgetSchemaBytes {
			t.Errorf("see-everything schema is %d bytes, budget %d", len(fullB), budgetSchemaBytes)
		}
		if perSession > budgetSessionMiB {
			t.Errorf("%.1f MiB per see-everything session, budget %d MiB", perSession, budgetSessionMiB)
		}
		if worst > budgetCommit {
			t.Errorf("a commit took %v to reach every session, budget %v", worst, budgetCommit)
		}
	}
}
