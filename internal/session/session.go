// Package session holds the files of a merge while somebody decides what
// becomes of the conflicts: each decision, the way back, and the result.
package session

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/betulaydurmuss/seamline/internal/check"
	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/resolve"
	"github.com/betulaydurmuss/seamline/internal/text"
	"github.com/betulaydurmuss/seamline/internal/tree"
)

// What can be taken for a chunk.
const (
	Ours       = "ours"
	Theirs     = "theirs"
	Base       = "base"
	OursFirst  = "ours+theirs"
	TheirFirst = "theirs+ours"
	Edit       = "edit"
	Rule       = "rule"
)

// Pick is a decision about a chunk.
type Pick struct {
	Take string `json:"take"`
	// Rule is the one that decided.
	Rule string `json:"rule,omitempty"`
	// Lines are given for edit; those of a rule are looked up.
	Lines []string `json:"lines,omitempty"`
}

// File is a file of the merge.
type File struct {
	Path string
	Note string
	// Merge has the chunks. A file that is not merged line by line has
	// Versions instead, and one decision for all of it, number 0.
	Merge    *merge.Merge
	Versions *tree.Versions
	// Target is where the result is written, if anywhere.
	Target *Target
	picks  map[int]Pick
	saved  bool
}

// Names are those of the three versions.
type Names struct {
	Base   string `json:"base"`
	Ours   string `json:"ours"`
	Theirs string `json:"theirs"`
}

// Session is a merge that somebody works on.
type Session struct {
	Title string
	Names Names
	// Hint is something to know about the sides.
	Hint string

	mu     sync.Mutex
	files  []*File
	done   []step
	undone []step
}

type step struct {
	file          *File
	before, after map[int]Pick
	entries       []Entry
}

// Entry is a line of the log.
type Entry struct {
	Path  string `json:"path"`
	Chunk int    `json:"chunk"`
	Take  string `json:"take"` // empty if a decision was taken back
	Rule  string `json:"rule,omitempty"`
}

// Mistakes that are the fault of the one who asks.
var (
	ErrNoFile = errors.New("there is no such file in this merge")
	ErrOpen   = errors.New("there are conflicts left")
)

// New starts a session.
func New(title string, names Names, files []*File) *Session {
	for _, f := range files {
		f.picks = map[int]Pick{}
	}
	return &Session{Title: title, Names: names, files: files}
}

func (s *Session) find(path string) (*File, error) {
	for _, f := range s.files {
		if f.Path == path {
			return f, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrNoFile, path)
}

// Pick decides a chunk; a pick that takes nothing takes a decision back.
func (s *Session) Pick(path string, chunk int, p Pick) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.find(path)
	if err != nil {
		return err
	}
	if err := f.permits(chunk, p); err != nil {
		return err
	}
	if p.Take == Rule {
		if p, err = f.rule(chunk, p.Rule); err != nil {
			return err
		}
	}
	after := maps.Clone(f.picks)
	if after[chunk] = p; p.Take == "" {
		delete(after, chunk)
	}
	s.do(step{f, f.picks, after, []Entry{{path, chunk, p.Take, p.Rule}}})
	return nil
}

// rule asks one rule about a conflict.
func (f *File) rule(chunk int, id string) (Pick, error) {
	if f.Merge.Chunks[chunk].Kind == merge.Conflict {
		offers, _ := f.offers(chunk)
		for _, a := range offers {
			if a.Rule == id {
				return Pick{Take: Rule, Rule: id, Lines: a.Lines}, nil
			}
		}
	}
	return Pick{}, fmt.Errorf("%s has nothing to say here", id)
}

func (f *File) permits(chunk int, p Pick) error {
	if f.Merge == nil {
		if chunk != 0 || !slices.Contains([]string{"", Ours, Theirs, Base}, p.Take) {
			return errors.New("this file can only be taken as a whole")
		}
		return nil
	}
	if chunk < 0 || chunk >= len(f.Merge.Chunks) || f.Merge.Chunks[chunk].Kind == merge.Same {
		return fmt.Errorf("there is nothing to decide in chunk %d", chunk)
	}
	switch p.Take {
	case "", Ours, Theirs, OursFirst, TheirFirst, Edit, Rule:
		return nil
	case Base:
		if f.Merge.Chunks[chunk].Blind {
			return errors.New("the base of this conflict is not known")
		}
		return nil
	}
	return fmt.Errorf("%q cannot be taken", p.Take)
}

func (s *Session) do(x step) {
	x.file.picks, x.file.saved = x.after, false
	s.done, s.undone = append(s.done, x), nil
}

// lines returns what a pick makes of a chunk.
func (f *File) lines(c merge.Chunk, p Pick) []string {
	base, ours, theirs := f.Merge.Sides(c)
	switch p.Take {
	case Ours:
		return ours
	case Theirs:
		return theirs
	case Base:
		return base
	case OursFirst:
		return slices.Concat(ours, theirs)
	case TheirFirst:
		return slices.Concat(theirs, ours)
	}
	return p.Lines
}

func (f *File) write(n Names) (text.Text, int) {
	return f.Merge.Write(merge.Format{Style: merge.Diff3, Base: n.Base, Ours: n.Ours, Theirs: n.Theirs}, func(i int, c merge.Chunk) ([]string, bool) {
		p, ok := f.picks[i]
		return f.lines(c, p), ok
	})
}

// open counts the conflicts without a decision.
func (f *File) open() int {
	if f.Merge == nil {
		if len(f.picks) > 0 {
			return 0
		}
		return 1
	}
	n := 0
	for _, c := range f.Merge.Conflicts() {
		if _, ok := f.picks[c]; !ok {
			n++
		}
	}
	return n
}

func (f *File) conflicts() int {
	if f.Merge == nil {
		return 1
	}
	return len(f.Merge.Conflicts())
}

// data returns the result of a file. It is nil if the file is removed.
func (f *File) data(n Names) []byte {
	if f.Merge != nil {
		t, _ := f.write(n)
		return []byte(t.String())
	}
	v := map[string]*tree.File{Ours: f.Versions.Ours, Theirs: f.Versions.Theirs, Base: f.Versions.Base}[f.picks[0].Take]
	if v == nil {
		return nil
	}
	return append([]byte{}, v.Data...)
}

// Result returns the text of a file, with markers where it is still open.
func (s *Session) Result(path string) (text.Text, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.find(path)
	if err != nil {
		return text.Text{}, 0, err
	}
	if f.Merge == nil {
		t, err := text.Read(f.data(s.Names))
		return t, f.open(), err
	}
	t, open := f.write(s.Names)
	return t, open, nil
}

// Add puts a file into the session that was not part of it, in place of
// one of the same name that was added before.
func (s *Session) Add(f *File) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f.picks = map[int]Pick{}
	for n, old := range s.files {
		if old.Path != f.Path {
			continue
		}
		if old.Note != f.Note {
			return fmt.Errorf("the merge has a file %s already", f.Path)
		}
		s.files[n] = f
		forget := func(x step) bool { return x.file == old }
		s.done, s.undone = slices.DeleteFunc(s.done, forget), slices.DeleteFunc(s.undone, forget)
		return nil
	}
	if len(s.files) >= maxFiles {
		return errors.New("there are too many files")
	}
	s.files = append(s.files, f)
	return nil
}

const maxFiles = 5000

func (f *File) findings(n Names) []check.Finding {
	if f.Merge == nil || f.open() > 0 {
		return []check.Finding{}
	}
	t, _ := f.write(n)
	return check.Run(f.Path, f.Merge, t)
}

// offers returns what the rules have to say about a conflict.
func (f *File) offers(n int) ([]resolve.Answer, []resolve.Hint) {
	c := resolve.Of(f.Merge, n, f.Path)
	return resolve.Offers(c), resolve.Hints(c)
}

func short(p string) string { return p[strings.LastIndexByte(p, '/')+1:] }
