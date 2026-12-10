package packages

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
)

// A package pinned at a branch, as an unreleased package is, installs from
// its pinned commit and holds: setup asks the remote for no tag.
func TestBranchPinInstallsByCommit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	repo := t.TempDir()
	gitIn := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	gitIn(repo, "init", "-q", "-b", "main")
	os.MkdirAll(filepath.Join(repo, "spec"), 0o755)
	os.WriteFile(filepath.Join(repo, "spec", "index.heron"), []byte("spec: package(version = \"0.5.0\") {}\n"), 0o644)
	gitIn(repo, "add", "-A")
	gitIn(repo, "commit", "-qm", "spec")
	commit := gitIn(repo, "rev-parse", "HEAD")
	// A later commit on main, which the pin must not follow.
	os.WriteFile(filepath.Join(repo, "spec", "later.heron"), []byte("x: section {}\n"), 0o644)
	gitIn(repo, "add", "-A")
	gitIn(repo, "commit", "-qm", "later")

	root := t.TempDir()
	url := "file://" + repo
	name := "example.com/spec"
	lock := &Lock{Packages: map[string]Pin{name: {URL: url, Path: "spec", Ref: "main", Commit: commit}}}
	// The checksum of the pinned commit's folder.
	if _, err := fetch(context.Background(), root, name, lock.Packages[name], ExecGit); err != nil {
		t.Fatal(err)
	}
	sum, err := DirChecksum(installDir(root, name))
	if err != nil {
		t.Fatal(err)
	}
	p := lock.Packages[name]
	p.Checksum = sum
	lock.Packages[name] = p
	os.RemoveAll(filepath.Join(root, ".heron"))
	if err := os.WriteFile(filepath.Join(root, LockFile), []byte(lock.Format()), 0o644); err != nil {
		t.Fatal(err)
	}
	var calls []string
	git := func(ctx context.Context, dir string, args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(args, " "))
		return ExecGit(ctx, dir, args...)
	}
	installed, err := InstallFromLock(context.Background(), root, git)
	if err != nil || len(installed) != 1 {
		t.Fatalf("install: %v %v", installed, err)
	}
	if _, err := os.Stat(filepath.Join(installDir(root, name), "later.heron")); !os.IsNotExist(err) {
		t.Error("the install followed main past the pinned commit")
	}
	pinned, err := PinGitImports(context.Background(), root, []resolve.GitImport{{Name: name, URL: url, Path: "spec", Major: 0}}, false, git)
	if err != nil || len(pinned) != 0 {
		t.Fatalf("pin: %v %v", pinned, err)
	}
	for _, c := range calls {
		if strings.HasPrefix(c, "ls-remote") {
			t.Errorf("setup asked for tags: %s", c)
		}
	}
	after, _ := ReadLock(filepath.Join(root, LockFile))
	if got := after.Packages[name]; got.Ref != "main" || got.Commit != commit || got.Checksum != sum {
		t.Errorf("the pin moved: %+v", got)
	}
}

// The first release of a package pinned at a branch tags the commit the pin
// already has: setup --update moves the pin to the tag, though the commit
// stays the same.
func TestUpdateMovesBranchPinToTagAtSameCommit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	repo := t.TempDir()
	gitIn := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	gitIn(repo, "init", "-q", "-b", "main")
	os.MkdirAll(filepath.Join(repo, "spec"), 0o755)
	os.WriteFile(filepath.Join(repo, "spec", "index.heron"), []byte("spec: package(version = \"0.5.0\") {}\n"), 0o644)
	gitIn(repo, "add", "-A")
	gitIn(repo, "commit", "-qm", "spec")
	commit := gitIn(repo, "rev-parse", "HEAD")

	root := t.TempDir()
	url := "file://" + repo
	name := "example.com/spec"
	pin := Pin{URL: url, Path: "spec", Ref: "main", Commit: commit}
	if _, err := fetch(context.Background(), root, name, pin, ExecGit); err != nil {
		t.Fatal(err)
	}
	sum, err := DirChecksum(installDir(root, name))
	if err != nil {
		t.Fatal(err)
	}
	pin.Checksum = sum
	lock := &Lock{Packages: map[string]Pin{name: pin}}
	if err := os.WriteFile(filepath.Join(root, LockFile), []byte(lock.Format()), 0o644); err != nil {
		t.Fatal(err)
	}

	gitIn(repo, "tag", "-a", "spec/v0.5.0", "-m", "0.5.0")
	pinned, err := PinGitImports(context.Background(), root, []resolve.GitImport{{Name: name, URL: url, Path: "spec", Major: 0}}, true, ExecGit)
	if err != nil || len(pinned) != 1 {
		t.Fatalf("pin: %v %v", pinned, err)
	}
	after, _ := ReadLock(filepath.Join(root, LockFile))
	if got := after.Packages[name]; got.Ref != "spec/v0.5.0" || got.Commit != commit || got.Checksum != sum {
		t.Errorf("the pin is %+v, want spec/v0.5.0 at %s", got, commit)
	}
}

// A branch pin moves to the head of its branch, not to a repo-wide tag of
// an older release, when the folder has no tag of its own.
func TestUpdateMovesBranchPinToBranchHead(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	repo := t.TempDir()
	gitIn := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	gitIn(repo, "init", "-q", "-b", "main")
	// An old release of the whole repository, before the folder existed.
	os.WriteFile(filepath.Join(repo, "README"), []byte("old\n"), 0o644)
	gitIn(repo, "add", "-A")
	gitIn(repo, "commit", "-qm", "old")
	gitIn(repo, "tag", "-a", "v0.6.0", "-m", "0.6.0")
	os.MkdirAll(filepath.Join(repo, "spec"), 0o755)
	os.WriteFile(filepath.Join(repo, "spec", "index.heron"), []byte("spec: package(version = \"0.5.0\") {}\n"), 0o644)
	gitIn(repo, "add", "-A")
	gitIn(repo, "commit", "-qm", "spec")
	commitA := gitIn(repo, "rev-parse", "HEAD")

	root := t.TempDir()
	url := "file://" + repo
	name := "example.com/spec"
	pin := Pin{URL: url, Path: "spec", Ref: "main", Commit: commitA}
	if _, err := fetch(context.Background(), root, name, pin, ExecGit); err != nil {
		t.Fatal(err)
	}
	var err error
	if pin.Checksum, err = DirChecksum(installDir(root, name)); err != nil {
		t.Fatal(err)
	}
	lock := &Lock{Packages: map[string]Pin{name: pin}}
	if err := os.WriteFile(filepath.Join(root, LockFile), []byte(lock.Format()), 0o644); err != nil {
		t.Fatal(err)
	}

	os.WriteFile(filepath.Join(repo, "spec", "later.heron"), []byte("x: section {}\n"), 0o644)
	gitIn(repo, "add", "-A")
	gitIn(repo, "commit", "-qm", "later")
	commitB := gitIn(repo, "rev-parse", "HEAD")

	pinned, err := PinGitImports(context.Background(), root, []resolve.GitImport{{Name: name, URL: url, Path: "spec", Major: 0}}, true, ExecGit)
	if err != nil || len(pinned) != 1 {
		t.Fatalf("pin: %v %v", pinned, err)
	}
	after, _ := ReadLock(filepath.Join(root, LockFile))
	if got := after.Packages[name]; got.Ref != "main" || got.Commit != commitB {
		t.Errorf("the pin is %+v, want main at %s", got, commitB)
	}
	if _, err := os.Stat(filepath.Join(installDir(root, name), "later.heron")); err != nil {
		t.Error("the install didn't move to the branch head")
	}
}
