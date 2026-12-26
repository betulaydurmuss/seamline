package report

import (
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/text"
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
