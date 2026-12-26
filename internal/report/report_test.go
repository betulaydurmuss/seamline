package report

import (
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/betulaydurmuss/seamline/internal/check"
	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/resolve"
	"github.com/betulaydurmuss/seamline/internal/text"
	"github.com/betulaydurmuss/seamline/internal/tree"
)

// has writes a report and looks for texts in it.
func has(t *testing.T, format string, write func(w io.Writer, format string) error, want ...string) {
	t.Helper()
	var b strings.Builder
	if err := write(&b, format); err != nil {
		t.Fatal(err)
	}
	if format == JSON && !json.Valid([]byte(b.String())) {
		t.Errorf("not JSON: %s", b.String())
	}
	for _, s := range want {
		if !strings.Contains(b.String(), s) {
			t.Errorf("%s: no %q in\n%s", format, s, b.String())
		}
	}
}

func TestDiff(t *testing.T) {
	a, b := text.Of("1\n2\n3\n```\nx\n"), text.Of("1\n2\n3\n```\ny\nnew\n")
	c := &Comparison{From: "a", To: "b", A: a, B: b, Edits: diff.Lines(a.Lines, b.Lines, diff.Options{}), Context: 1, Width: 60}
	write := func(w io.Writer, f string) error { return Diff(w, f, c) }
	has(t, Patch, write, "--- a\n+++ b\n@@ -4,2 +4,3 @@\n ```\n-x\n+y\n+new\n")
	has(t, Beside, write, "... 3 equal lines\n", "    4 ```                          4 ```\n", "    5 x                      |     5 y\n", ">     6 new\n")
	has(t, Markdown, write, "## a to b", "2 lines added, 1 line removed", "\n````diff\n")
	has(t, JSON, write, `"added": 2`, `"moves": []`)
	if CheckDiffFormat(Beside) != nil || CheckDiffFormat(Table) == nil {
		t.Error("the formats of a comparison")
	}
}

func TestMerge(t *testing.T) {
	m := merge.Three(text.Of("w = 1\nh = 1\nc\nx\n"), text.Of("w = 2\nh = 1\nc\n"), text.Of("w = 1\nh = 2\nc\ny\n"), "")
	r := Tell("f", m, resolve.Solve(m, "f", resolve.Likely))
	write := func(w io.Writer, f string) error { return Merge(w, f, r) }
	has(t, Table, write, "Changed: conflict 2. Conflicts left: 1.", "1     SL112  The changes are beside each other", "Ours removed these lines")
	has(t, Markdown, write, "## f", "| 1 | SL112 |")
	has(t, JSON, write, `"open": 1`, `"level": "likely"`)
	r = Tell("f", m, nil)
	has(t, Table, write, "1     open   Both sides changed this  SL112 (likely)")
	same := merge.Three(text.Of("a"), text.Of("a"), text.Of("a"), "")
	r = Tell("g", same, nil)
	has(t, Table, write, "Changed: nothing.")
}

func TestCheck(t *testing.T) {
	list := []check.Finding{{Rule: "SL302", Line: 7, Text: "odd"}}
	write := func(w io.Writer, f string) error { return Check(w, f, list) }
	has(t, Table, write, "7     SL302  odd")
	has(t, JSON, write, `"line": 7`)
	list = nil
	has(t, Table, write, "Nothing to say")
}

func TestTree(t *testing.T) {
	items := []tree.Item{{Path: "a", Status: tree.Same}, {Path: "c", From: "b", Status: tree.Ours, Note: "renamed by ours"}}
	write := func(w io.Writer, f string) error { return Tree(w, f, items) }
	has(t, Table, write, "ours    b -> c  renamed by ours", "1 file did not change")
	has(t, JSON, write, `"from": "b"`)
}

func TestRules(t *testing.T) {
	has(t, Table, Rules, "SL101  sure", "SL301  check")
	has(t, Markdown, Rules, "| rule | level | title | why |")
	has(t, JSON, Rules, `"why"`)
}
