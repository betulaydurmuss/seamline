package check

import (
	"fmt"
	"strings"
	"testing"

	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/text"
)

// finds checks the result of a merge; without one it is what comes out by
// itself.
func finds(t *testing.T, name, base, ours, theirs, result string, want ...string) {
	t.Helper()
	m := merge.Three(text.Of(base), text.Of(ours), text.Of(theirs), "")
	out := text.Of(result)
	if result == "" {
		var open int
		if out, open = m.Write(merge.Format{}, nil); open > 0 {
			t.Fatalf("%q has conflicts", out.String())
		}
	}
	var got []string
	for _, f := range Run(name, m, out) {
		got = append(got, fmt.Sprintf("%s %d %s", f.Rule, f.Line, f.Text))
	}
	if len(got) != len(want) {
		t.Fatalf("%q, want %q in\n%s", got, want, out.String())
	}
	for i := range got {
		if !strings.HasPrefix(got[i], want[i]) {
			t.Errorf("%q, want %q", got[i], want[i])
		}
	}
}

func TestNotes(t *testing.T) {
	for i, n := range Notes() {
		if n.ID != fmt.Sprintf("SL3%02d", i+1) || n.Title == "" || n.Why == "" {
			t.Errorf("%+v", n)
		}
	}
	finds(t, "x", "a\nb\nc\n", "a\nb2\nc\n", "a\nb\nc\nd\n", "")
}

func TestMarkers(t *testing.T) {
	finds(t, "x", "a\n", "b\n", "c\n", "<<<<<<< o\nb\n=======\nc\n>>>>>>> t\n", "SL301 1", "SL301 5")
	finds(t, "x", "<<<<<<< o\n", "<<<<<<< o\n", "<<<<<<< o\nb\n", "")
}

func TestBrackets(t *testing.T) {
	finds(t, "x", "f {\n}\n", "f {\n  a\n}\n", "f {\n  b\n}\n", "f {\n  a\n  b\n", "SL302 1 { opens")
	finds(t, "x", "f(\n)\n", "f(\n)\n", "f(\na)\n", "f(\na)\n)\n", "SL302 3 ) closes")
	finds(t, "x", "f(\n", "f(\n", "f(\na\n", "")
}

func TestTwice(t *testing.T) {
	add := "func helper(name string) {}\n"
	finds(t, "x", "1\n2\n3\n4\n", add+"1\n2\n3\n4\n", "1\n2\n3\n4\n"+add, "", "SL303 6 this line")
	finds(t, "x", "1\n2\n3\n4\n", "ok\n1\n2\n3\n4\n", "1\n2\n3\n4\nok\n", "")
}

func TestGone(t *testing.T) {
	finds(t, "x", "run(count)\n1\n2\n3\n", "run(total)\n1\n2\n3\n", "run(count)\n1\n2\n3\nprint(count)\n", "", "SL304 5 theirs uses count here, which ours took out")
	finds(t, "x", "run(count)\n1\n2\n3\n", "run(count)\n1\n2\n3\nprint(count)\n", "run()\n1\n2\n3\n", "", "SL304 5 ours uses count")
}

func TestBroken(t *testing.T) {
	finds(t, "a.json", "{\n\"a\": 1\n}\n", "{\n\"a\": 1,\n\"b\": 1\n}\n", "{\n\"a\": 1,\n\"c\": 1\n}\n", "{\n\"a\": 1,\n\"b\": 1\n\"c\": 1\n}\n", "SL305 4 both sides can be read")
	finds(t, "a.go", "package a\n", "package a\nvar x = 1\n", "package a\nvar y = 1\n", "package a\nvar x = \nvar y = 1\n", "SL305 3")
	finds(t, "a.json", "{\n", "{\n", "{\n1\n", "")
}

func TestKeys(t *testing.T) {
	finds(t, "a.json", "{\"o\": {\n\"a\": 1,\n\"b\": [1, {\"a\": 2}],\n\"c\": 3\n}}\n", "{\"o\": {\n\"x\": 0,\n\"a\": 1,\n\"b\": [1, {\"a\": 2}],\n\"c\": 3\n}}\n", "{\"o\": {\n\"a\": 1,\n\"b\": [1, {\"a\": 2}],\n\"x\": 5,\n\"c\": 3\n}}\n", "", "SL306 5 the key o.x is here twice")
}
