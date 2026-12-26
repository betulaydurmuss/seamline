package session

import (
	"errors"
	"strings"
	"testing"

	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/resolve"
	"github.com/betulaydurmuss/seamline/internal/text"
	"github.com/betulaydurmuss/seamline/internal/tree"
)

func file(path, base, ours, theirs string) *File {
	return &File{Path: path, Merge: merge.Three(text.Of(base), text.Of(ours), text.Of(theirs), "")}
}

// start has one conflict in chunk 1 and a change of theirs in chunk 3 of
// a.txt, and a file that is no text.
func start() *Session {
	return New("test", Names{"base", "main", "topic"}, []*File{
		file("a.txt", "1\nx\n2\n3\n", "1\no\n2\n3\n", "1\nt\n2\n4\n"),
		{Path: "b.bin", Versions: &tree.Versions{Base: &tree.File{Data: []byte("\x00b")}, Ours: &tree.File{Data: []byte("\x00o")}}},
	})
}

func result(t *testing.T, s *Session, path string) string {
	t.Helper()
	out, _, err := s.Result(path)
	if err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestPick(t *testing.T) {
	s := start()
	if got := result(t, s, "a.txt"); !strings.Contains(got, "<<<<<<< main\no\n||||||| base\nx\n=======\nt\n>>>>>>> topic\n") {
		t.Error(got)
	}
	for take, want := range map[string]string{Ours: "o\n", Theirs: "t\n", Base: "x\n", OursFirst: "o\nt\n", TheirFirst: "t\no\n", Edit: "e\nf\n"} {
		if err := s.Pick("a.txt", 1, Pick{Take: take, Lines: []string{"e", "f"}}); err != nil {
			t.Error(err)
		}
		if got := result(t, s, "a.txt"); got != "1\n"+want+"2\n4\n" {
			t.Errorf("%s: %q", take, got)
		}
	}
	if err := s.Pick("a.txt", 3, Pick{Take: Ours}); err != nil || !strings.HasSuffix(result(t, s, "a.txt"), "2\n3\n") {
		t.Error("a change without a conflict can be refused", err)
	}
	if err := s.Pick("a.txt", 1, Pick{}); err != nil || !strings.Contains(result(t, s, "a.txt"), "=======") {
		t.Error("a decision can be taken back", err)
	}
	for _, x := range []struct {
		path  string
		chunk int
		take  string
	}{{"none", 0, Ours}, {"a.txt", 0, Ours}, {"a.txt", 9, Ours}, {"a.txt", -1, Ours}, {"a.txt", 1, "x"}, {"b.bin", 0, Edit}, {"b.bin", 1, Ours}} {
		if s.Pick(x.path, x.chunk, Pick{Take: x.take}) == nil {
			t.Errorf("took %+v", x)
		}
	}
}

func TestUndo(t *testing.T) {
	s := start()
	if s.Undo() == nil || s.Redo() == nil {
		t.Error("there is nothing to undo")
	}
	_ = s.Pick("a.txt", 1, Pick{Take: Ours})
	_ = s.Pick("a.txt", 1, Pick{Take: Theirs})
	if err := s.Undo(); err != nil || !strings.HasPrefix(result(t, s, "a.txt"), "1\no\n") {
		t.Error("undo", err)
	}
	if err := s.Redo(); err != nil || !strings.HasPrefix(result(t, s, "a.txt"), "1\nt\n") {
		t.Error("redo", err)
	}
	_ = s.Undo()
	_ = s.Pick("a.txt", 1, Pick{Take: Base})
	if s.Redo() == nil {
		t.Error("a new decision ends the way forward")
	}
	if log := s.Log(); len(log) != 2 || log[1] != (Entry{"a.txt", 1, Base, ""}) {
		t.Error(log)
	}
}

func TestAuto(t *testing.T) {
	s := New("", Names{}, []*File{
		file("a", "a = 1\n", "a = 2  \n", "a = 2\n"),
		file("b", "w = 1\nh = 1\n", "w = 2\nh = 1\n", "w = 1\nh = 2\n"),
		file("c", "a = 1\n", "a = 2  \n", "a = 2\n"),
	})
	_ = s.Pick("c", 0, Pick{Take: Ours})
	if n, err := s.Auto("", resolve.Sure); n != 1 || err != nil {
		t.Error(n, err)
	}
	if n, err := s.Auto("b", resolve.Likely); n != 1 || err != nil || result(t, s, "b") != "w = 2\nh = 2\n" {
		t.Error(n, err)
	}
	if _, err := s.Auto("none", resolve.Sure); !errors.Is(err, ErrNoFile) {
		t.Error(err)
	}
	if result(t, s, "c") != "a = 2  \n" || s.Log()[2].Rule != "SL112" {
		t.Error("the rules leave alone what is decided", s.Log())
	}
}

func TestRule(t *testing.T) {
	s := New("", Names{}, []*File{file("a", "w = 1\nh = 1\n", "w = 2\nh = 1\n", "w = 1\nh = 2\n")})
	if err := s.Pick("a", 0, Pick{Take: Rule, Rule: "SL112", Lines: []string{"other"}}); err != nil || result(t, s, "a") != "w = 2\nh = 2\n" {
		t.Error(err)
	}
	if s.Pick("a", 0, Pick{Take: Rule, Rule: "SL101"}) == nil {
		t.Error("the rule does not fit")
	}
}
