package merge

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/betulaydurmuss/seamline/internal/text"
)

func three(base, ours, theirs string) *Merge {
	of := func(s string) text.Text { return text.Of(strings.ReplaceAll(s, "|", "\n")) }
	return Three(of(base), of(ours), of(theirs), "")
}

func kinds(m *Merge) string {
	var out []string
	for _, c := range m.Chunks {
		out = append(out, string(c.Kind))
	}
	return strings.Join(out, " ")
}

// whole fails if the chunks do not hold each line of each version once.
func whole(t *testing.T, m *Merge) {
	t.Helper()
	var at [3]int
	for _, c := range m.Chunks {
		for n, s := range []Span{c.Base, c.Ours, c.Theirs} {
			if s.From != at[n] || s.To < s.From {
				t.Fatalf("%+v", m)
			}
			at[n] = s.To
		}
		base, ours, theirs := m.Sides(c)
		likeOurs, likeTheirs := slices.Equal(base, ours), slices.Equal(base, theirs)
		if (c.Kind == Same || c.Kind == Theirs) && !likeOurs || (c.Kind == Same || c.Kind == Ours) && !likeTheirs {
			t.Fatalf("%v in %+v", c, m)
		}
	}
	if at != [3]int{len(m.Base.Lines), len(m.Ours.Lines), len(m.Theirs.Lines)} {
		t.Fatalf("%v in %+v", at, m)
	}
}

func TestThree(t *testing.T) {
	for _, c := range [][4]string{
		{"a|b|c|d|e|", "a|B|c|d|e|", "a|b|c|D|e|", "same ours same theirs same"},
		{"a|b|c|", "a|x|c|", "a|x|c|", "same both same"},
		{"a|b|c|", "a|x|c|", "a|y|c|", "same conflict same"},
		{"a|b|", "a|", "a|b|c|", "same conflict"},
		{"a|b|c|d|", "a|B|c|d|", "a|b|C|d|", "same conflict same"},
		{"", "a|", "", "ours"},
		{"a|", "a|", "", "theirs"},
		{"", "", "", ""},
	} {
		m := three(c[0], c[1], c[2])
		whole(t, m)
		if got := kinds(m); got != c[3] {
			t.Errorf("%q: %s", c, got)
		}
	}
}

func TestLaws(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	noise := func() text.Text {
		var b strings.Builder
		for range r.IntN(14) {
			b.WriteString(string(rune('a'+r.IntN(5))) + "\n")
		}
		return text.Of(b.String())
	}
	swap := map[Kind]Kind{Ours: Theirs, Theirs: Ours, Same: Same, Both: Both, Conflict: Conflict}
	for range 3000 {
		a, b, c := noise(), noise(), noise()
		m := Three(a, b, c, "")
		whole(t, m)
		for n, k := range Three(a, c, b, "").Chunks {
			if swap[k.Kind] != m.Chunks[n].Kind || k.Ours != m.Chunks[n].Theirs {
				t.Fatalf("%q %q %q is not the same the other way round", a.Lines, b.Lines, c.Lines)
			}
		}
		for _, m := range []*Merge{Three(a, b, a, ""), Three(a, a, b, ""), Three(a, b, b, "")} {
			if got, open := m.Write(Format{}, nil); open != 0 || got.String() != b.String() {
				t.Fatalf("%q %q: %q", a.Lines, b.Lines, got.Lines)
			}
		}
	}
}

func TestWrite(t *testing.T) {
	base, ours, theirs := "1|2|3|4|5|", "1|x|same|o|5|", "1|x|same|t|5|"
	names := Format{Base: "base", Ours: "ours", Theirs: "theirs"}
	for style, want := range map[string]string{
		Plain:  "1|x|same|<<<<<<< ours|o|=======|t|>>>>>>> theirs|5|",
		Diff3:  "1|<<<<<<< ours|x|same|o|^ base|2|3|4|=======|x|same|t|>>>>>>> theirs|5|",
		ZDiff3: "1|x|same|<<<<<<< ours|o|^ base|2|3|4|=======|t|>>>>>>> theirs|5|",
	} {
		names.Style = style
		got, open := three(base, ours, theirs).Write(names, nil)
		if want = strings.ReplaceAll(strings.ReplaceAll(want, "|", "\n"), "^", "|||||||"); got.String() != want || open != 1 || CheckStyle(style) != nil {
			t.Errorf("%s: %q", style, got.Lines)
		}
	}
	if CheckStyle("x") == nil {
		t.Error("took x")
	}
	got, open := three("a|b", "a|c", "a|d").Write(Format{Style: Diff3, Width: 3}, nil)
	if got.String() != "a\n<<<\nc\n|||\nb\n===\nd\n>>>\n" || open != 1 {
		t.Errorf("%q", got.String())
	}
	got, open = three("a|b", "a|c", "a|d").Write(Format{}, func(n int, c Chunk) ([]string, bool) { return []string{"e"}, n == 1 })
	if got.String() != "a\ne" || open != 0 {
		t.Errorf("%q", got.String())
	}
}

func TestNear(t *testing.T) {
	write := func(between string) int {
		_, open := three("a|"+between+"|b|", "o|"+between+"|o|", "t|"+between+"|t|").Write(Format{}, nil)
		return open
	}
	if write("1|2|3") != 1 || write("1|2|3|4") != 2 || write("}||}||}") != 1 {
		t.Error("conflicts beside each other")
	}
}

func TestParse(t *testing.T) {
	for _, style := range Styles {
		m := three("1|2|3|4|5|6|7|8", "1|o|3|4|5|6|7|O", "1|t|3|4|5|6|7|T")
		f := Format{Style: style, Base: "base", Ours: "HEAD", Theirs: "topic/x"}
		file, _ := m.Write(f, nil)
		back, names, err := Parse(file, 0)
		if err != nil {
			t.Fatal(err)
		}
		whole(t, &Merge{Base: back.Base, Ours: back.Ours, Theirs: back.Theirs, Chunks: back.Chunks})
		if names.Ours != "HEAD" || names.Theirs != "topic/x" || (names.Base == "base") == (style == Plain) || len(back.Conflicts()) != 2 {
			t.Errorf("%s: %+v %+v", style, names, back.Chunks)
		}
		if !slices.Equal(back.Ours.Lines, m.Ours.Lines) || !slices.Equal(back.Theirs.Lines, m.Theirs.Lines) || style != Plain && !slices.Equal(back.Base.Lines, m.Base.Lines) {
			t.Errorf("%s: %+v", style, back)
		}
		if again, _ := back.Write(f, nil); again.String() != file.String() {
			t.Errorf("%s: %q", style, again.String())
		}
	}
	nested := "<<<<<<< o\na\n||||||| b\n<<<<<<<<< x\n1\n=========\n2\n>>>>>>>>> y\n=======\nc\n>>>>>>> t\n"
	if m, _, err := Parse(text.Of(nested), 0); err != nil || len(m.Base.Lines) != 5 {
		t.Error("a conflict in the base", err)
	}
}

func TestParseMistakes(t *testing.T) {
	for src, want := range map[string]string{
		"a\n<<<<<<< x\nb\n":                      "line 2: this conflict is never closed",
		"<<<<<<< x\n<<<<<<< y\n":                 "line 2: a conflict starts inside of the one of line 1",
		"<<<<<<< x\na\n>>>>>>> y\n":              "line 1: this conflict has no line of =======",
		"<<<<<<< x\n=======\n<<<<<<< z\n=======": "never closed",
	} {
		if _, _, err := Parse(text.Of(src), 0); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", src, err)
		}
	}
	m, _, err := Parse(text.Of("Title\n=======\n>>>>>>>> quote\n"), 0)
	if err != nil || len(m.Conflicts()) != 0 || !Marked("<<<<<<< x") || Marked("<<<<<<<< x") || Marked("=======") {
		t.Error("lines that are no markers", err)
	}
}

func FuzzMerge(f *testing.F) {
	f.Add("a\nb\nc", "a\nx\nc", "a\ny\nc\nd")
	f.Fuzz(func(t *testing.T, a, b, c string) {
		m := Three(text.Of(a), text.Of(b), text.Of(c), "")
		whole(t, m)
		for _, style := range Styles {
			file, _ := m.Write(Format{Style: style}, nil)
			_, _, _ = Parse(file, 0)
		}
	})
}
