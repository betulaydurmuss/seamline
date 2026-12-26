package session

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/repo"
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

func TestSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new", "a.txt")
	s := start()
	if err := s.Save("a.txt"); err == nil {
		t.Error("there is no place to save to")
	}
	var err error
	if s.files[0].Target, err = NewTarget(path); err != nil {
		t.Fatal(err)
	}
	if err := s.Save("a.txt"); !errors.Is(err, ErrOpen) {
		t.Error(err)
	}
	_ = s.Pick("a.txt", 1, Pick{Take: Ours})
	if n, err := s.SaveAll(); n != 1 || err != nil {
		t.Error(n, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "1\no\n2\n4\n" {
		t.Errorf("%q %v", got, err)
	}
	if n, _ := s.SaveAll(); n != 0 {
		t.Error("it was saved before")
	}
	_ = s.Pick("a.txt", 1, Pick{Take: Theirs})
	if err := s.Save("a.txt"); err != nil {
		t.Error("the second time", err)
	}
	if err := os.WriteFile(path, []byte("other\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Save("a.txt"); err == nil || !strings.Contains(err.Error(), "somebody else") {
		t.Error("wrote over a change", err)
	}
	if left, _ := os.ReadDir(filepath.Dir(path)); len(left) != 1 {
		t.Error("files left behind", left)
	}
	if _, err := NewTarget(dir); err == nil {
		t.Error("a directory is no target")
	}
}

func TestSaveWhole(t *testing.T) {
	path := filepath.Join(t.TempDir(), "b.bin")
	if err := os.WriteFile(path, []byte("\x00?"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := start()
	s.files[1].Target, _ = NewTarget(path)
	_ = s.Pick("b.bin", 0, Pick{Take: Ours})
	if err := s.Save("b.bin"); err != nil {
		t.Error(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "\x00o" {
		t.Errorf("%q", got)
	}
	_ = s.Pick("b.bin", 0, Pick{Take: Theirs})
	if err := s.Save("b.bin"); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Error("theirs has no such file", err)
	}
}

func TestView(t *testing.T) {
	s := start()
	v, err := s.View("a.txt")
	if err != nil || v.Open != 1 || v.Seam != "ct" || len(v.Chunks) != 4 || v.Chunks[1].Result != nil || v.Chunks[3].Result[0] != "4" || len(v.Chunks[1].Marks.Ours) != 1 || !v.Chunks[1].Marks.Ours[0][0].Changed || v.End != "LF" {
		t.Errorf("%+v %v", v, err)
	}
	_ = s.Pick("a.txt", 1, Pick{Take: Ours})
	if v, _ = s.View("a.txt"); v.Seam != "dt" || v.Chunks[1].Pick.Take != Ours || !s.Overview().Undo {
		t.Errorf("%+v", v)
	}
	if v, _ = s.View("b.bin"); !v.Whole || !v.Versions[Theirs].Gone || v.Versions[Ours].Size != 2 || v.Seam != "c" {
		t.Errorf("%+v", v)
	}
	if _, err := s.View("none"); !errors.Is(err, ErrNoFile) {
		t.Error(err)
	}
}

func TestCompare(t *testing.T) {
	s := start()
	rows, _, err := s.Compare("a.txt", Base, "result", diff.Options{}, 0)
	if err != nil || len(rows) < 3 {
		t.Error(rows, err)
	}
	if _, _, err := s.Compare("a.txt", "x", Ours, diff.Options{}, 0); err == nil {
		t.Error("there is no version x")
	}
	if _, _, err := s.Compare("b.bin", Base, Ours, diff.Options{}, 0); !errors.Is(err, text.ErrBinary) {
		t.Error(err)
	}
}

func TestAdd(t *testing.T) {
	s := start()
	for range 2 {
		f := file("pasted", "a\n", "b\n", "c\n")
		f.Note = "pasted"
		if err := s.Add(f); err != nil {
			t.Error(err)
		}
		if err := s.Pick("pasted", 0, Pick{Take: Ours}); err != nil || len(s.Log()) != 1 {
			t.Error("the log of the old file is gone", err, s.Log())
		}
	}
	if err := s.Add(&File{Path: "a.txt", Note: "pasted"}); err == nil {
		t.Error("took the place of a file of the merge")
	}
}

func TestFromTree(t *testing.T) {
	of := func(s string) tree.Files {
		return tree.Files{"same": {Data: []byte("x\n")}, "a": {Data: []byte(s + "\n")}, "b": {Data: []byte("\x00" + s)}}
	}
	fs := FromTree(tree.Merge(of("1"), of("2"), of("3"), ""))
	if len(fs) != 2 || fs[0].Merge == nil || fs[1].Versions == nil {
		t.Errorf("%+v", fs)
	}
}

func TestFromRepo(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a"), []byte("<<<<<<<\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := FromRepo(&repo.Repo{Root: dir, Doing: "rebase", Ours: "x", Theirs: "y", Entries: []repo.Entry{
		{Path: "a", Ours: []byte("1\n"), Theirs: []byte("2\n")},
		{Path: "b", Base: []byte("1\n"), Theirs: []byte("2\n")},
		{Path: "c", Base: []byte("1\n"), Ours: []byte("\x00"), Theirs: []byte("2\n")},
	}}, "")
	if err != nil || s.Hint == "" || s.files[0].Note != "added by both sides" || s.files[1].Note != "removed by ours, changed by theirs" || s.files[2].Merge != nil {
		t.Fatalf("%+v %v", s, err)
	}
	_ = s.Pick("a", 0, Pick{Take: Theirs})
	if n, err := s.SaveAll(); n != 1 || err != nil {
		t.Error(n, err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a")); string(got) != "2\r\n" {
		t.Errorf("%q does not end as the file on the disk did", got)
	}
}
