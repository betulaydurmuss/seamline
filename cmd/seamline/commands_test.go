package main

import (
	"os"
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
