package admin

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/internal/vectors"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/wire"
)

func canon(t *testing.T, b []byte) []byte {
	t.Helper()
	c, err := cbor.Canonical(b, cbor.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestValueVectors decodes every admin value vector with this package's
// codec and re-encodes it to the same bytes, and checks the encoding
// against the interface with the schema-driven value codec.
func TestValueVectors(t *testing.T) {
	t.Parallel()
	f, err := vectors.Load("admin.json")
	if err != nil {
		t.Fatal(err)
	}
	codec, err := value.New(adminiface.Facet(16))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, v := range f.Vectors {
		if v.Type != "admin_value" && v.Name != "admin/commit-invalid" {
			continue
		}
		var hexs string
		_ = json.Unmarshal(v.Fields["cbor"], &hexs)
		raw, _ := hex.DecodeString(hexs)
		if v.Name == "admin/commit-invalid" {
			m, err := wire.Decode(raw)
			if err != nil {
				t.Fatal(err)
			}
			e := m.(*wire.Error)
			ps, err := DecodeProblems(e.Details)
			if err != nil || !bytes.Equal(ProblemsDetails(ps), e.Details) {
				t.Fatalf("%s: %v", v.Name, err)
			}
			n++
			continue
		}
		var tid uint64
		_ = json.Unmarshal(v.Fields["type_id"], &tid)
		if _, err := codec.Decode(schema.Named(tid), raw); err != nil {
			t.Fatalf("%s: not a %d: %v", v.Name, tid, err)
		}
		var got []byte
		switch tid {
		case adminiface.TypeConfig:
			c, err := DecodeConfig(raw)
			if err != nil {
				t.Fatalf("%s: %v", v.Name, err)
			}
			got = c.Encode()
		case adminiface.TypeCommitRequest:
			c, err := DecodeCommitRequest(raw)
			if err != nil {
				t.Fatalf("%s: %v", v.Name, err)
			}
			got = c.Encode()
		case adminiface.TypeSnapshot:
			s, err := DecodeSnapshot(raw)
			if err != nil {
				t.Fatalf("%s: %v", v.Name, err)
			}
			got = s.AppendTo(nil)
		case adminiface.TypeEvent:
			e, err := DecodeEvent(raw)
			if err != nil {
				t.Fatalf("%s: %v", v.Name, err)
			}
			got = e.Encode()
		case adminiface.TypeProblems:
			ps, err := DecodeProblems(raw)
			if err != nil {
				t.Fatalf("%s: %v", v.Name, err)
			}
			got = EncodeProblems(ps)
		default:
			t.Fatalf("%s: type %d not covered", v.Name, tid)
		}
		if !bytes.Equal(canon(t, got), canon(t, raw)) {
			t.Fatalf("%s: re-encoded\n%x\nwant\n%x", v.Name, got, raw)
		}
		n++
	}
	if n < 11 {
		t.Fatalf("only %d admin vectors checked", n)
	}
}

func TestConfigRoundTrip(t *testing.T) {
	t.Parallel()
	c := &Config{
		Nodes: map[string]*NodeConfig{
			"a": {Link: DialIn("a"), Enabled: ptr(false), Extensions: map[string][]byte{"x.y": {0xf5}}},
			"b": {Link: DialIn("c"), Peer: ptr(true)},
			"c": {Link: Dialed(Dial{URL: "https://x", Pin: make([]byte, 32), Credential: "d"})},
		},
		Defaults:   map[string]string{string(make([]byte, 33)): "a"},
		Extensions: map[string][]byte{},
	}
	b := c.Encode()
	if !cbor.IsCanonical(b, cbor.Options{}) {
		t.Fatalf("not canonical: %x", b)
	}
	d, err := DecodeConfig(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(d.Encode(), b) {
		t.Fatal("round trip changed the document")
	}
	codec, _ := value.New(adminiface.Facet(16))
	if _, err := codec.Decode(schema.Named(adminiface.TypeConfig), b); err != nil {
		t.Fatal(err)
	}
	// Extra trailing struct elements are tolerated.
	extra := []byte{0x87, 0xa0, 0xf6, 0xf6, 0xf6, 0xf6, 0xf6, 0x01}
	if _, err := DecodeConfig(extra); err != nil {
		t.Fatalf("extra element: %v", err)
	}
	// A Dial with extra elements is fine; one missing an element is not.
	// {"n": [[0, ["u", h'', "c", 0]]]}
	dialExtra := []byte{0x81, 0xa1, 0x61, 'n', 0x81, 0x82, 0x00, 0x84, 0x61, 'u', 0x40, 0x61, 'c', 0x00}
	if dc, err := DecodeConfig(dialExtra); err != nil || dc.Nodes["n"].Link.Dial == nil || dc.Nodes["n"].Link.Dial.Credential != "c" {
		t.Fatalf("dial with an extra element: %v", err)
	}
	// An unknown Link variant is kept, and is a validation problem.
	unk := []byte{0x81, 0xa1, 0x61, 'n', 0x81, 0x82, 0x09, 0xf6}
	dc, err := DecodeConfig(unk)
	if err != nil || dc.Nodes["n"].Link.UnknownTag != 9 || !bytes.Equal(dc.Encode(), unk) {
		t.Fatalf("unknown variant: %v", err)
	}
	if ps := Validate(dc, ValidateEnv{}); len(ps) != 1 || strings.Join(ps[0].Path, "/") != "nodes/n/link" {
		t.Fatalf("%v", ps)
	}
	for _, bad := range [][]byte{
		{0x80}, {0x81, 0x01},
		{0x81, 0xa1, 0x61, 'a', 0x80},                                    // no link
		{0x81, 0xa1, 0x61, 'a', 0x81, 0x82, 0x00, 0x80},                  // Dial without fields
		{0x81, 0xa1, 0x61, 'a', 0x81, 0x82, 0x00, 0x82, 0x61, 'u', 0x40}, // Dial without credential
		{0x81, 0xa1, 0x61, 'a', 0x81, 0x82, 0x01, 0x01},                  // credential not a string
	} {
		if _, err := DecodeConfig(bad); err == nil {
			t.Fatalf("%x decoded", bad)
		}
	}
}

func ptr[T any](v T) *T { return &v }

func TestValidate(t *testing.T) {
	t.Parallel()
	secrets := map[string]bool{"s1": true, "s2": true, "dial": true, "same-as-s1": true, "also-v1": true}
	values := map[string]string{"s1": "v1", "s2": "v2", "dial": "v3", "same-as-s1": "v1", "also-v1": "v1"}
	env := ValidateEnv{
		SecretExists: func(n string) bool { return secrets[n] },
		SecretValue: func(n string) ([]byte, bool) {
			v, ok := values[n]
			return []byte(v), ok
		},
		Extension: func(node, key string, v []byte) error {
			if key == "ok" {
				return nil
			}
			if key == "bad" {
				return errors.New("bad contents")
			}
			return ErrUnsupported
		},
	}
	pin := make([]byte, 32)
	cases := []struct {
		name string
		cfg  *Config
		want [][]string // problem paths
	}{
		{"empty", EmptyConfig(), nil},
		{"good", &Config{Nodes: map[string]*NodeConfig{
			"acme":        {Link: DialIn("s1")},
			"acme.charts": {Link: Dialed(Dial{URL: "https://charts:4433/sparrow/wt", Pin: pin, Credential: "s2"})},
			"remote":      {Link: Dialed(Dial{URL: "wss://h/x", Pin: pin, Credential: "dial"}), Peer: ptr(true)},
		}, Extensions: map[string][]byte{"ok": {0}}}, nil},
		{"grammar and reserved", &Config{Nodes: map[string]*NodeConfig{
			"A":         {Link: DialIn("s1")},
			"sparrow":   {Link: DialIn("s2")},
			"sparrow.x": {Link: DialIn("dial")},
		}}, [][]string{{"nodes", "A"}, {"nodes", "sparrow"}, {"nodes", "sparrow.x"}}},
		{"dial and missing secrets", &Config{Nodes: map[string]*NodeConfig{
			"a": {Link: DialIn("nope")},
			"c": {Link: Dialed(Dial{URL: "http://h", Pin: []byte{1}, Credential: "nope2"})},
			"d": {Link: Dialed(Dial{URL: "https://", Pin: pin, Credential: "dial"})},
		}}, [][]string{{"nodes", "c", "link", "dial", "url"}, {"nodes", "c", "link", "dial", "pin"}, {"nodes", "d", "link", "dial", "url"},
			{"nodes", "a", "link", "credential"}, {"nodes", "c", "link", "dial", "credential"}}},
		{"a secret named twice", &Config{Nodes: map[string]*NodeConfig{
			"a": {Link: DialIn("s1")},
			"b": {Link: DialIn("s1")},
			"c": {Link: Dialed(Dial{URL: "https://h", Pin: pin, Credential: "s1"})},
		}}, [][]string{{"nodes", "b", "link", "credential"}, {"nodes", "c", "link", "dial", "credential"}}},
		{"secret values pairwise distinct", &Config{Nodes: map[string]*NodeConfig{
			"a": {Link: DialIn("s1")},
			"b": {Link: DialIn("same-as-s1")},
			"c": {Link: Dialed(Dial{URL: "https://h", Pin: pin, Credential: "s2"})},
		}}, [][]string{{"nodes", "b", "link", "credential"}}},
		// A clash is reported at each node after the first in node-ID
		// order, whatever the secret names (sparrow.hub_admin.document).
		{"a clash reported after the first node", &Config{Nodes: map[string]*NodeConfig{
			"a": {Link: DialIn("same-as-s1")},
			"b": {Link: DialIn("s1")},
			"c": {Link: Dialed(Dial{URL: "https://h", Pin: pin, Credential: "also-v1"})},
			"d": {Link: DialIn("s2")},
		}}, [][]string{{"nodes", "b", "link", "credential"}, {"nodes", "c", "link", "dial", "credential"}}},
		{"a dialed credential with a dial-in credential's value", &Config{Nodes: map[string]*NodeConfig{
			"a": {Link: DialIn("s1")},
			"b": {Link: Dialed(Dial{URL: "https://h", Pin: pin, Credential: "same-as-s1"})},
		}}, [][]string{{"nodes", "b", "link", "dial", "credential"}}},
		{"defaults and extensions", &Config{Nodes: map[string]*NodeConfig{
			"a": {Link: DialIn("s1"), Extensions: map[string][]byte{"nope": {0}}},
		}, Defaults: map[string]string{"short": "a", string(make([]byte, 33)): "Bad Name"}, Extensions: map[string][]byte{"bad": {0}, "x": {0}}},
			[][]string{{"nodes", "a", "extensions", "nope"}, {"defaults", hex.EncodeToString(make([]byte, 33))}, {"defaults", hex.EncodeToString([]byte("short"))},
				{"extensions", "bad"}, {"extensions", "x"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ps := Validate(c.cfg, env)
			var got [][]string
			for _, p := range ps {
				got = append(got, p.Path)
			}
			if len(got) != len(c.want) {
				t.Fatalf("problems %v, want paths %v", ps, c.want)
			}
			for i := range got {
				if strings.Join(got[i], "/") != strings.Join(c.want[i], "/") {
					t.Fatalf("problem %d: %v, want %v (all: %v)", i, got[i], c.want[i], ps)
				}
			}
		})
	}
}

// --- Manager -----------------------------------------------------------

type recApplier struct {
	mu   sync.Mutex
	revs []uint64
	docs []*Config
}

func (a *recApplier) Apply(c *Config, rev uint64) {
	a.mu.Lock()
	a.revs = append(a.revs, rev)
	a.docs = append(a.docs, c)
	a.mu.Unlock()
}

func (a *recApplier) last() (uint64, *Config) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.revs[len(a.revs)-1], a.docs[len(a.docs)-1]
}

func newManager(t *testing.T, dir string, clk session.Clock) (*Manager, *recApplier) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(Options{Store: s, Clock: clk, WatchQueue: 8})
	if err != nil {
		t.Fatal(err)
	}
	a := &recApplier{}
	m.Start(a)
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		_ = m.SetSecret("cred-"+id, []byte("value of cred-"+id)) // for doc
	}
	return m, a
}

func code(err error) status.Code { return session.Code(err) }

func doc(ids ...string) *Config {
	c := EmptyConfig()
	for _, id := range ids {
		c.Nodes[id] = &NodeConfig{Link: Dialed(Dial{URL: "https://" + id + ".example:4433/sparrow/wt", Pin: make([]byte, 32), Credential: "cred-" + id})}
	}
	return c
}

func nextEvent(t *testing.T, ch <-chan []byte) *Event {
	t.Helper()
	select {
	case b, ok := <-ch:
		if !ok {
			t.Fatal("watch ended")
		}
		e, err := DecodeEvent(b)
		if err != nil {
			t.Fatal(err)
		}
		return e
	case <-time.After(5 * time.Second):
		t.Fatal("no event")
	}
	return nil
}

func TestManagerRevisions(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	clk := testutil.NewFakeClock()
	m, a := newManager(t, dir, clk)
	if s := m.Get(); s.Revision != 0 || len(s.Config.Nodes) != 0 || s.State != Confirmed {
		t.Fatalf("revision 0: %+v", s)
	}
	if rev, _ := a.last(); rev != 0 {
		t.Fatal("not applied at start")
	}
	events, _, cancel := m.Watch()
	defer cancel()
	if e := nextEvent(t, events); e.Snapshot == nil || e.Snapshot.Revision != 0 {
		t.Fatalf("first event %+v", e)
	}
	// Invalid: failed_precondition with problems.
	_, err := m.Commit(&CommitRequest{Base: 0, Config: &Config{Nodes: map[string]*NodeConfig{"x": {Link: DialIn("missing")}}}})
	if code(err) != status.FailedPrecondition {
		t.Fatalf("got %v", err)
	}
	var se *session.Error
	errors.As(err, &se)
	ps, _ := DecodeProblems(se.Details)
	if len(ps) != 1 || strings.Join(ps[0].Path, "/") != "nodes/x/link/credential" {
		t.Fatalf("problems %v", ps)
	}
	if err := m.SetSecret("cred", []byte("v")); err != nil {
		t.Fatal(err)
	}
	// Commit confirmed at once.
	rev, err := m.Commit(&CommitRequest{Base: 0, Config: doc("a")})
	if err != nil || rev != 1 {
		t.Fatalf("%d %v", rev, err)
	}
	if e := nextEvent(t, events); e.Revision == nil || e.Revision.Revision != 1 || e.Revision.State != Confirmed {
		t.Fatalf("event %+v", e)
	}
	// Stale base.
	_, err = m.Commit(&CommitRequest{Base: 0, Config: doc("b")})
	if code(err) != status.Aborted {
		t.Fatalf("stale base: %v", err)
	}
	if _, err := m.Validate(0, doc("b")); code(err) != status.Aborted {
		t.Fatalf("stale validate: %v", err)
	}
	// An identical document is a no-op whatever the base.
	if rev, err := m.Commit(&CommitRequest{Base: 77, Config: doc("a")}); err != nil || rev != 1 {
		t.Fatalf("identical: %d %v", rev, err)
	}
	// Pending.
	rev, err = m.Commit(&CommitRequest{Base: 1, Config: doc("a", "b"), ConfirmWithinMs: 1000})
	if err != nil || rev != 2 {
		t.Fatalf("%d %v", rev, err)
	}
	if e := nextEvent(t, events); e.Revision.Revision != 2 || e.Revision.State != Pending || *e.Revision.ConfirmInMs != 1000 {
		t.Fatalf("event %+v", e.Revision)
	}
	clk.Advance(300 * time.Millisecond)
	if s := m.Get(); s.State != Pending || *s.ConfirmInMs != 700 {
		t.Fatalf("snapshot %+v", s)
	}
	// While pending every commit is aborted, even an identical one.
	for _, c := range []*Config{doc("a", "b"), doc("a")} {
		if _, err := m.Commit(&CommitRequest{Base: 2, Config: c}); code(err) != status.Aborted {
			t.Fatalf("while pending: %v", err)
		}
	}
	// Deleting a secret the rollback target refers to fails.
	if err := m.DeleteSecret("cred-a"); code(err) != status.FailedPrecondition {
		t.Fatalf("%v", err)
	}
	if err := m.Confirm(1); code(err) != status.NotFound {
		t.Fatalf("confirm old: %v", err)
	}
	if err := m.Confirm(2); err != nil {
		t.Fatal(err)
	}
	if err := m.Confirm(2); err != nil {
		t.Fatalf("confirm is idempotent: %v", err)
	}
	if e := nextEvent(t, events); e.Revision.Revision != 2 || e.Revision.State != Confirmed {
		t.Fatalf("event %+v", e.Revision)
	}
	clk.Advance(2 * time.Second) // the old deadline does nothing now
	if s := m.Get(); s.Revision != 2 || s.State != Confirmed {
		t.Fatalf("%+v", s)
	}
	// Timeout rollback: revision 4 is the rollback target, confirmed.
	rev, _ = m.Commit(&CommitRequest{Base: 2, Config: doc("c"), ConfirmWithinMs: 500})
	if rev != 3 {
		t.Fatal(rev)
	}
	nextEvent(t, events)
	clk.Advance(501 * time.Millisecond)
	e1, e2 := nextEvent(t, events), nextEvent(t, events)
	if e1.Revision.Revision != 3 || e1.Revision.State != RolledBack || e2.Revision.Revision != 4 || e2.Revision.State != Confirmed {
		t.Fatalf("events %+v %+v", e1.Revision, e2.Revision)
	}
	if s := m.Get(); s.Revision != 4 || !s.Config.Equal(doc("a", "b")) {
		t.Fatalf("after rollback %+v", s)
	}
	// The rollback at the deadline runs on the clock's goroutine and
	// applies the document after publishing its events.
	testutil.Eventually(t, 5*time.Second, func() bool {
		rev, d := a.last()
		return rev == 4 && d.Equal(doc("a", "b"))
	}, "the rollback target was not applied")
	if err := m.Confirm(3); code(err) != status.NotFound {
		t.Fatalf("confirm after the deadline: %v", err)
	}
	// Explicit rollback.
	rev, _ = m.Commit(&CommitRequest{Base: 4, Config: doc("d"), ConfirmWithinMs: 60000})
	if _, err := m.Rollback(4); code(err) != status.NotFound {
		t.Fatal("rollback of a confirmed revision")
	}
	nrev, err := m.Rollback(rev)
	if err != nil || nrev != rev+1 {
		t.Fatalf("%d %v", nrev, err)
	}
	if s := m.Get(); s.Revision != 6 || !s.Config.Equal(doc("a", "b")) {
		t.Fatalf("%+v", s)
	}
	// A confirmation processed after the deadline fails, even if the timer
	// has not run.
	rev, _ = m.Commit(&CommitRequest{Base: 6, Config: doc("e"), ConfirmWithinMs: 100})
	m.mu.Lock()
	m.timer.Stop() // the timer is late
	m.mu.Unlock()
	clk.Advance(200 * time.Millisecond)
	if err := m.Confirm(rev); code(err) != status.NotFound {
		t.Fatalf("late confirm: %v", err)
	}
	if s := m.Get(); s.Revision != rev+1 || s.State != Confirmed {
		t.Fatalf("%+v", s)
	}
}

func TestManagerRestartDuringPending(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	clk := testutil.NewFakeClock()
	m, _ := newManager(t, dir, clk)
	_ = m.SetSecret("cred", []byte("v"))
	if _, err := m.Commit(&CommitRequest{Base: 0, Config: doc("a")}); err != nil {
		t.Fatal(err)
	}
	rev, err := m.Commit(&CommitRequest{Base: 1, Config: doc("a", "b"), ConfirmWithinMs: 60000})
	if err != nil || rev != 2 {
		t.Fatal(err)
	}
	// "Crash": a new manager on the same directory.
	m2, a2 := newManager(t, dir, clk)
	s := m2.Get()
	if s.Revision != 3 || s.State != Confirmed || !s.Config.Equal(doc("a")) {
		t.Fatalf("after restart %+v", s)
	}
	if r, d := a2.last(); r != 3 || !d.Equal(doc("a")) {
		t.Fatalf("applied %d", r)
	}
	if m2.HighWater() != 3 {
		t.Fatal(m2.HighWater())
	}
	// And again: nothing pending any more.
	m3, _ := newManager(t, dir, clk)
	if s := m3.Get(); s.Revision != 3 {
		t.Fatalf("%+v", s)
	}
}

func TestManagerHighWaterSurvivesCrash(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	m, _ := newManager(t, dir, nil)
	_ = m.SetSecret("cred", []byte("v"))
	m.store.CrashAfterWrite = func(name string) error {
		if name == fileState {
			return errors.New("crash")
		}
		return nil
	}
	if _, err := m.Commit(&CommitRequest{Base: 0, Config: doc("a")}); code(err) != status.Internal {
		t.Fatalf("got %v", err)
	}
	// After the crash: no document was stored, but revision 1 was handed out
	// and is never handed out again, so the manager starts empty at it.
	m2, _ := newManager(t, dir, nil)
	if s := m2.Get(); s.Revision != 1 || s.State != Confirmed || len(s.Config.Nodes) != 0 {
		t.Fatalf("%+v", s)
	}
	rev, err := m2.Commit(&CommitRequest{Base: 1, Config: doc("a")})
	if err != nil || rev != 2 {
		t.Fatalf("%d %v", rev, err)
	}
	m3, _ := newManager(t, dir, nil)
	if s := m3.Get(); s.Revision != 2 || !s.Config.Equal(doc("a")) {
		t.Fatalf("%+v", s)
	}
}

func TestStoreCrashSafety(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s, _ := OpenStore(dir)
	if err := s.Write("x", []byte("old")); err != nil {
		t.Fatal(err)
	}
	s.CrashAfterWrite = func(string) error { return errors.New("crash") }
	if err := s.Write("x", []byte("new")); err == nil {
		t.Fatal("no crash")
	}
	tmps, _ := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if len(tmps) != 1 {
		t.Fatalf("temporary files %v", tmps)
	}
	if b, _ := s.Read("x"); string(b) != "old" {
		t.Fatalf("content %q after a crash before the rename", b)
	}
	s2, _ := OpenStore(dir)
	tmps, _ = filepath.Glob(filepath.Join(dir, "*.tmp"))
	if len(tmps) != 0 {
		t.Fatal("temporary file not cleaned up")
	}
	if b, _ := s2.Read("x"); string(b) != "old" {
		t.Fatal(string(b))
	}
	if err := s2.Write("sub/y", []byte("1")); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(dir, "sub", "y")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("%v %v", fi, err)
	}
	if _, err := s2.Read("../etc/passwd"); err == nil {
		t.Fatal("path escape")
	}
}

func TestSecrets(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	m, _ := newManager(t, dir, nil)
	if err := m.SetSecret("Bad Name", nil); code(err) != status.InvalidArgument {
		t.Fatal(err)
	}
	if err := m.SetSecret("s", []byte("1")); err != nil {
		t.Fatal(err)
	}
	if err := m.SetSecret("s", []byte("2")); code(err) != status.AlreadyExists {
		t.Fatalf("secrets are immutable: %v", err)
	}
	if v, _ := m.SecretValue("s"); string(v) != "1" {
		t.Fatal(string(v))
	}
	cfg := &Config{Nodes: map[string]*NodeConfig{"acme": {Link: DialIn("s")}}}
	if _, err := m.Commit(&CommitRequest{Base: 0, Config: cfg}); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteSecret("s"); code(err) != status.FailedPrecondition {
		t.Fatalf("%v", err)
	}
	if err := m.DeleteSecret("missing"); err != nil {
		t.Fatal(err)
	}
	// Persisted.
	m2, _ := newManager(t, dir, nil)
	if got := m2.ListSecrets(); len(got) != 6 || got[5] != "s" { // and doc's cred-a..e
		t.Fatal(got)
	}
	if _, err := m2.Commit(&CommitRequest{Base: 1, Config: EmptyConfig()}); err != nil {
		t.Fatal(err)
	}
	if err := m2.DeleteSecret("s"); err != nil {
		t.Fatal(err)
	}
	if len(m2.ListSecrets()) != 5 {
		t.Fatal("not deleted")
	}
}

func TestWatchLagging(t *testing.T) {
	t.Parallel()
	m, _ := newManager(t, t.TempDir(), nil)
	events, lagged, cancel := m.Watch()
	defer cancel()
	for i := 0; i < 20; i++ {
		m.NodeEvent(NodeEvent{Node: "n", Revision: uint64(i), State: Offline})
	}
	n := 0
	for range events {
		n++
	}
	if !lagged() || n > 10 {
		t.Fatalf("lagged %v after %d events", lagged(), n)
	}
	if m.Watchers() != 0 {
		t.Fatal("lagging watcher kept")
	}
	// A new watcher starts with a snapshot and the node states.
	ev2, _, c2 := m.Watch()
	defer c2()
	if e := nextEvent(t, ev2); e.Snapshot == nil {
		t.Fatal("no snapshot")
	}
	if e := nextEvent(t, ev2); e.Node == nil || e.Node.Revision != 19 {
		t.Fatalf("%+v", e)
	}
}

// TestNoOpCommitIsCanonicalByteEquality: a commit is a no-op only when its
// document is byte-for-byte equal to the applied one in canonical encoding
// (sparrow.hub_admin.configuration): a document that means the same but encodes differently
// (an explicit default) is an ordinary commit, so a stale base aborts it.
func TestNoOpCommitIsCanonicalByteEquality(t *testing.T) {
	t.Parallel()
	m, _ := newManager(t, t.TempDir(), testutil.NewFakeClock())
	_ = m.SetSecret("cred", []byte("v"))
	if _, err := m.Commit(&CommitRequest{Base: 0, Config: doc("a", "b")}); err != nil {
		t.Fatal(err)
	}
	// The same document built in another order: identical bytes.
	same := doc("b", "a")
	if rev, err := m.Commit(&CommitRequest{Base: 99, Config: same}); err != nil || rev != 1 {
		t.Fatalf("identical: %d %v", rev, err)
	}
	explicit := doc("a", "b")
	explicit.Nodes["a"].Enabled = ptr(true)
	if _, err := m.Commit(&CommitRequest{Base: 99, Config: explicit}); code(err) != status.Aborted {
		t.Fatalf("an explicit default was taken as a no-op: %v", err)
	}
	if rev, err := m.Commit(&CommitRequest{Base: 1, Config: explicit}); err != nil || rev != 2 {
		t.Fatalf("%d %v", rev, err)
	}
}

// TestJSONForm: the JSON form names struct fields as in the interface, a
// union as an object keyed by its variant name, and writes byte strings as
// hex; unknown keys (such as "dial" or "start" at node level instead of in
// link) and a link with no or two variants are refused.
func TestJSONForm(t *testing.T) {
	t.Parallel()
	pin := make([]byte, 32)
	pin[0] = 0xab
	c := &Config{Nodes: map[string]*NodeConfig{
		"echo":    {Link: Dialed(Dial{URL: "https://h:1/sparrow/wt", Pin: pin, Credential: "s"})},
		"inbound": {Link: DialIn("t"), Enabled: ptr(false)},
	}}
	b, err := c.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	want := `{"nodes":{"echo":{"link":{"dial":{"url":"https://h:1/sparrow/wt","pin":"ab` + strings.Repeat("00", 31) + `","credential":"s"}}},"inbound":{"link":{"credential":"t"},"enabled":false}}}`
	if string(b) != want {
		t.Fatalf("got %s", b)
	}
	var back Config
	if err := back.UnmarshalJSON(b); err != nil || !back.Equal(c) {
		t.Fatalf("round trip: %v", err)
	}
	for _, bad := range []string{
		`{"nodes":{"echo":{"dial":{"url":"https://h","pin":"","credential":"c"}}}}`,
		`{"nodes":{"echo":{"link":{"credential":"c"},"start":{}}}}`,
		`{"nodes":{"echo":{"link":{}}}}`,
		`{"nodes":{"echo":{"link":{"credential":"c","dial":{"url":"https://h","pin":"","credential":"c"}}}}}`,
	} {
		var x Config
		if err := x.UnmarshalJSON([]byte(bad)); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}

func TestNodeEventQuarantined(t *testing.T) {
	t.Parallel()
	m, _ := newManager(t, t.TempDir(), nil)
	events, _, cancel := m.Watch()
	defer cancel()
	if e := nextEvent(t, events); e.Snapshot == nil {
		t.Fatal("expected snapshot")
	}
	qs := []QuarantinedFacet{{Facet: "acme.bad", Reason: "claims unknown interface", Implements: []byte{1, 2, 3}}}
	m.NodeEvent(NodeEvent{Node: "acme", Revision: 1, State: Connected, Quarantined: qs})
	e := nextEvent(t, events)
	if e.Node == nil || len(e.Node.Quarantined) != 1 || !e.Node.Quarantined[0].Equal(qs[0]) {
		t.Fatalf("got %+v", e.Node)
	}
	// Identical event is deduplicated; changing Quarantined emits a new event.
	m.NodeEvent(NodeEvent{Node: "acme", Revision: 1, State: Connected, Quarantined: qs})
	m.NodeEvent(NodeEvent{Node: "acme", Revision: 1, State: Connected})
	e = nextEvent(t, events)
	if e.Node == nil || len(e.Node.Quarantined) != 0 {
		t.Fatalf("expected cleared quarantined event, got %+v", e.Node)
	}
}

// A quarantined facet's implements claim survives the CBOR encoding, and
// an event without one decodes with none.
func TestQuarantinedFacetImplementsRoundTrip(t *testing.T) {
	t.Parallel()
	ev := &Event{Node: &NodeEvent{Node: "acme", Revision: 2, State: Connected, Quarantined: []QuarantinedFacet{
		{Facet: "acme.a", Reason: "r", Implements: []byte{9, 8, 7}}, {Facet: "acme.b", Reason: "r"}}}}
	got, err := DecodeEvent(ev.Encode())
	if err != nil {
		t.Fatal(err)
	}
	q := got.Node.Quarantined
	if len(q) != 2 || !bytes.Equal(q[0].Implements, []byte{9, 8, 7}) || q[1].Implements != nil {
		t.Fatalf("got %+v", q)
	}
}

func TestGrantsSlicesMounts(t *testing.T) {
	t.Parallel()
	pin := bytes.Repeat([]byte{7}, 32)
	c := &Config{
		Nodes: map[string]*NodeConfig{
			"office": {Link: Mounted(Mount{Key: &MountKey{URL: "wss://hub.example.com/sparrow/ws", Secret: "office-key", Pin: pin}})},
			"home":   {Link: Mounted(Mount{Login: &MountLogin{Origin: "https://hub.example.com", Source: "desktop"}})},
		},
		Grants: []Grant{{"user:ada@login.example.com", "acme.*", LevelUse}, {"*", "office/*", LevelView}, {"group:ops@login.example.com", "x", LevelManage}},
		Slices: map[string]*Slice{"fleet": {Scope: []string{"fleet.*", "host.*"}}},
	}
	b := c.Encode()
	if !cbor.IsCanonical(b, cbor.Options{}) {
		t.Fatalf("not canonical: %x", b)
	}
	d, err := DecodeConfig(b)
	if err != nil || !d.Equal(c) {
		t.Fatalf("round trip: %v", err)
	}
	codec, _ := value.New(adminiface.Facet(16))
	if _, err := codec.Decode(schema.Named(adminiface.TypeConfig), b); err != nil {
		t.Fatal(err)
	}
	j, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var c2 Config
	if err := json.Unmarshal(j, &c2); err != nil || !c2.Equal(c) {
		t.Fatalf("JSON round trip: %v\n%s", err, j)
	}
	for _, bad := range []string{
		`{"nodes": {}, "grants": [{"principal": "*", "target": "*", "level": "root"}]}`,
		`{"nodes": {}, "grants": [{"principal": "*", "target": "*"}]}`,
		`{"nodes": {}, "slices": {"x": null}}`,
		`{"nodes": {}, "interfaces": []}`,
		`{"nodes": {"a": {"link": {"mount": {}}}}}`,
		`{"nodes": {"a": {"link": {"mount": {"key": {"url": "u", "secret": "s"}, "login": {"origin": "o", "source": "s"}}}}}}`,
		`{"nodes": {"a": {"link": {"mount": {"key": {"url": "u", "secret": "s", "pin": "zz"}}}}}}`,
		`{"nodes": {"a": {"link": {"mount": {"key": {"url": "u", "secret": "s"}}, "credential": "c"}}}}`,
		`{"nodes": {}, "policy": []}`,
	} {
		if err := json.Unmarshal([]byte(bad), new(Config)); err == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
	// Empty lists and maps are absent.
	if e := (&Config{Nodes: map[string]*NodeConfig{}, Grants: []Grant{}, Slices: map[string]*Slice{}}); !bytes.Equal(e.Encode(), EmptyConfig().Encode()) {
		t.Error("empty fields are encoded")
	}
	// An unknown level does not decode.
	if _, err := DecodeConfig([]byte{0x84, 0xa0, 0xf6, 0xf6, 0x81, 0x83, 0x61, 'a', 0x61, 'b', 0x18, 99}); err == nil {
		t.Error("level 99 decoded")
	}
	// A NodeEvent carries its slice.
	ev := &Event{Node: &NodeEvent{Node: "host.1", Revision: 3, State: Connected, Slice: "fleet"}}
	if e2, err := DecodeEvent(ev.Encode()); err != nil || e2.Node.Slice != "fleet" {
		t.Fatalf("node event slice: %v", err)
	}
}

func TestValidateGrantsSlices(t *testing.T) {
	t.Parallel()
	two := map[string]*Slice{"fleet": {Scope: []string{"fleet.*", "host.*"}}, "store": {Scope: []string{"store.*"}}}
	adminHash := string(adminiface.InterfaceHash())
	cases := []struct {
		name string
		cfg  *Config
		docs map[string][]*Config
		want []string // problem paths, joined by "/"
	}{
		{"grants", &Config{Nodes: map[string]*NodeConfig{}, Grants: []Grant{
			{"user:ada@login.example.com", "acme.*", LevelUse}, {"*", "office/*", LevelView}, {"node:fleet", "*", LevelUse},
			{"user:a|b", "x", LevelUse}, {"nobody", "x", LevelUse}, {"user:a@b@c", "acme*", LevelUse},
		}}, nil, []string{"grants/3/principal", "grants/4/principal", "grants/5/principal", "grants/5/target"}},
		{"slice scopes", &Config{Nodes: map[string]*NodeConfig{}, Slices: map[string]*Slice{
			"a": {Scope: []string{"sparrow.*"}}, "b": {Scope: []string{"fleet"}}, "c": {Scope: []string{}}, "d": {Scope: []string{"host.lab.*"}},
			"Bad": {Scope: []string{"x.*"}},
		}}, nil, []string{"slices/Bad", "slices/a/scope/0", "slices/b/scope/0", "slices/c/scope"}},
		{"overlap at the later slice", &Config{Nodes: map[string]*NodeConfig{}, Slices: map[string]*Slice{
			"a": {Scope: []string{"host.*"}}, "b": {Scope: []string{"x.*", "host.lab.*"}}, "c": {Scope: []string{"y.*"}},
		}}, nil, []string{"slices/b/scope/1"}},
		{"nodes in a scope", &Config{Nodes: map[string]*NodeConfig{"host.1a2b": {Link: DialIn("s1")}, "hostess": {Link: DialIn("s2")}}, Slices: two}, nil,
			[]string{"nodes/host.1a2b"}},
		{"scope holds content", &Config{Nodes: map[string]*NodeConfig{}, Slices: map[string]*Slice{"fleet": {Scope: []string{"fleet.*"}}}},
			map[string][]*Config{"fleet": {
				{Nodes: map[string]*NodeConfig{"fleet": {}, "host.1": {}}, Grants: []Grant{{"*", "fleet.x", LevelUse}, {"*", "*", LevelUse}}},
				{Nodes: map[string]*NodeConfig{"host.1": {}}},
			}}, []string{"slices/fleet/scope", "slices/fleet/scope"}},
		{"no admin default", &Config{Nodes: map[string]*NodeConfig{}, Defaults: map[string]string{adminHash: "x"}}, nil, []string{"defaults/" + hex.EncodeToString([]byte(adminHash))}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := ValidateEnv{SecretExists: func(string) bool { return true }}
			if c.docs != nil {
				env.SliceDocs = func(id string) []*Config { return c.docs[id] }
			}
			var got []string
			for _, p := range Validate(c.cfg, env) {
				got = append(got, strings.Join(p.Path, "/"))
			}
			sort.Strings(got)
			sort.Strings(c.want)
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Fatalf("problems %v, want %v", got, c.want)
			}
		})
	}
}

func newHookedManager(t *testing.T, dir string, clk session.Clock, o Options) (*Manager, *recApplier) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	o.Store, o.Clock = s, clk
	m, err := NewManager(o)
	if err != nil {
		t.Fatal(err)
	}
	a := &recApplier{}
	m.Start(a)
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		_ = m.SetSecret("cred-"+id, []byte("value of cred-"+id))
	}
	return m, a
}

// A manager with no state but a high-water mark starts empty and confirmed at
// the mark, so a slice defined again never repeats a revision.
func TestManagerHighWaterStart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s, _ := OpenStore(dir)
	if err := s.Write(fileHighWater, cbor.AppendUint(nil, 7)); err != nil {
		t.Fatal(err)
	}
	m, a := newManager(t, dir, nil)
	if snap := m.Get(); snap.Revision != 7 || snap.State != Confirmed || len(snap.Config.Nodes) != 0 {
		t.Fatalf("%+v", snap)
	}
	if r, d := a.last(); r != 7 || len(d.Nodes) != 0 {
		t.Fatalf("applied %d %v", r, d)
	}
	if _, ok := m.RollbackTarget(); ok {
		t.Fatal("a rollback target while confirmed")
	}
	if _, err := m.Commit(&CommitRequest{Base: 0, Config: doc("a")}); code(err) != status.Aborted {
		t.Fatalf("%v", err)
	}
	if rev, err := m.Commit(&CommitRequest{Base: 7, Config: doc("a")}); err != nil || rev != 8 {
		t.Fatalf("%d %v", rev, err)
	}
	// With no mark, and no state, it is revision 0.
	m0, _ := newManager(t, t.TempDir(), nil)
	if m0.Get().Revision != 0 {
		t.Fatal(m0.Get().Revision)
	}
}

// OnConfirm is called, after the lock is released, for each revision that
// becomes confirmed: a commit without a window, a confirm, a rollback and
// the rollback at a deadline; never for a pending one.
func TestManagerOnConfirm(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	var lock sync.Mutex
	var mu sync.Mutex
	var got []uint64
	m, _ := newHookedManager(t, t.TempDir(), clk, Options{Lock: &lock, OnConfirm: func(rev uint64) {
		if !lock.TryLock() {
			t.Error("OnConfirm runs with the lock held")
			return
		}
		lock.Unlock()
		mu.Lock()
		got = append(got, rev)
		mu.Unlock()
	}})
	step := func(want ...uint64) {
		t.Helper()
		mu.Lock()
		defer mu.Unlock()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("confirmed %v, want %v", got, want)
		}
	}
	r1, _ := m.Commit(&CommitRequest{Base: 0, Config: doc("a")})
	step(r1)
	if rev, _ := m.Commit(&CommitRequest{Base: r1, Config: doc("a")}); rev != r1 {
		t.Fatal(rev)
	}
	step(r1) // an unchanged document is no new revision
	r2, _ := m.Commit(&CommitRequest{Base: r1, Config: doc("a", "b"), ConfirmWithinMs: 1000})
	step(r1)
	if err := m.Confirm(r2); err != nil {
		t.Fatal(err)
	}
	step(r1, r2)
	if err := m.Confirm(r2); err != nil {
		t.Fatal(err)
	}
	step(r1, r2) // already confirmed
	r3, _ := m.Commit(&CommitRequest{Base: r2, Config: doc("a"), ConfirmWithinMs: 1000})
	nr, err := m.Rollback(r3)
	if err != nil {
		t.Fatal(err)
	}
	step(r1, r2, nr)
	r4, _ := m.Commit(&CommitRequest{Base: nr, Config: doc("c"), ConfirmWithinMs: 1000})
	clk.Advance(time.Second)
	testutil.Eventually(t, 5*time.Second, func() bool { mu.Lock(); defer mu.Unlock(); return len(got) == 4 }, "no OnConfirm for the rollback at the deadline")
	step(r1, r2, nr, r4+1)
}

// Env is evaluated under the lock at each validation, and supplies the hooks
// that depend on the other documents; RollbackTarget is the confirmed document
// while a revision is pending.
func TestManagerEnvAndRollbackTarget(t *testing.T) {
	t.Parallel()
	var lock sync.Mutex
	evals := 0
	m, _ := newHookedManager(t, t.TempDir(), nil, Options{Lock: &lock, Env: func() ValidateEnv {
		if lock.TryLock() {
			lock.Unlock()
			t.Error("Env runs without the lock")
		}
		evals++
		return ValidateEnv{Slice: &SliceEnv{ID: "x", Scopes: [][]string{{"b.*"}}}}
	}})
	if _, ok := m.RollbackTarget(); ok {
		t.Fatal("pending?")
	}
	_, err := m.Commit(&CommitRequest{Base: 0, Config: doc("a")})
	if ps := ProblemsOf(err); len(ps) != 1 || ps[0].Path[1] != "a" {
		t.Fatalf("a node outside the scope: %v %v", err, ps)
	}
	if _, err := m.Validate(0, doc()); err != nil {
		t.Fatal(err)
	}
	if evals != 2 {
		t.Fatalf("Env was evaluated %d times", evals)
	}
	m2, _ := newManager(t, t.TempDir(), nil)
	r1, _ := m2.Commit(&CommitRequest{Base: 0, Config: doc("a")})
	if _, err := m2.Commit(&CommitRequest{Base: r1, Config: doc("a", "b"), ConfirmWithinMs: 5000}); err != nil {
		t.Fatal(err)
	}
	tgt, ok := m2.RollbackTarget()
	if !ok || !tgt.Equal(doc("a")) {
		t.Fatalf("%v %v", ok, tgt)
	}
	tgt.Nodes["z"] = &NodeConfig{}
	if t2, _ := m2.RollbackTarget(); len(t2.Nodes) != 1 {
		t.Fatal("RollbackTarget shares the document")
	}
}

// Stop stops the timer and ends watches; a stopped manager changes nothing
// more, and can still be read.
func TestManagerStop(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	m, a := newManager(t, t.TempDir(), clk)
	r1, _ := m.Commit(&CommitRequest{Base: 0, Config: doc("a")})
	r2, err := m.Commit(&CommitRequest{Base: r1, Config: doc("a", "b"), ConfirmWithinMs: 1000})
	if err != nil {
		t.Fatal(err)
	}
	events, _, cancel := m.Watch()
	defer cancel()
	m.Stop()
	if !m.Stopped() {
		t.Fatal("not stopped")
	}
	for range events {
	}
	clk.Advance(time.Hour)
	if r, _ := a.last(); r != r2 || m.Get().State != Pending {
		t.Fatalf("a stopped manager rolled back: %d %v", r, m.Get().State)
	}
	if code(m.Confirm(r2)) != status.Unimplemented {
		t.Fatal("Confirm")
	}
	if _, err := m.Rollback(r2); code(err) != status.Unimplemented {
		t.Fatal("Rollback")
	}
	if _, err := m.Commit(&CommitRequest{Base: r2, Config: doc("a")}); code(err) != status.Unimplemented {
		t.Fatal("Commit")
	}
	if tgt, ok := m.RollbackTarget(); !ok || !tgt.Equal(doc("a")) {
		t.Fatal("RollbackTarget")
	}
	if _, ok := m.SecretValue("cred-a"); !ok {
		t.Fatal("SecretValue")
	}
	ev, _, c2 := m.Watch()
	defer c2()
	if _, ok := <-ev; ok {
		t.Fatal("a watch of a stopped manager")
	}
}

// Slice documents are validated against the scopes of the slice: with two
// scopes (a pending revision of the hub's document), a node or a target must
// lie in both; and a secret value another document names is refused.
func TestValidateSliceEnv(t *testing.T) {
	t.Parallel()
	exists := func(string) bool { return true }
	val := func(n string) ([]byte, bool) { return []byte("v-" + n), true }
	env := func(scopes ...[]string) ValidateEnv {
		return ValidateEnv{SecretExists: exists, SecretValue: val, Slice: &SliceEnv{ID: "fleet", Scopes: scopes}}
	}
	fleet := []string{"fleet.*", "host.*"}
	paths := func(c *Config, e ValidateEnv) string {
		var out []string
		for _, p := range Validate(c, e) {
			out = append(out, strings.Join(p.Path, "/"))
		}
		return strings.Join(out, ",")
	}
	node := func(id string) *NodeConfig { return &NodeConfig{Link: DialIn("s-" + id)} }
	c := &Config{Nodes: map[string]*NodeConfig{"fleet": node("fleet"), "host.1": node("host1")},
		Grants: []Grant{{"*", "fleet.x", LevelUse}, {"*", "host.*", LevelUse}}}
	if got := paths(c, env(fleet)); got != "" {
		t.Fatalf("%q", got)
	}
	// While a revision of the hub's document is pending, the narrower scope
	// of the rollback target counts too.
	if got := paths(c, env(fleet, []string{"fleet.*"})); got != "nodes/host.1,grants/1/target" {
		t.Fatalf("%q", got)
	}
	if got := paths(c, env()); got != "nodes/fleet,nodes/host.1,grants/0/target,grants/1/target" {
		t.Fatalf("no scope: %q", got)
	}
	// defaults, extensions and slices.
	d := &Config{Nodes: map[string]*NodeConfig{}, Defaults: map[string]string{"k": "x"}, Extensions: map[string][]byte{"e": {0xa0}},
		Slices: map[string]*Slice{"x": {Scope: []string{"x.*"}}}}
	if got := paths(d, env(fleet)); got != "slices,defaults,extensions" {
		t.Fatalf("%q", got)
	}
	// Foreign secret values.
	foreign := env(fleet)
	foreign.ForeignSecretValues = func() [][]byte { return [][]byte{[]byte("v-s-host1")} }
	if got := paths(c, foreign); got != "nodes/host.1/link/credential" {
		t.Fatalf("%q", got)
	}
}

// A document that turns hosting on and holds a client bridge round-trips
// through its encoding and its JSON form, and validates by
// sparrow.bridges.configuration.
func TestHostingAndBridges(t *testing.T) {
	t.Parallel()
	sensor := &schema.Facet{Name: "acme.sensor", Version: "1.0.0", Services: []schema.Service{{Name: "sensor", Methods: []schema.Method{
		{Name: "read", Input: schema.Named(schema.TypeUnit), Output: schema.Named(schema.TypeUint)}}}}}
	enc, err := sensor.CanonicalBytes()
	if err != nil {
		t.Fatal(err)
	}
	pin := bytes.Repeat([]byte{9}, 32)
	c := &Config{Nodes: map[string]*NodeConfig{
		"depot":  {Link: Bridged(Bridge{Protocol: HTTP, At: Endpoint{URL: ptr("https://depot.example.com/sparrow/http/acme.sensor")}, Facet: enc, Secret: "depot-token", Header: "X-Api-Key", Pin: pin})},
		"office": {Link: Bridged(Bridge{Protocol: JSONRPC, At: Endpoint{Command: ptr("lsp-bridge")}, Facet: enc})},
	}, Host: &Hosting{Protocols: []Protocol{HTTP, JSONRPC}, AnonymousRate: ptr(uint64(0)), TrustForwarded: ptr(true)}}
	b := c.Encode()
	d, err := DecodeConfig(b)
	if err != nil || !d.Equal(c) || !reflect.DeepEqual(d.Host, c.Host) {
		t.Fatalf("round trip: %v", err)
	}
	codec, _ := value.New(adminiface.Facet(16))
	if _, err := codec.Decode(schema.Named(adminiface.TypeConfig), b); err != nil {
		t.Fatal(err)
	}
	j, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var c2 Config
	if err := json.Unmarshal(j, &c2); err != nil || !c2.Equal(c) {
		t.Fatalf("JSON round trip: %v\n%s", err, j)
	}
	if h := (*Hosting)(nil); h.Rate() != DefaultAnonymousRate || h.Hosts(HTTP) || h.Forwarded() {
		t.Error("no hosting is the defaults")
	}
	if got := c.Host.Rate(); got != 0 {
		t.Errorf("a rate of 0 is %d", got)
	}
	if _, err := DecodeConfig(append([]byte{0x86, 0xa0, 0xf6, 0xf6, 0xf6, 0xf6, 0x81, 0x81}, 0x18, 99)); err == nil {
		t.Error("protocol 99 decoded")
	}

	env := ValidateEnv{Web: true, BridgeCommand: func(n string) bool { return n == "lsp-bridge" },
		SecretExists: func(n string) bool { return n == "depot-token" }}
	bridge := func(mut func(b *Bridge)) *Config {
		b := Bridge{Protocol: HTTP, At: Endpoint{URL: ptr("https://depot.example.com/x")}, Facet: enc}
		mut(&b)
		return &Config{Nodes: map[string]*NodeConfig{"depot": {Link: Bridged(b)}}}
	}
	for _, tc := range []struct {
		name string
		cfg  *Config
		env  func(*ValidateEnv)
		want []string // the paths, joined by "/", of the problems
	}{
		{"hosting", &Config{Nodes: map[string]*NodeConfig{}, Host: &Hosting{Protocols: []Protocol{HTTP, Connect}}}, nil, nil},
		{"hosting needs the web profile", &Config{Nodes: map[string]*NodeConfig{}, Host: &Hosting{Protocols: []Protocol{HTTP}}}, func(e *ValidateEnv) { e.Web = false }, []string{"host/protocols"}},
		{"hosting nothing needs no web profile", &Config{Nodes: map[string]*NodeConfig{}, Host: &Hosting{}}, func(e *ValidateEnv) { e.Web = false }, nil},
		{"a protocol twice", &Config{Nodes: map[string]*NodeConfig{}, Host: &Hosting{Protocols: []Protocol{HTTP, GRPC, HTTP}}}, nil, []string{"host/protocols/2"}},
		{"a protocol that doesn't exist", &Config{Nodes: map[string]*NodeConfig{}, Host: &Hosting{Protocols: []Protocol{79}}}, nil, []string{"host/protocols/0"}},
		{"a good bridge is not supported yet", bridge(func(b *Bridge) { b.Secret = "depot-token"; b.Header = "X-Api-Key" }), nil, []string{"nodes/depot/link/bridge"}},
		{"a url that is http", bridge(func(b *Bridge) { b.At.URL = ptr("http://depot.example.com/x") }), nil, []string{"nodes/depot/link/bridge/at/url", "nodes/depot/link/bridge"}},
		{"wss for http", bridge(func(b *Bridge) { b.At.URL = ptr("wss://depot.example.com/x") }), nil, []string{"nodes/depot/link/bridge/at/url", "nodes/depot/link/bridge"}},
		{"wss for jsonrpc", bridge(func(b *Bridge) { b.Protocol = JSONRPC; b.At.URL = ptr("wss://depot.example.com/x") }), nil, []string{"nodes/depot/link/bridge"}},
		{"a command for http", bridge(func(b *Bridge) { b.At = Endpoint{Command: ptr("lsp-bridge")} }), nil, []string{"nodes/depot/link/bridge/at/command", "nodes/depot/link/bridge"}},
		{"a command the hub lacks", bridge(func(b *Bridge) { b.Protocol = JSONRPC; b.At = Endpoint{Command: ptr("nope")} }), nil, []string{"nodes/depot/link/bridge/at/command", "nodes/depot/link/bridge"}},
		{"a command with a secret", bridge(func(b *Bridge) {
			b.Protocol = JSONRPC
			b.At = Endpoint{Command: ptr("lsp-bridge")}
			b.Secret = "depot-token"
		}), nil, []string{"nodes/depot/link/bridge/secret", "nodes/depot/link/bridge"}},
		{"a secret that isn't stored", bridge(func(b *Bridge) { b.Secret = "missing" }), nil, []string{"nodes/depot/link/bridge/secret", "nodes/depot/link/bridge"}},
		{"a pin of 31 bytes", bridge(func(b *Bridge) { b.Pin = pin[:31] }), nil, []string{"nodes/depot/link/bridge/pin", "nodes/depot/link/bridge"}},
		{"a header that isn't a field name", bridge(func(b *Bridge) { b.Header = "X Key" }), nil, []string{"nodes/depot/link/bridge/header", "nodes/depot/link/bridge"}},
		{"a facet that isn't one", bridge(func(b *Bridge) { b.Facet = []byte{0x01} }), nil, []string{"nodes/depot/link/bridge/facet", "nodes/depot/link/bridge"}},
		{"a bridge that is a peer", func() *Config {
			c := bridge(func(*Bridge) {})
			c.Nodes["depot"].Peer = ptr(true)
			return c
		}(), nil, []string{"nodes/depot/peer", "nodes/depot/link/bridge"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := env
			if tc.env != nil {
				tc.env(&e)
			}
			var got []string
			for _, p := range Validate(tc.cfg, e) {
				got = append(got, strings.Join(p.Path, "/"))
			}
			sort.Strings(got)
			sort.Strings(tc.want)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("problems at %v, want %v", got, tc.want)
			}
		})
	}
	// A slice's document has no host.
	slice := &Config{Nodes: map[string]*NodeConfig{}, Host: &Hosting{}}
	if ps := Validate(slice, ValidateEnv{Slice: &SliceEnv{ID: "fleet", Scopes: [][]string{{"fleet.*"}}}}); len(ps) != 1 || ps[0].Path[0] != "host" {
		t.Errorf("slice document: %v", ps)
	}
}
