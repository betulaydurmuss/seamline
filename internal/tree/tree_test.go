package tree

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// files reads "path=content;path=content"; | parts the lines.
func files(s string) Files {
	out := Files{}
	for _, f := range strings.Split(s, ";") {
		if p, c, ok := strings.Cut(f, "="); ok {
			out[p] = File{Data: []byte(strings.ReplaceAll(c, "|", "\n"))}
		}
	}
	return out
}

// becomes merges directories; each item is written as "path status note".
func becomes(t *testing.T, base, ours, theirs string, want ...string) []Item {
	t.Helper()
	items := Merge(files(base), files(ours), files(theirs), "")
	var got []string
	for _, i := range items {
		got = append(got, fmt.Sprintf("%s %s %s", i.Path, i.Status, i.Note))
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s:\n%s\nwant\n%s", base, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	return items
}

func TestContent(t *testing.T) {
	becomes(t, "a=1;b=1;c=1;d=1;e=1|2|3|;f=1", "a=1;b=2;c=1;d=2;e=0|2|3|;f=2", "a=1;b=1;c=2;d=2;e=1|2|4|;f=3",
		"a same not changed",
		"b ours changed by ours",
		"c theirs changed by theirs",
		"d both changed by both sides in the same way",
		"e merged changed by both sides at different places",
		"f conflict changed by both sides at the same places")
	items := becomes(t, "a=\x00", "a=\x001", "a=\x002", "a conflict changed by both sides, and it is not text")
	if v := items[0].Versions; v == nil || string(v.Theirs.Data) != "\x002" {
		t.Error("the versions to choose from")
	}
}

func TestAddedAndRemoved(t *testing.T) {
	becomes(t, "a=1;b=1;c=1;d=1;e=1", "b=1;d=2;n=1;s=1;x=1", "a=1;c=2;m=1;s=1;x=2",
		"a ours removed by ours",
		"b theirs removed by theirs",
		"c conflict removed by ours, changed by theirs",
		"d conflict removed by theirs, changed by ours",
		"e both removed by both sides",
		"m theirs added by theirs",
		"n ours added by ours",
		"s both added by both sides",
		"x conflict added by both sides with different content")
}

func TestRenames(t *testing.T) {
	long := "one|two|three|four|five|"
	items := becomes(t, "a="+long, "dir/a="+long, "a="+long+"six|", "dir/a theirs changed by theirs, renamed by ours")
	if items[0].From != "a" || !strings.HasSuffix(string(items[0].File.Data), "six\n") {
		t.Errorf("%+v", items[0])
	}
	becomes(t, "a="+long, "b="+long, "c="+long, "b conflict renamed to b by ours and to c by theirs")
	becomes(t, "a="+long, "b="+long, "b="+long, "b both renamed by both sides")
	becomes(t, "a="+long, "a="+long, "b="+long, "b theirs renamed by theirs")
	becomes(t, "a="+long, "b="+long+"x|", "", "b conflict removed by theirs, renamed by ours")
	if r := Renames(files("a=1|2|3|;x/n="+long), files("b=1|8|9|;c="+long+";y/n="+long)); len(r) != 1 || r["x/n"] != "y/n" {
		t.Error(r)
	}
}

func TestClashes(t *testing.T) {
	long := "one|two|three|four|five|"
	becomes(t, "", "a=1", "a/b=1", "a~ conflict added by ours; the result has a directory of this name as well", "a/b theirs added by theirs")
	becomes(t, "a="+long, "x="+long, "a="+long+";x=other", "x ours renamed by ours", "x~ conflict added by theirs; the result has another file of this name as well")
}

func TestDisk(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	if err := Write(dir, files("a=1;d/e/f=2|")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "x"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Read(dir)
	if err != nil || len(got) != 2 || string(got["d/e/f"].Data) != "2\n" {
		t.Error(got, err)
	}
	if err := Write(dir, nil); err == nil || !strings.Contains(err.Error(), "not empty") {
		t.Error(err)
	}
	if _, err := Read(filepath.Join(dir, "none")); err == nil {
		t.Error("read a directory that is not there")
	}
}
