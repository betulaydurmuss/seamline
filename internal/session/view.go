package session

import (
	"fmt"

	"github.com/betulaydurmuss/seamline/internal/check"
	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/resolve"
	"github.com/betulaydurmuss/seamline/internal/text"
	"github.com/betulaydurmuss/seamline/internal/tree"
)

// Summary is a file in the list.
type Summary struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Note      string `json:"note"`
	Conflicts int    `json:"conflicts"`
	Open      int    `json:"open"`
	Findings  int    `json:"findings"`
	// Seam has a letter for each chunk that somebody changed: o ours,
	// t theirs, b both, d a conflict that is decided, c one that is open.
	Seam  string `json:"seam"`
	Whole bool   `json:"whole,omitempty"`
	Saved bool   `json:"saved,omitempty"`
	// Target says whether the file can be saved.
	Target bool `json:"target,omitempty"`
}

// Overview is the whole session.
type Overview struct {
	Title string    `json:"title"`
	Names Names     `json:"names"`
	Hint  string    `json:"hint,omitempty"`
	Files []Summary `json:"files"`
	Undo  bool      `json:"undo"`
	Redo  bool      `json:"redo"`
}

// Overview lists the files.
func (s *Session) Overview() Overview {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := Overview{Title: s.Title, Names: s.Names, Hint: s.Hint, Files: []Summary{}, Undo: len(s.done) > 0, Redo: len(s.undone) > 0}
	for _, f := range s.files {
		o.Files = append(o.Files, Summary{
			Path: f.Path, Name: short(f.Path), Note: f.Note, Conflicts: f.conflicts(), Open: f.open(),
			Findings: len(f.findings(s.Names)), Seam: f.seam(), Whole: f.Merge == nil, Saved: f.saved, Target: f.Target != nil,
		})
	}
	return o
}

func (f *File) seam() string {
	if f.Merge == nil {
		return map[bool]string{true: "c", false: "d"}[f.open() > 0]
	}
	out := ""
	for n, c := range f.Merge.Chunks {
		_, decided := f.picks[n]
		switch {
		case c.Kind == merge.Same:
		case c.Kind != merge.Conflict:
			out += string(c.Kind[:1])
		case decided:
			out += "d"
		default:
			out += "c"
		}
	}
	return out
}

// Chunk is a chunk for the panel. One that nobody changed has its lines
// as ours only.
type Chunk struct {
	merge.Chunk
	Lines  Sides            `json:"lines"`
	Pick   *Pick            `json:"pick,omitempty"`
	Result []string         `json:"result"` // unless it is open
	Offers []resolve.Answer `json:"offers,omitempty"`
	Hints  []resolve.Hint   `json:"hints,omitempty"`
	// Marks are the lines of both sides of a conflict in pieces.
	Marks *Marks `json:"marks,omitempty"`
}

// Marks show which words of a line a side changed.
type Marks struct {
	Ours   [][]diff.Part `json:"ours"`
	Theirs [][]diff.Part `json:"theirs"`
}

// Sides are the lines of three versions.
type Sides struct {
	Base   []string `json:"base"`
	Ours   []string `json:"ours"`
	Theirs []string `json:"theirs"`
}

// Version is a file that is taken as a whole.
type Version struct {
	Size int  `json:"size"`
	Gone bool `json:"gone,omitempty"`
}

// View is one file with everything about it.
type View struct {
	Summary
	Chunks   []Chunk            `json:"chunks"`
	Versions map[string]Version `json:"versions,omitempty"`
	Pick     *Pick              `json:"pick,omitempty"`
	Checks   []check.Finding    `json:"checks"`
	End      string             `json:"end"`
	SaveTo   string             `json:"saveTo,omitempty"`
}

// View returns a file.
func (s *Session) View(path string) (*View, error) {
	all := s.Overview()
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.find(path)
	if err != nil {
		return nil, err
	}
	v := &View{Chunks: []Chunk{}, Checks: f.findings(s.Names)}
	for _, x := range all.Files {
		if x.Path == path {
			v.Summary = x
		}
	}
	if f.Target != nil {
		v.SaveTo = f.Target.Path
	}
	if f.Merge == nil {
		if p, ok := f.picks[0]; ok {
			v.Pick = &p
		}
		v.Versions = map[string]Version{Ours: size(f.Versions.Ours), Theirs: size(f.Versions.Theirs), Base: size(f.Versions.Base)}
		return v, nil
	}
	v.End = map[string]string{text.LF: "LF", text.CRLF: "CRLF"}[f.Merge.Form.End]
	for n, c := range f.Merge.Chunks {
		v.Chunks = append(v.Chunks, f.chunk(n, c))
	}
	return v, nil
}

func size(f *tree.File) Version {
	if f == nil {
		return Version{Gone: true}
	}
	return Version{Size: len(f.Data)}
}

func (f *File) chunk(n int, c merge.Chunk) Chunk {
	list := func(l []string) []string { return append([]string{}, l...) }
	base, ours, theirs := f.Merge.Sides(c)
	out := Chunk{Chunk: c, Lines: Sides{[]string{}, list(ours), []string{}}}
	if c.Kind == merge.Same {
		return out
	}
	out.Lines = Sides{list(base), list(ours), list(theirs)}
	p, decided := f.picks[n]
	switch {
	case decided:
		out.Pick, out.Result = &p, list(f.lines(c, p))
	case c.Kind != merge.Conflict:
		out.Result = list(f.Merge.Lines(c))
	}
	if c.Kind == merge.Conflict {
		out.Offers, out.Hints = f.offers(n)
		out.Marks = &Marks{marks(base, ours), marks(base, theirs)}
		if c.Blind {
			out.Marks = &Marks{marks(theirs, ours), marks(ours, theirs)}
		}
	}
	return out
}

// marks compares the lines of a side with those they came from.
func marks(from, to []string) [][]diff.Part {
	out := make([][]diff.Part, 0, len(to))
	for _, r := range diff.Side(from, to, diff.Lines(from, to, diff.Options{}), len(from)) {
		switch {
		case r.B == 0:
		case r.New == nil:
			out = append(out, r.Old)
		default:
			out = append(out, r.New)
		}
	}
	return out
}

// Compare sets two versions of a file side by side. They are base, ours,
// theirs and result.
func (s *Session) Compare(path, from, to string, opt diff.Options, context int) ([]diff.Row, []diff.Move, error) {
	a, err := s.version(path, from)
	if err != nil {
		return nil, nil, err
	}
	b, err := s.version(path, to)
	if err != nil {
		return nil, nil, err
	}
	edits := diff.Lines(a.Lines, b.Lines, opt)
	return diff.Side(a.Lines, b.Lines, edits, context), append([]diff.Move{}, diff.Moves(a.Lines, b.Lines, edits)...), nil
}

func (s *Session) version(path, which string) (text.Text, error) {
	if which == "result" {
		t, _, err := s.Result(path)
		return t, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.find(path)
	if err != nil {
		return text.Text{}, err
	}
	if f.Merge != nil {
		if t := map[string]*text.Text{Base: &f.Merge.Base, Ours: &f.Merge.Ours, Theirs: &f.Merge.Theirs}[which]; t != nil {
			return *t, nil
		}
		return text.Text{}, fmt.Errorf("there is no version %q", which)
	}
	v := map[string]*tree.File{Base: f.Versions.Base, Ours: f.Versions.Ours, Theirs: f.Versions.Theirs}[which]
	if v == nil {
		return text.Text{}, nil
	}
	return text.Read(v.Data)
}
