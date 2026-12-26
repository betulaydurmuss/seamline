package repo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// sample makes a repository with two branches that do not fit.
func sample(t *testing.T) (dir string, run func(ok bool, args ...string)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("there is no git")
	}
	dir = t.TempDir()
	run = func(ok bool, args ...string) {
		t.Helper()
		args = append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "core.autocrlf=false"}, args...)
		if out, err := exec.Command("git", args...).CombinedOutput(); (err == nil) != ok {
			t.Fatalf("%v: %v %s", args, err, out)
		}
	}
	write := func(name, s string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run(true, "init", "-q", "-b", "main")
	write("a ü.txt", "1\n")
	write("gone.txt", "1\n")
	run(true, "add", ".")
	run(true, "commit", "-qm", "base")
	run(true, "checkout", "-qb", "topic")
	write("a ü.txt", "topic\n")
	write("gone.txt", "2\n")
	run(true, "commit", "-qam", "topic")
	run(true, "checkout", "-q", "main")
	write("a ü.txt", "main\n")
	run(true, "rm", "-q", "gone.txt")
	run(true, "commit", "-qam", "main")
	return dir, run
}

func TestMerge(t *testing.T) {
	dir, run := sample(t)
	r, err := Open(dir)
	if err != nil || len(r.Entries) != 0 || r.Doing != "" {
		t.Fatal(r, err)
	}
	run(false, "merge", "topic")
	r, err = Open(dir)
	if err != nil || len(r.Entries) != 2 || r.Doing != "merge" || r.Ours != "main" || r.Theirs != "topic" {
		t.Fatal(r, err)
	}
	if e := r.Entries[0]; e.Path != "a ü.txt" || string(e.Base) != "1\n" || string(e.Ours) != "main\n" || string(e.Theirs) != "topic\n" {
		t.Errorf("%+v", e)
	}
	if e := r.Entries[1]; e.Path != "gone.txt" || e.Ours != nil || string(e.Theirs) != "2\n" {
		t.Errorf("%+v", e)
	}
}

func TestRebase(t *testing.T) {
	dir, run := sample(t)
	run(true, "checkout", "-q", "topic")
	run(false, "rebase", "main")
	r, err := Open(dir)
	if err != nil || r.Doing != "rebase" || r.Theirs != "your commit" || string(r.Entries[0].Ours) != "main\n" {
		t.Error(r, err)
	}
}

func TestNoRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("there is no git")
	}
	t.Setenv("GIT_CEILING_DIRECTORIES", os.TempDir())
	if _, err := Open(t.TempDir()); err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Error(err)
	}
}
