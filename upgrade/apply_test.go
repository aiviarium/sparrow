package upgrade

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	hubUnit     = "acme-hub.service"
	serveUnit   = "acme-serve.service"
	upgradeUnit = "acme-upgrade.service"
	upgradePath = "acme-upgrade.path"
)

// program is a stand-in for the program: a script that says its version.
func program(version string) []byte { return []byte("#!/bin/sh\necho acme " + version + "\n") }

// source is a release source in memory, with the files of each release by name.
type source struct {
	latest string
	files  map[string]map[string][]byte
	// warns are what it warns about when it is asked for the checksums.
	warn func(string)
}

func (s *source) Name() string { return "the test releases" }

func (s *source) Latest(context.Context) (string, string, error) { return s.latest, "", nil }

func (s *source) Sums(_ context.Context, tag string) (map[string][]byte, error) {
	files, ok := s.files[tag]
	if !ok {
		return nil, fmt.Errorf("no release %s", tag)
	}
	if s.warn != nil {
		s.warn("the release has no signature")
	}
	sums := map[string][]byte{}
	for name, data := range files {
		sum := sha256.Sum256(data)
		sums[name] = sum[:]
	}
	return sums, nil
}

func (s *source) Download(_ context.Context, tag, name, dir string, _ []byte) (string, error) {
	data, ok := s.files[tag][name]
	if !ok {
		return "", fmt.Errorf("no %s in %s", name, tag)
	}
	f, err := os.CreateTemp(dir, "."+name+".new.*")
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return "", err
	}
	return f.Name(), f.Chmod(0o755)
}

// fakeSystem runs systemctl as a log, and everything else for real.
type fakeSystem struct {
	mu   sync.Mutex
	cmds []string
	// failRestart makes restarting that unit fail.
	failRestart string
}

func (f *fakeSystem) Run(ctx context.Context, in io.Reader, name string, args ...string) ([]byte, error) {
	if name != "systemctl" {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Stdin = in
		return cmd.Output()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cmds = append(f.cmds, strings.Join(args, " "))
	if len(args) == 2 && args[0] == "restart" && args[1] == f.failRestart {
		return nil, errors.New("unit failed")
	}
	return nil, nil
}

func (f *fakeSystem) commands() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.cmds...)
}

// newer compares releases of the form vMAJOR.MINOR.PATCH.
func newer(a, b string) bool {
	var an, am, ap, bn, bm, bp int
	fmt.Sscanf(strings.TrimPrefix(a, "v"), "%d.%d.%d", &an, &am, &ap)
	fmt.Sscanf(strings.TrimPrefix(b, "v"), "%d.%d.%d", &bn, &bm, &bp)
	return [3]int{an, am, ap} != [3]int{bn, bm, bp} && (an > bn || an == bn && (am > bm || am == bm && ap > bp))
}

type world struct {
	l   Layout
	src *source
	sys *fakeSystem
	// running is the version the server runs now, as health sees it.
	running string
	refresh int
}

func newWorld(t *testing.T) *world {
	root := t.TempDir()
	w := &world{src: &source{latest: "v1.1.0", files: map[string]map[string][]byte{}}, sys: &fakeSystem{}, running: "1.0.0"}
	w.l = Layout{Binary: filepath.Join(root, "bin", "acme"), Previous: filepath.Join(root, "bin", "acme.previous"), Dir: filepath.Join(root, "upgrade"),
		RequestDir: filepath.Join(root, "upgrade", "request"), ServerFile: filepath.Join(root, "etc", "server.json"), UnitDir: filepath.Join(root, "units"),
		Socket: filepath.Join(root, "acme.sock")}
	write(t, w.l.Binary, program("1.0.0"), 0o755)
	write(t, w.l.ServerFile, []byte(`{"dataDir":"/d"}`), 0o644)
	for _, u := range []string{hubUnit, serveUnit} {
		write(t, filepath.Join(w.l.UnitDir, u), []byte("unit "+u+" of 1.0.0"), 0o644)
	}
	w.src.files["v1.1.0"] = map[string][]byte{"acme-linux-amd64": program("1.1.0"), "acme-linux-arm64": program("1.1.0")}
	return w
}

func write(t *testing.T, p string, b []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, mode); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func (w *world) options() Options {
	return Options{Layout: w.l, Program: "acme", Source: func(warn func(string)) Source { w.src.warn = warn; return w.src }, Newer: newer,
		ValidTag: func(s string) bool { return strings.HasPrefix(s, "v") },
		System:   w.sys, From: "1.0.0", OS: "linux", Arch: "amd64",
		HealthTimeout: 300 * time.Millisecond, HealthEvery: time.Millisecond,
		Healthy: func(_ context.Context, version string) error {
			if version != w.running {
				return fmt.Errorf("acme serve runs %s", w.running)
			}
			return nil
		},
		Refresh: func(context.Context) error {
			w.refresh++
			// The new program writes a unit of its own.
			return os.WriteFile(filepath.Join(w.l.UnitDir, hubUnit), []byte("unit of 1.1.0"), 0o644)
		},
		Units:     func() []string { return []string{hubUnit, serveUnit} },
		UnitFiles: []string{hubUnit, serveUnit, upgradeUnit, upgradePath}}
}

func TestUpgradeToTheNewestRelease(t *testing.T) {
	w := newWorld(t)
	o := w.options()
	o.ID, o.Job = "a1", "j1"
	o.Refresh = func(ctx context.Context) error {
		w.refresh++
		// The server runs the new version once it is restarted.
		w.running = "1.1.0"
		return nil
	}
	var logged []string
	o.Log = func(_, text string) { logged = append(logged, text) }
	st, err := Apply(context.Background(), o)
	if err != nil || st.State != Done || st.From != "1.0.0" || st.To != "1.1.0" || st.ID != "a1" || st.Job != "j1" {
		t.Fatalf("%+v %v\n%s", st, err, strings.Join(logged, "\n"))
	}
	if string(program("1.1.0")) != read(t, w.l.Binary) || string(program("1.0.0")) != read(t, w.l.Previous) {
		t.Fatal("the program is not the release's, or the one before is not kept")
	}
	if got := w.sys.commands(); strings.Join(got, "|") != "restart "+hubUnit+"|restart "+serveUnit {
		t.Fatalf("systemctl: %v", got)
	}
	if w.refresh != 1 || read(t, filepath.Join(w.l.BeforeDir(), "server.json")) != `{"dataDir":"/d"}` {
		t.Fatal("the new program was not refreshed, or server.json was not kept")
	}
	if fi, err := os.Stat(w.l.BeforeDir()); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("the folder of what is kept: %v %v", fi, err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(w.l.Binary), ".acme-*.new.*")); len(left) > 0 {
		t.Fatalf("left over: %v", left)
	}
	// What the server reads: the state, and the log it streams.
	s, err := w.l.State()
	if err != nil || s == nil || s.State != Done || !s.Ended() {
		t.Fatalf("state: %+v %v", s, err)
	}
	lines, next, err := w.l.Lines(0)
	if err != nil || len(lines) != len(logged) || next == 0 {
		t.Fatalf("log: %d lines for %d logged, %v", len(lines), len(logged), err)
	}
	more, same, _ := w.l.Lines(next)
	if len(more) != 0 || same != next {
		t.Fatalf("a second read from the end: %v %d", more, same)
	}
	// What the source warns about goes to the log as a warning.
	var warned bool
	for _, l := range lines {
		warned = warned || l.Level == "warn" && l.Text == "the release has no signature"
	}
	if !warned {
		t.Fatalf("the source's warning is not in the log: %v", lines)
	}
}

func TestAnUpgradeThatDoesNotComeUpRollsBack(t *testing.T) {
	w := newWorld(t)
	// The server never runs 1.1.0: health says 1.0.0 whatever is asked.
	st, err := Apply(context.Background(), w.options())
	if err != nil || st.State != RolledBack || !strings.Contains(st.Message, "within") {
		t.Fatalf("%+v %v", st, err)
	}
	if read(t, w.l.Binary) != string(program("1.0.0")) {
		t.Fatal("the old program is not back")
	}
	if read(t, filepath.Join(w.l.UnitDir, hubUnit)) != "unit "+hubUnit+" of 1.0.0" {
		t.Fatal("the unit the new program wrote is still there")
	}
	// Restarted on the new program, then on the old.
	got := w.sys.commands()
	restarts := 0
	for _, c := range got {
		if strings.HasPrefix(c, "restart ") {
			restarts++
		}
	}
	if restarts != 4 || !contains(got, "daemon-reload") {
		t.Fatalf("systemctl: %v", got)
	}
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func TestAUnitTheNewProgramMadeGoesWhenItRollsBack(t *testing.T) {
	w := newWorld(t)
	o := w.options()
	o.Refresh = func(context.Context) error {
		return os.WriteFile(filepath.Join(w.l.UnitDir, upgradePath), []byte("new"), 0o644)
	}
	if st, err := Apply(context.Background(), o); err != nil || st.State != RolledBack {
		t.Fatalf("%+v %v", st, err)
	}
	if _, err := os.Stat(filepath.Join(w.l.UnitDir, upgradePath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the unit the new program made stays: %v", err)
	}
}

func TestAnUpgradeThatCannotRestartRollsBack(t *testing.T) {
	w := newWorld(t)
	w.running = "1.1.0"
	w.sys.failRestart = serveUnit
	st, err := Apply(context.Background(), w.options())
	// Restarting fails for the old program too, so there is nothing to say but where everything is.
	if err != nil || st.State != Failed || !strings.Contains(st.Message, "rollback failed") || !strings.Contains(st.Message, w.l.Previous) {
		t.Fatalf("%+v %v", st, err)
	}
	if read(t, w.l.Binary) != string(program("1.0.0")) {
		t.Fatal("the old program is not back, though the restart is what failed")
	}
}

func TestAProgramThatIsNotTheReleaseChangesNothing(t *testing.T) {
	for name, tc := range map[string]func(w *world){
		"the wrong version": func(w *world) {
			w.src.files["v1.1.0"] = map[string][]byte{"acme-linux-amd64": program("9.9.9")}
		},
		"no program for this system": func(w *world) {
			w.src.files["v1.1.0"] = map[string][]byte{"acme-linux-arm64": program("1.1.0")}
		},
		"a program that does not run": func(w *world) {
			w.src.files["v1.1.0"] = map[string][]byte{"acme-linux-amd64": []byte("#!/bin/sh\nexit 3\n")}
		},
		"a release that is not there": func(w *world) { w.src.latest = "v2.0.0" },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			tc(w)
			st, err := Apply(context.Background(), w.options())
			if err != nil || st.State != Failed || !strings.Contains(st.Message, "nothing was changed") {
				t.Fatalf("%+v %v", st, err)
			}
			if read(t, w.l.Binary) != string(program("1.0.0")) || len(w.sys.commands()) != 0 || w.refresh != 0 {
				t.Fatal("something was changed")
			}
			if left, _ := filepath.Glob(filepath.Join(filepath.Dir(w.l.Binary), ".acme-*.new.*")); len(left) > 0 {
				t.Fatalf("left over: %v", left)
			}
		})
	}
}

func TestAProgramThatSaysItIsTheReleaseWithAV(t *testing.T) {
	w := newWorld(t)
	w.src.files["v1.1.0"] = map[string][]byte{"acme-linux-amd64": []byte("#!/bin/sh\necho acme v1.1.0\n")}
	w.running = "1.1.0"
	if st, err := Apply(context.Background(), w.options()); err != nil || st.State != Done {
		t.Fatalf("%+v %v", st, err)
	}
}

func TestOnlyANewerReleaseUnlessAskedFor(t *testing.T) {
	w := newWorld(t)
	w.src.latest = "v1.0.0"
	st, err := Apply(context.Background(), w.options())
	if err != nil || st.State != Done || !strings.Contains(st.Message, "newest release is 1.0.0") || len(w.sys.commands()) != 0 {
		t.Fatalf("the newest is what runs: %+v %v", st, err)
	}
	// A version asked for is taken, older than the one that runs too.
	w.src.files["v0.9.0"] = map[string][]byte{"acme-linux-amd64": program("0.9.0")}
	w.running = "0.9.0"
	o := w.options()
	o.To = "0.9.0"
	st, err = Apply(context.Background(), o)
	if err != nil || st.State != Done || st.To != "0.9.0" || read(t, w.l.Binary) != string(program("0.9.0")) {
		t.Fatalf("going back: %+v %v", st, err)
	}
	o.To = "../../etc"
	st, _ = Apply(context.Background(), o)
	if st.State != Failed || !strings.Contains(st.Message, "not a release's version") {
		t.Fatalf("a path as the version: %+v", st)
	}
}

// The steps a server adds run in their places: what it fetches besides the program and what it keeps come before
// anything is replaced, and what it puts back comes between the units and the restart.
func TestTheServersOwnSteps(t *testing.T) {
	w := newWorld(t)
	var steps []string
	o := w.options()
	o.BeforeReplace = func(_ context.Context, version string) error { steps = append(steps, "before "+version); return nil }
	o.Others = func(_ context.Context, j *Journal, f Fetched) error {
		steps = append(steps, "others "+f.Tag+" "+f.Own+" "+f.Source.Name())
		if _, ok := f.Sums["acme-linux-arm64"]; !ok {
			t.Error("the checksums of the other systems' programs")
		}
		return nil
	}
	o.Keep = func(_ context.Context, j *Journal) error { steps = append(steps, "keep"); return nil }
	o.Restore = func(_ context.Context, j *Journal) error {
		steps = append(steps, "restore "+strings.Join(w.sys.commands(), ","))
		return nil
	}
	st, err := Apply(context.Background(), o)
	if err != nil || st.State != RolledBack {
		t.Fatalf("%+v %v", st, err)
	}
	want := "before 1.1.0|others v1.1.0 acme-linux-amd64 the test releases|keep|restore restart acme-hub.service,restart acme-serve.service,daemon-reload"
	if got := strings.Join(steps, "|"); got != want {
		t.Fatalf("steps\n%s\nwant\n%s", got, want)
	}
}

func TestAStepThatFailsBeforeTheSwitchChangesNothing(t *testing.T) {
	for name, tc := range map[string]struct {
		set  func(o *Options)
		want string
	}{
		"before": {func(o *Options) {
			o.BeforeReplace = func(context.Context, string) error { return errors.New("no marker") }
		}, "nothing was changed"},
		"others": {func(o *Options) {
			o.Others = func(context.Context, *Journal, Fetched) error { return errors.New("no program") }
		}, "the server's own program was not replaced"},
		"keep": {func(o *Options) {
			o.Keep = func(context.Context, *Journal) error { return errors.New("no room") }
		}, "keeping what is replaced: no room; nothing was changed"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			o := w.options()
			tc.set(&o)
			st, err := Apply(context.Background(), o)
			if err != nil || st.State != Failed || !strings.Contains(st.Message, tc.want) {
				t.Fatalf("%+v %v", st, err)
			}
			if read(t, w.l.Binary) != string(program("1.0.0")) || len(w.sys.commands()) != 0 || w.refresh != 0 {
				t.Fatal("something was changed")
			}
		})
	}
}
