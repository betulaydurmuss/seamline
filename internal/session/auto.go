package session

import (
	"errors"
)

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
