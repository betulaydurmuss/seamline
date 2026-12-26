package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// place makes a directory with files and goes there.
func place(t *testing.T, files map[string]string) {
	t.Helper()
	t.Chdir(t.TempDir())
	for name, s := range files {
		if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func holds(t *testing.T, name, want string) {
	t.Helper()
	if got, err := os.ReadFile(name); err != nil || string(got) != want {
		t.Errorf("%s: %q %v, want %q", name, got, err, want)
	}
}

var size = map[string]string{"base": "a\nw = 1\nh = 1\n", "ours": "a\nw = 2\nh = 1\n", "theirs": "a\nw = 1\nh = 2\n", "bin": "\x00"}

func TestMergeCommand(t *testing.T) {
	place(t, size)
	try(t, []use{
		{"merge ours base theirs", 1, "<<<<<<< ours\nw = 2\nh = 1\n||||||| base\n"},
		{"merge ours base theirs -style merge -names a,b,c", 1, "=======\nw = 1\nh = 2\n>>>>>>> c\n"},
		{"merge ours base theirs -auto likely -format markdown", 0, "| 2 | SL112 |"},
		{"merge ours base theirs -favor union -q", 0, "w = 2\nh = 1\nw = 1\nh = 2\n"},
		{"merge ours base theirs -auto likely -q -o out", 0, ""},
		{"merge ours base theirs -favor x", 1, "not ours, theirs or union"},
		{"merge ours base", 1, "give three files"},
		{"merge ours base bin", 1, "bin: the file is not text"},
		{"merge ours base none", 1, "none"},
		{"merge ours base theirs -names a,b", 2, "there have to be three"},
		{"merge -auto ask", 2, "not none, sure or likely"},
	})
	holds(t, "out", "a\nw = 2\nh = 2\n")
}

func TestFixCommand(t *testing.T) {
	place(t, map[string]string{
		"a":   "<<<<<<< o\nw = 2\nh = 1\n||||||| b\nw = 1\nh = 1\n=======\nw = 1\nh = 2\n>>>>>>> t\nx\n<<<<<<< o\n1\n=======\n2\n>>>>>>> t\n",
		"bad": "<<<<<<< o\n",
	})
	try(t, []use{
		{"fix a", 1, "w = 2\nh = 2\nx\n<<<<<<< o\n1\n=======\n2\n>>>>>>> t\n"},
		{"fix a -w -auto none", 1, "Conflicts left: 2"},
		{"fix bad", 1, "bad: line 1: this conflict is never closed"},
		{"fix", 1, "a file with conflicts"},
	})
	if data, _ := os.ReadFile("a"); !strings.HasPrefix(string(data), "<<<<<<< o\nw = 2\n") {
		t.Errorf("%q", data)
	}
	try(t, []use{{"fix a -w", 1, "SL112"}})
	if data, _ := os.ReadFile("a"); !strings.HasPrefix(string(data), "w = 2\nh = 2\n") {
		t.Errorf("%q", data)
	}
}

func TestDriverCommand(t *testing.T) {
	place(t, size)
	try(t, []use{{"driver -name dir/f -auto likely ours base theirs", 0, "seamline: dir/f:2: SL112 The changes"}})
	holds(t, "ours", "a\nw = 2\nh = 2\n")
	try(t, []use{{"driver ours base", 1, "give three files"}, {"setup", 0, "merge.seamline.driver"}})
}

// TestGit lets git call the driver as setup says.
func TestGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("there is no git")
	}
	source, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	place(t, map[string]string{"f.txt": "a\nw = 1\nb\n", ".gitattributes": "* merge=seamline\n"})
	exe := filepath.ToSlash(filepath.Join(t.TempDir(), "seamline.exe"))
	if out, err := exec.Command("go", "build", "-C", source, "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	_, driver, _ := strings.Cut(setup, `merge.seamline.driver "seamline`)
	driver, _, _ = strings.Cut(driver, `"`)
	git := func(args ...string) string {
		t.Helper()
		args = append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "core.autocrlf=false"}, args...)
		out, err := exec.Command("git", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
		return string(out)
	}
	write := func(s string) {
		if err := os.WriteFile("f.txt", []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	git("config", "merge.seamline.driver", "'"+exe+"'"+driver)
	git("add", ".")
	git("commit", "-qm", "base")
	git("checkout", "-qb", "topic")
	write("a\nw = 2  \nb\n")
	git("commit", "-qam", "topic")
	git("checkout", "-q", "main")
	write("a\nw = 2\nb\n")
	git("commit", "-qam", "main")
	if out := git("merge", "-q", "--no-edit", "topic"); !strings.Contains(out, "seamline: f.txt:2: SL101") {
		t.Error(out)
	}
	holds(t, "f.txt", "a\nw = 2\nb\n")
}

func TestDiffCommand(t *testing.T) {
	place(t, size)
	try(t, []use{
		{"diff base ours", 1, "--- base\n+++ ours\n@@ -1,3 +1,3 @@\n a\n-w = 1\n+w = 2\n h = 1\n"},
		{"diff base base", 0, ""},
		{"diff base ours -format side -columns 60", 1, "|     2 w = 2"},
		{"diff base ours -space x", 1, "space"},
		{"diff base ours -algorithm x", 2, "algorithm"},
		{"diff base", 1, "give two files"},
	})
}

func TestCheckCommand(t *testing.T) {
	place(t, map[string]string{"base": "f {\n}\n", "ours": "f {\n1\n}\n", "theirs": "f {\n2\n}\n", "good": "f {\n1\n2\n}\n", "bad": "f {\n1\n2\n"})
	try(t, []use{
		{"check ours base theirs good", 0, "Nothing to say"},
		{"check ours base theirs bad", 1, "SL302"},
		{"check ours base theirs", 1, "give four files"},
	})
}

func TestTreeCommand(t *testing.T) {
	files := map[string]string{"b/same": "1\n", "o/same": "1\n", "t/same": "1\n", "t/new/x": "1\n"}
	for from, to := range map[string]string{"base": "b/size", "ours": "o/size", "theirs": "t/size"} {
		files[to] = size[from]
	}
	place(t, files)
	try(t, []use{
		{"tree o b t", 1, "conflict  size"},
		{"tree o b t -auto likely -out all", 0, "settled by rules"},
		{"tree o b t -auto likely -out all", 1, "not empty"},
		{"tree o b none", 1, "none"},
		{"tree o b", 1, "three directories"},
	})
	holds(t, "all/size", "a\nw = 2\nh = 2\n")
	holds(t, "all/new/x", "1\n")
}

func TestRulesCommand(t *testing.T) {
	try(t, []use{{"rules", 0, "SL101  sure"}, {"rules -format json", 0, `"id": "SL306"`}, {"rules x", 1, "no arguments"}})
}

func TestOpenSession(t *testing.T) {
	place(t, map[string]string{"base": size["base"], "ours": size["ours"], "theirs": size["theirs"], "marked": "<<<<<<< HEAD\na\n=======\nb\n>>>>>>> topic\n", "d/x": "1\n"})
	for _, c := range []struct{ args, out, want string }{
		{"", "", "tailor shop"},
		{"marked", "", "marked"},
		{"ours base theirs", "out", "ours"},
		{"d d d", "", "d"},
		{"base", "", "! has no conflicts"},
		{"d d d", "out", "! three files"},
		{"marked", "out", "! three files"},
		{"ours base", "", "! give one file"},
	} {
		s, err := openSession(strings.Fields(c.args), "", c.out, "")
		if want, bad := strings.CutPrefix(c.want, "! "); bad {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%+v: %v", c, err)
			}
		} else if err != nil || s.Title != c.want {
			t.Errorf("%+v: %v", c, err)
		}
	}
	s, _ := openSession([]string{"marked"}, "", "", "")
	if s.Names.Ours != "HEAD" || s.Names.Theirs != "topic" || s.Names.Base != "base" {
		t.Error(s.Names)
	}
}
