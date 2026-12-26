package session

import (
	"errors"
	"maps"

	"github.com/betulaydurmuss/seamline/internal/resolve"
)

// Auto lets the rules decide what is open, in one file or, without a path,
// in all of them. It returns how many conflicts they settled.
func (s *Session) Auto(path string, level resolve.Level) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	files := s.files
	if path != "" {
		f, err := s.find(path)
		if err != nil {
			return 0, err
		}
		files = []*File{f}
	}
	n := 0
	for _, f := range files {
		if f.Merge == nil {
			continue
		}
		answers := resolve.Solve(f.Merge, f.Path, level)
		after := maps.Clone(f.picks)
		var entries []Entry
		for _, c := range f.Merge.Conflicts() {
			a, ok := answers[c]
			if _, decided := f.picks[c]; !ok || decided {
				continue
			}
			after[c] = Pick{Take: Rule, Rule: a.Rule, Lines: a.Lines}
			entries = append(entries, Entry{f.Path, c, Rule, a.Rule})
		}
		if len(entries) > 0 {
			s.do(step{f, f.picks, after, entries})
			n += len(entries)
		}
	}
	return n, nil
}

// Undo takes the last step back.
func (s *Session) Undo() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.done) == 0 {
		return errors.New("there is nothing to undo")
	}
	x := s.done[len(s.done)-1]
	s.done, s.undone = s.done[:len(s.done)-1], append(s.undone, x)
	x.file.picks, x.file.saved = x.before, false
	return nil
}

// Redo does it again.
func (s *Session) Redo() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.undone) == 0 {
		return errors.New("there is nothing to redo")
	}
	x := s.undone[len(s.undone)-1]
	s.done, s.undone = append(s.done, x), s.undone[:len(s.undone)-1]
	x.file.picks, x.file.saved = x.after, false
	return nil
}

// Log returns every decision that counts, in order.
func (s *Session) Log() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Entry{}
	for _, x := range s.done {
		out = append(out, x.entries...)
	}
	return out
}
