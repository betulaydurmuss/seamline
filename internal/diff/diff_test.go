package diff

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/betulaydurmuss/seamline/internal/text"
)

func lines(s string) []string { return strings.Split(s, "|") }

// apply makes the new text of the old one, and fails if the edits do not
// tell the truth.
func apply(t *testing.T, a, b []string, edits []Edit) {
	t.Helper()
	i, j := 0, 0
	for _, e := range append(slices.Clone(edits), Edit{len(a), len(a), len(b), len(b)}) {
		if e.A0-i != e.B0-j || e.A0 < i || e.A1 < e.A0 || e.B1 < e.B0 || !slices.Equal(a[i:e.A0], b[j:e.B0]) {
			t.Fatalf("%q %q: %v", a, b, edits)
		}
		i, j = e.A1, e.B1
	}
}

func noise(r *rand.Rand, size, kinds int) []string {
	out := make([]string, r.IntN(size))
	for i := range out {
		out[i] = string(rune('a' + r.IntN(kinds)))
	}
	return out
}

// common is the length of the longest list of lines both texts have.
func common(a, b []string) int {
	row := make([]int, len(b)+1)
	for _, x := range a {
		before := 0
		for j, y := range b {
			was := row[j+1]
			if x == y {
				row[j+1] = before + 1
			} else {
				row[j+1] = max(row[j+1], row[j])
			}
			before = was
		}
	}
	return row[len(b)]
}

func TestMyers(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 3000 {
		a, b := noise(r, 24, 5), noise(r, 24, 5)
		edits := Lines(a, b, Options{Algorithm: Myers})
		apply(t, a, b, edits)
		if added, removed := Count(edits); removed != len(a)-common(a, b) || added != len(b)-common(a, b) {
			t.Fatalf("%q %q: %v is not the shortest", a, b, edits)
		}
	}
	// So many changes that the search is cut short.
	a, b := make([]string, 6000), make([]string, 6000)
	for i := range a {
		a[i], b[i] = fmt.Sprint(r.IntN(3000)), fmt.Sprint(r.IntN(3000))
	}
	apply(t, a, b, Lines(a, b, Options{Algorithm: Myers}))
}

func TestAnchors(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range 2000 {
		a, b := noise(r, 30, 12), noise(r, 30, 12)
		apply(t, a, b, Lines(a, b, Options{Algorithm: Patience}))
		apply(t, a, b, Lines(a, b, Options{Algorithm: Histogram}))
	}
	// The braces are everywhere; the names are not.
	a := lines("f {|one|}|g {|two|}")
	b := lines("h {|new|}|g {|two|}|f {|one|}")
	for _, name := range []string{Patience, Histogram} {
		edits := Lines(a, b, Options{Algorithm: name})
		apply(t, a, b, edits)
		if len(edits) != 2 {
			t.Errorf("%s: %v", name, edits)
		}
	}
	if CheckAlgorithm("histogram") != nil || CheckAlgorithm("x") == nil {
		t.Error("names of algorithms")
	}
}

func TestSpace(t *testing.T) {
	a, b := lines("a b|\tc|d"), lines("a  b|c|d ")
	for space, want := range map[string]int{"": 3, SpaceEnd: 2, SpaceAmount: 1, SpaceAll: 0} {
		_, removed := Count(Lines(a, b, Options{Space: space}))
		if removed != want || CheckSpace(space) != nil {
			t.Errorf("%q: %d", space, removed)
		}
	}
	if CheckSpace("x") == nil {
		t.Error("took x")
	}
}

func TestSlide(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want Edit
	}{
		{"a() {|}||c() {|}", "a() {|}||b() {|}||c() {|}", Edit{3, 3, 3, 6}},
		{"a() {|}||b() {|}||c() {|}", "a() {|}||c() {|}", Edit{3, 6, 3, 3}},
		{"if x {|  a|}|z", "if x {|  a|}|if y {|  a|}|z", Edit{3, 3, 3, 6}},
		{"x|x", "x|x|x", Edit{0, 0, 0, 1}},
	} {
		if got := Lines(lines(c.a), lines(c.b), Options{}); len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: %v", c.b, got)
		}
	}
}

func TestLoosen(t *testing.T) {
	a, b := "a() {|  1|}||z", "a() {|  2|}||b() {|  3|}||z"
	if got := fmt.Sprint(Lines(lines(a), lines(b), Options{})); got != "[{1 2 1 2} {4 4 4 8}]" {
		t.Error(got)
	}
	if got := fmt.Sprint(Lines(lines(b), lines(a), Options{})); got != "[{1 2 1 2} {4 8 4 4}]" {
		t.Error(got)
	}
	if got := fmt.Sprint(Lines(lines("1|x"), lines("2|3|x"), Options{})); got != "[{0 1 0 2}]" {
		t.Error(got)
	}
}

func TestInside(t *testing.T) {
	write := func(ps []Part) string {
		var b strings.Builder
		for _, p := range ps {
			if p.Changed {
				b.WriteString("[" + p.Text + "]")
			} else {
				b.WriteString(p.Text)
			}
		}
		return b.String()
	}
	for _, c := range [][4]string{
		{"x := max(a, b)", "x := min(a, b, c)", "x := [max](a, b)", "x := [min](a, b[, c])"},
		{"", "a", "", "[a]"},
		{"v 1.4.0.", "v 1.5.0.", "v [1.4.0].", "v [1.5.0]."},
		{"alpha", "omega = 12", "[alpha]", "[omega = 12]"},
		{"é1  é2", "é1 é2", "é1[  ]é2", "é1[ ]é2"},
	} {
		old, now := Inside(c[0], c[1])
		if write(old) != c[2] || write(now) != c[3] {
			t.Errorf("%q: %s %s", c, write(old), write(now))
		}
	}
}

func TestPairs(t *testing.T) {
	a := lines("return first(a)|x = 1")
	b := lines("new|return first(b)|y|z|x = 2")
	if got := fmt.Sprint(Pairs(a, b)); got != "[[-1 0] [0 1] [-1 2] [-1 3] [1 4]]" {
		t.Error(got)
	}
	if got := fmt.Sprint(Pairs(lines("a|b"), lines("c"))); got != "[[0 0] [1 -1]]" {
		t.Error(got)
	}
	if n := len(Pairs(make([]string, 300), make([]string, 200))); n != 300 {
		t.Error(n)
	}
}

func TestMoves(t *testing.T) {
	block := "func total(prices []int) int {|  sum := 0|  return sum + len(prices)|}"
	a, b := lines("start|"+block+"|middle|end"), lines("start|middle|"+strings.ReplaceAll(block, "|", "|  ")+"|end")
	got := Moves(a, b, Lines(a, b, Options{}))
	if len(got) != 1 || got[0] != (Move{1, 5, 2, 6}) {
		t.Error(got)
	}
	a, b = lines("}|}|}|x"), lines("x|}|}|}")
	if got := Moves(a, b, Lines(a, b, Options{})); len(got) != 0 {
		t.Error("braces moved", got)
	}
}

func TestUnified(t *testing.T) {
	for _, c := range [][3]string{
		{"a\nb\nc\nd\n", "a\nb\nX\nd\n", "@@ -2,3 +2,3 @@\n b\n-c\n+X\n d\n"},
		{"", "a\n", "@@ -0,0 +1 @@\n+a\n"},
		{"a", "a\n", "@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+a\n"},
		{"a", "a\nb", "@@ -1 +1,2 @@\n-a\n\\ No newline at end of file\n+a\n+b\n\\ No newline at end of file\n"},
		{"a\nb", "a", "@@ -1,2 +1 @@\n-a\n-b\n\\ No newline at end of file\n+a\n\\ No newline at end of file\n"},
		{"a\nb\n", "a", "@@ -1,2 +1 @@\n-a\n-b\n+a\n\\ No newline at end of file\n"},
		{"a\n", "a\n", ""},
	} {
		a, b := text.Of(c[0]), text.Of(c[1])
		want := c[2]
		if want != "" {
			want = "--- old\n+++ new\n" + want
		}
		if got := Unified("old", "new", a, b, Lines(a.Lines, b.Lines, Options{}), 1); got != want {
			t.Errorf("%q: %s", c[:2], got)
		}
	}
	if hs := Hunks([]Edit{{5, 6, 5, 6}, {9, 9, 9, 10}, {20, 21, 21, 21}}, 30, 2); len(hs) != 2 || hs[0].Edit != (Edit{3, 11, 3, 12}) || hs[1].Edit != (Edit{18, 23, 19, 23}) {
		t.Error(hs)
	}
}

func FuzzLines(f *testing.F) {
	f.Add("a\nb\na", "b\na\nc\n\nb")
	f.Fuzz(func(t *testing.T, x, y string) {
		a, b := strings.Split(x, "\n"), strings.Split(y, "\n")
		for _, name := range Algorithms {
			apply(t, a, b, Lines(a, b, Options{Algorithm: name}))
		}
	})
}

func TestSide(t *testing.T) {
	a, b := lines("1|2|3|f(a)|5|6|7"), lines("1|2|3|f(b)|new|5|6|7")
	var got []string
	for _, r := range Side(a, b, Lines(a, b, Options{}), 1) {
		got = append(got, fmt.Sprintf("%d:%d:%d", r.A, r.B, r.Fold))
	}
	if s := strings.Join(got, " "); s != "0:0:2 3:3:0 4:4:0 0:5:0 5:6:0 0:0:2" {
		t.Error(s)
	}
	if rows := Side(a, a, nil, 3); len(rows) != 1 || rows[0].Fold != 7 {
		t.Error(rows)
	}
}
