package main

import (
	"os"
	"path/filepath"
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
