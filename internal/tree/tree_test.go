package tree

import (
	"fmt"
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
