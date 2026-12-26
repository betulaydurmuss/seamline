package resolve

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/text"
)

func three(base, ours, theirs string) *merge.Merge {
	return merge.Three(text.Of(base), text.Of(ours), text.Of(theirs), "")
}

// settle returns the first answer to the only conflict of a file; | parts
// the lines.
func settle(t *testing.T, name, base, ours, theirs string) (rule, result string) {
	t.Helper()
	of := func(s string) string { return strings.ReplaceAll(s, "|", "\n") }
	m := three(of(base), of(ours), of(theirs))
	at := m.Conflicts()
	if len(at) != 1 {
		t.Fatalf("%q %q %q: %d conflicts", base, ours, theirs, len(at))
	}
	as := Offers(Of(m, at[0], name))
	if len(as) == 0 {
		return "", ""
	}
	return as[0].Rule, strings.Join(as[0].Lines, "|")
}

// not fails if a rule has an answer.
func not(t *testing.T, rule, base, ours, theirs string) {
	t.Helper()
	if got, lines := settle(t, "", base, ours, theirs); got == rule {
		t.Errorf("%q %q %q: %s says %q", base, ours, theirs, got, lines)
	}
}

func TestExamples(t *testing.T) {
	ids := regexp.MustCompile(`^SL1\d\d$`)
	for _, r := range Rules() {
		x := r.Example
		m := three(x.Base, x.Ours, x.Theirs)
		got := Solve(m, "", Ask)
		out, open := m.Write(merge.Format{}, Decide(got))
		if open != 0 || out.String() != x.Result {
			t.Errorf("%s: %q, %d open", r.ID, out.String(), open)
		}
		for _, a := range got {
			if a.Rule != r.ID {
				t.Errorf("%s: %s was first", r.ID, a.Rule)
			}
		}
		if len(Solve(m, "", r.Level-1)) != 0 {
			t.Errorf("%s: went further than allowed", r.ID)
		}
		if !ids.MatchString(r.ID) || r.Why == "" || r.Title == "" {
			t.Errorf("%+v", r)
		}
	}
}

func TestLevels(t *testing.T) {
	for s, want := range map[string]Level{"none": Never, "sure": Sure, "likely": Likely} {
		if l, err := ParseLevel(s); err != nil || l != want || l.String() != s {
			t.Error(s, l, err)
		}
	}
	if _, err := ParseLevel("ask"); err == nil {
		t.Error("took ask")
	}
	m, _, err := merge.Parse(text.Of("<<<<<<< o\na\n=======\nb\n>>>>>>> t\n"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if as := Offers(Of(m, 0, "")); len(as) != 1 || as[0].Rule != "SL123" {
		t.Error("without a base", as)
	}
}

func TestSpace(t *testing.T) {
	if r, s := settle(t, "", "\ta|\t\tb", "a|\tb", "\ta|\tnew|\t\tb2"); r != "SL103" || s != "a|new|\tb2" {
		t.Error(r, s)
	}
	not(t, "SL103", "a|b", " a|  b", "a|c")
	not(t, "SL103", "  a|  b", "a|b", "  a| c")
}

func TestLonger(t *testing.T) {
	if r, s := settle(t, "", "x", "a|b", "b"); r != "SL111" || s != "a|b" {
		t.Error(r, s)
	}
	not(t, "SL111", "x", "a|b", "")
	not(t, "SL111", "x", "a|}", "}")
}

func TestBeside(t *testing.T) {
	if r, s := settle(t, "", "a|b", "a|new|b", "A|b"); r != "SL112" || s != "A|new" {
		t.Error(r, s)
	}
	not(t, "SL112", "a|b", "a|x|b", "a|y|b")
	not(t, "SL112", "a|b|c", "a|x|y", "a|z|c")
}

func TestRename(t *testing.T) {
	if r, s := settle(t, "", "f(old, old)", "f(new, new)", "f(old, old, 1)"); r != "SL113" || s != "f(new, new, 1)" {
		t.Error(r, s)
	}
	if r, s := settle(t, "", "f(old)|x|y|old", "f(new)|x|y|new", "f(old, old)|x|y|old"); r != "SL113" || s != "f(new, new)" {
		t.Error(r, s)
	}
	not(t, "SL113", "f(old, old)|x|old", "f(new, new)|x|old", "f(old, old, 1)|x|old") // it is still used
	not(t, "SL113", "on(true)", "on(false)", "on(true, true)")
	not(t, "SL113", "a + a", "b + c", "a + a + a")
}

func TestWords(t *testing.T) {
	if r, s := settle(t, "", "f(a, b, c)|g", "f(x, b, c)|h", "f(a, b, y)|g"); r != "SL114" || s != "f(x, b, y)|h" {
		t.Error(r, s)
	}
	not(t, "SL114", "f(a, b)", "f(x, b)", "f(y, b)")
	not(t, "SL114", "a b", "c d e f g b", "a h i j k l")
}

func TestLists(t *testing.T) {
	for _, c := range []struct{ name, base, ours, theirs, rule, want string }{
		{"", "\t\"a/b\"", "\t\"a/b\"|\t\"a/d\"", "\t\"a/b\"|\tx \"a/c\"", "SL121", "\t\"a/d\"|\tx \"a/c\""},
		{"", "- b", "- b|- z", "- b|- a", "SL122", "- z|- a"},
		{"", "", "- b", "- a", "SL122", "- b|- a"},
		{"sub/.gitignore", "/bin", "/bin|/out", "/bin|/dist", "SL122", "/dist|/out"},
	} {
		if r, s := settle(t, c.name, c.base, c.ours, c.theirs); r != c.rule || s != c.want {
			t.Errorf("%+v: %s %q", c, r, s)
		}
	}
	not(t, "SL122", "", "a: 1,", "a: 2,")
	not(t, "SL122", "a: 1,", "a: 2,|b: 1,", "c: 1,")
	not(t, "SL122", "/bin", "/bin|/out", "/bin|/dist")
}

func TestVersions(t *testing.T) {
	if r, s := settle(t, "", "v1.9", "v1.10", "v1.9.1"); r != "SL131" || s != "v1.10" {
		t.Error(r, s)
	}
	if r, s := settle(t, "", "v1.9|two", "v1.10|two", "v1.9.1|three"); r != "SL131" || s != "v1.10|three" {
		t.Error(r, s)
	}
	not(t, "SL131", "v1.9", "v1.8", "v1.10")
	not(t, "SL131", "a 1.0", "a 1.1", "b 1.2")
	if order("1.2", "1.2.0") != 0 || order("2.0", "10.0") >= 0 {
		t.Error("the order of versions")
	}
}

func TestHints(t *testing.T) {
	hints := func(name, base, ours, theirs string) []string {
		m := three(base, ours, theirs)
		var out []string
		for _, n := range m.Conflicts() {
			for _, h := range Hints(Of(m, n, name)) {
				out = append(out, h.Rule+" "+h.Text)
			}
		}
		return out
	}
	block := "first line\nsecond line\n"
	got := hints("", "a\n"+block+"b\nc\nd\n", "a\nb\nc\nd\n"+block, "a\nfirst line\nsecond row\nb\nc\nd\n")
	if len(got) == 0 || !strings.HasPrefix(got[0], "SL202 Ours moved these lines to line 5.") {
		t.Error(got)
	}
	if got := hints("go.sum", "a\n", "", "b\n"); len(got) != 2 || !strings.HasPrefix(got[0], "SL201") || !strings.HasPrefix(got[1], "SL203 Ours removed") {
		t.Error(got)
	}
	if got := hints("", "a\n", "b\n", ""); !slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "SL203 Theirs removed") }) {
		t.Error(got)
	}
}
