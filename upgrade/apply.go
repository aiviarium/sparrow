package upgrade

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Source is where releases come from.
type Source interface {
	// Name says where, for people.
	Name() string
	// Latest is the tag of the newest release.
	Latest(ctx context.Context) (tag, notes string, err error)
	// Sums are the SHA-256 of the release's files by name, from its SHA256SUMS, checked.
	Sums(ctx context.Context, tag string) (map[string][]byte, error)
	// Download reads a release's file into a new executable file in dir, checked against sum, and answers its
	// name. The caller renames it into place or removes it.
	Download(ctx context.Context, tag, name, dir string, sum []byte) (string, error)
}

// System runs commands: systemctl, and the new program's version.
type System interface {
	// Run runs a command with stdin and returns its standard output; the error carries the end of its standard
	// error.
	Run(ctx context.Context, stdin io.Reader, name string, args ...string) ([]byte, error)
}

// Fetched is the release Apply has fetched the program of.
type Fetched struct {
	Source Source
	Tag    string
	// Own is the name of the release's file for this system, which Apply has fetched.
	Own string
	// Sums are the SHA-256 of the release's files by name.
	Sums map[string][]byte
}

// Options of one upgrade. What a server fills in for itself is marked.
type Options struct {
	Layout Layout
	// Program is the program's name (server's own): the release's file for a system is PROGRAM-OS-ARCH, and
	// PROGRAM version prints "PROGRAM VERSION".
	Program string
	// Source (server's own) answers where releases come from. What it warns about, a release that goes on with
	// its checksums alone, it tells to warn.
	Source func(warn func(msg string)) Source
	// Newer (server's own) reports whether the release tag a is newer than the version b, and ValidTag whether s
	// is a release's tag.
	Newer    func(a, b string) bool
	ValidTag func(s string) bool
	System   System
	// From is the version of the program that runs now. To is the release asked for: the newest when "". ID
	// names the request and Job the job that waits for it.
	From, To, ID, Job string
	// Log gets each line as it is written, besides the log file.
	Log func(level, text string)
	// OS and Arch are the system the program is for (default this one).
	OS, Arch string
	// Healthy (server's own) says whether the server runs the version and is linked; it is asked until it says
	// yes or HealthTimeout ends.
	Healthy func(ctx context.Context, version string) error
	// HealthTimeout and HealthEvery bound the wait and space the tries (default 3 minutes and 2 seconds).
	HealthTimeout, HealthEvery time.Duration
	// Refresh runs the new program's `server refresh`, which brings the units and Bun in step with it (default:
	// run it).
	Refresh func(ctx context.Context) error
	// BeforeReplace runs once the release to install is known and it is worth installing, before anything is
	// replaced (nil: nothing).
	BeforeReplace func(ctx context.Context, version string) error
	// Others (server's own) runs once the program for this system is fetched, still before anything is replaced:
	// it fetches the release's other files (nil: nothing). Its error stops the upgrade.
	Others func(ctx context.Context, j *Journal, f Fetched) error
	// Units (server's own) are the units to restart, in order, asked for each restart.
	Units func() []string
	// UnitFiles (server's own) are the unit files an upgrade keeps and puts back.
	UnitFiles []string
	// BeforeMode (server's own) is the mode of Layout.BeforeDir (default 0700).
	BeforeMode os.FileMode
	// Keep (server's own) keeps what else a rollback needs in Layout.BeforeDir, such as the server's data, once
	// the program, the configuration file and the units are kept. Restore puts it back, with the units stopped
	// as it needs, after the configuration file and the units are back and before the restart. Both are optional.
	Keep    func(ctx context.Context, j *Journal) error
	Restore func(ctx context.Context, j *Journal) error
}

// DefaultHealthTimeout is how long the server has to come up on the new program, and again on the old one.
const DefaultHealthTimeout = 3 * time.Minute

type run struct {
	o   Options
	j   *Journal
	src Source
}

// Apply upgrades the server. The state it ends in is the answer; an error is for what stopped it from saying so.
func Apply(ctx context.Context, o Options) (State, error) {
	if o.OS == "" {
		o.OS = runtime.GOOS
	}
	if o.Arch == "" {
		o.Arch = runtime.GOARCH
	}
	if o.HealthTimeout == 0 {
		o.HealthTimeout = DefaultHealthTimeout
	}
	if o.HealthEvery == 0 {
		o.HealthEvery = 2 * time.Second
	}
	if o.BeforeMode == 0 {
		o.BeforeMode = 0o700
	}
	if o.ID == "" {
		o.ID = NewID()
	}
	st := State{ID: o.ID, From: o.From, To: o.To, Job: o.Job}
	j, err := OpenJournal(o.Layout, st, o.Log)
	if err != nil {
		return st, err
	}
	defer j.Close()
	r := &run{o: o, j: j}
	r.src = o.Source(func(msg string) { j.Logf("warn", "%s", msg) })
	j.Set(Running, "")
	tag, err := r.resolve(ctx)
	if err != nil {
		return j.Fail(Failed, "%v", err), nil
	}
	j.st.To = strings.TrimPrefix(tag, "v")
	j.Set(Running, "")
	// Without a version asked for, only a newer release is worth it; a version asked for is taken, older too:
	// that is how to go back.
	if j.st.To == j.st.From || o.To == "" && o.ValidTag(j.st.From) && !o.Newer(tag, j.st.From) {
		j.Logf("info", "the server runs %s, and the newest release is %s", j.st.From, j.st.To)
		j.Set(Done, "the server runs "+j.st.From+", and the newest release is "+j.st.To)
		return j.st, nil
	}
	j.Logf("info", "upgrading %s from %s to %s, from %s", o.Program, j.st.From, j.st.To, r.src.Name())
	if o.BeforeReplace != nil {
		if err := o.BeforeReplace(ctx, j.st.To); err != nil {
			return j.Fail(Failed, "%v; nothing was changed", err), nil
		}
	}
	next, f, err := r.fetch(ctx, tag)
	if err != nil {
		return j.Fail(Failed, "%v; nothing was changed", err), nil
	}
	defer os.Remove(next)
	if o.Others != nil {
		if err := o.Others(ctx, j, f); err != nil {
			return j.Fail(Failed, "%v; the server's own program was not replaced", err), nil
		}
	}
	if err := r.keepBefore(ctx); err != nil {
		return j.Fail(Failed, "keeping what is replaced: %v; nothing was changed", err), nil
	}
	return r.switchTo(ctx, next), nil
}

// resolve finds the release to install.
func (r *run) resolve(ctx context.Context) (string, error) {
	if v := r.o.To; v != "" {
		if !ValidVersion(v) {
			return "", fmt.Errorf("%q is not a release's version, such as 0.9.1", v)
		}
		return "v" + strings.TrimPrefix(v, "v"), nil
	}
	tag, _, err := r.src.Latest(ctx)
	if err != nil {
		return "", fmt.Errorf("the newest release: %w", err)
	}
	return tag, nil
}

// fetch downloads the server's own program next to the binary, checked against the release's SHA256SUMS, and
// checks it runs here and is the release.
func (r *run) fetch(ctx context.Context, tag string) (string, Fetched, error) {
	sums, err := r.src.Sums(ctx, tag)
	if err != nil {
		return "", Fetched{}, err
	}
	name := r.o.Program + "-" + r.o.OS + "-" + r.o.Arch
	sum, ok := sums[name]
	if !ok {
		return "", Fetched{}, fmt.Errorf("the release %s has no program for %s/%s (%s)", tag, r.o.OS, r.o.Arch, name)
	}
	r.j.Logf("info", "fetching %s of %s", name, tag)
	tmp, err := r.src.Download(ctx, tag, name, filepath.Dir(r.o.Layout.Binary), sum)
	if err != nil {
		return "", Fetched{}, err
	}
	r.j.Logf("info", "%s matches the release's SHA256SUMS", name)
	out, err := r.o.System.Run(ctx, nil, tmp, "version")
	if err != nil {
		os.Remove(tmp)
		return "", Fetched{}, fmt.Errorf("the program of %s does not run here: %w", tag, err)
	}
	got := strings.TrimPrefix(strings.TrimSpace(string(out)), r.o.Program+" ")
	if want := strings.TrimPrefix(tag, "v"); strings.TrimPrefix(got, "v") != want {
		os.Remove(tmp)
		return "", Fetched{}, fmt.Errorf("the program of %s says it is %q", tag, got)
	}
	r.j.Logf("info", "it runs here as %s", got)
	return tmp, Fetched{Source: r.src, Tag: tag, Own: name, Sums: sums}, nil
}

// keepBefore copies what the upgrade replaces: the program, the configuration file and the units, so that a
// rollback puts them back.
func (r *run) keepBefore(ctx context.Context) error {
	l := r.o.Layout
	dir := l.BeforeDir()
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, r.o.BeforeMode); err != nil {
		return err
	}
	if err := CopyFile(l.Binary, l.Previous, 0o755); err != nil {
		return fmt.Errorf("the program %s: %w", l.Binary, err)
	}
	if err := CopyFile(l.ServerFile, filepath.Join(dir, filepath.Base(l.ServerFile)), 0o644); err != nil {
		return fmt.Errorf("%s: %w", l.ServerFile, err)
	}
	for _, u := range r.o.UnitFiles {
		if err := CopyFile(filepath.Join(l.UnitDir, u), filepath.Join(dir, u), 0o644); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("the unit %s: %w", u, err)
		}
	}
	if r.o.Keep != nil {
		if err := r.o.Keep(ctx, r.j); err != nil {
			return err
		}
	}
	r.j.Logf("info", "kept the program as %s, and server.json and the units in %s", l.Previous, dir)
	return nil
}

// switchTo puts the new program in place, brings the files that go with it in step, restarts, and waits for the
// server to be healthy. When it is not, the old program is put back.
func (r *run) switchTo(ctx context.Context, next string) State {
	l := r.o.Layout
	if err := os.Rename(next, l.Binary); err != nil {
		return r.j.Fail(Failed, "replacing %s: %v; nothing was changed", l.Binary, err)
	}
	r.j.Logf("info", "%s is the new program", l.Binary)
	r.j.Set(Restarting, "")
	cause := ""
	if err := r.refreshAndRestart(ctx); err != nil {
		cause = err.Error()
	} else if err := r.waitHealthy(ctx, r.j.st.To); err != nil {
		cause = err.Error()
	}
	if cause == "" {
		r.j.Logf("info", "the server runs %s", r.j.st.To)
		r.j.Set(Done, "the server runs "+r.j.st.To)
		return r.j.st
	}
	r.j.Logf("error", "the new program did not come up healthy: %s", cause)
	r.j.Logf("info", "rolling back to %s", r.j.st.From)
	if err := r.rollback(ctx); err != nil {
		return r.j.Fail(Failed, "%s; and the rollback failed: %v. The program before is %s, and server.json, the units and the rest of what was kept are in %s: put them back by hand and restart %s",
			cause, err, l.Previous, l.BeforeDir(), strings.Join(r.o.Units(), " and "))
	}
	return r.j.Fail(RolledBack, "%s; the server runs %s again", cause, r.j.st.From)
}

func (r *run) systemctl(ctx context.Context, args ...string) error {
	_, err := r.o.System.Run(ctx, nil, "systemctl", args...)
	return err
}

func (r *run) refreshAndRestart(ctx context.Context) error {
	if r.o.Refresh != nil {
		if err := r.o.Refresh(ctx); err != nil {
			return fmt.Errorf("bringing the units and Bun in step with the new program: %w", err)
		}
	} else if _, err := r.o.System.Run(ctx, nil, r.o.Layout.Binary, "server", "refresh"); err != nil {
		return fmt.Errorf("bringing the units and Bun in step with the new program: %w", err)
	}
	return r.restart(ctx)
}

func (r *run) restart(ctx context.Context) error {
	units := r.o.Units()
	r.j.Logf("info", "restarting %s", strings.Join(units, ", "))
	for _, u := range units {
		if err := r.systemctl(ctx, "restart", u); err != nil {
			return fmt.Errorf("restarting %s: %w", u, err)
		}
	}
	return nil
}

func (r *run) waitHealthy(ctx context.Context, version string) error {
	ctx, cancel := context.WithTimeout(ctx, r.o.HealthTimeout)
	defer cancel()
	var last error
	for {
		if last = r.o.Healthy(ctx, version); last == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("the server did not run %s and link to the hub within %v: %v", version, r.o.HealthTimeout, last)
		case <-time.After(r.o.HealthEvery):
		}
	}
}

// rollback puts the program, the configuration file and the units back, and restarts.
func (r *run) rollback(ctx context.Context) error {
	l := r.o.Layout
	if err := CopyFile(l.Previous, l.Binary+".rollback", 0o755); err != nil {
		return err
	}
	if err := os.Rename(l.Binary+".rollback", l.Binary); err != nil {
		return err
	}
	dir := l.BeforeDir()
	if err := CopyFile(filepath.Join(dir, filepath.Base(l.ServerFile)), l.ServerFile, 0o644); err != nil {
		return err
	}
	for _, u := range r.o.UnitFiles {
		src := filepath.Join(dir, u)
		if _, err := os.Stat(src); err != nil {
			// The unit did not exist before: the new program made it.
			if errors.Is(err, os.ErrNotExist) {
				_ = os.Remove(filepath.Join(l.UnitDir, u))
				continue
			}
			return err
		}
		if err := CopyFile(src, filepath.Join(l.UnitDir, u), 0o644); err != nil {
			return err
		}
	}
	if err := r.systemctl(ctx, "daemon-reload"); err != nil {
		return err
	}
	if r.o.Restore != nil {
		if err := r.o.Restore(ctx, r.j); err != nil {
			return err
		}
	}
	if err := r.restart(ctx); err != nil {
		return err
	}
	return r.waitHealthy(ctx, r.j.st.From)
}

// CopyFile copies a file with a mode, atomically in its directory.
func CopyFile(from, to string, mode os.FileMode) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	tmp := to + ".tmp"
	dst, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		os.Remove(tmp)
		return err
	}
	if err := dst.Chmod(mode); err != nil {
		dst.Close()
		os.Remove(tmp)
		return err
	}
	if err := dst.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, to)
}
