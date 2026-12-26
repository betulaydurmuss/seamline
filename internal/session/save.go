package session

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/betulaydurmuss/seamline/internal/text"
)

// Target is a file on the disk. What it held when the session started is
// remembered, so that nothing is lost that was written since.
type Target struct {
	Path   string
	before []byte
	exists bool
}

// NewTarget looks at the file; there need not be one yet.
func NewTarget(path string) (*Target, error) {
	t := &Target{Path: path}
	var err error
	t.before, t.exists, err = look(path)
	return t, err
}

func look(path string) (data []byte, exists bool, err error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !info.Mode().IsRegular() {
		return nil, false, fmt.Errorf("%s is not a file", path)
	}
	if info.Size() > text.MaxSize {
		return nil, false, text.ErrLarge
	}
	data, err = os.ReadFile(path) //nolint:gosec // it was named on the command line
	return data, true, err
}

// End returns how the lines of the file on the disk end. Git may keep a
// file with other line ends than it writes.
func (t *Target) End() string { return text.Of(string(t.before)).End }

// write puts data in the place of the file, or removes it if data is nil.
func (t *Target) write(data []byte) error {
	now, exists, err := look(t.Path)
	if err != nil {
		return err
	}
	if exists != t.exists || !bytes.Equal(now, t.before) {
		return fmt.Errorf("%s was changed by somebody else; start again to see how", t.Path)
	}
	if data == nil {
		if exists {
			err = os.Remove(t.Path)
		}
	} else {
		err = replace(t.Path, data)
	}
	if err == nil {
		t.before, t.exists = data, data != nil
	}
	return err
}

// replace writes a new file beside the old one first, so that there is
// always a whole one.
func replace(path string, data []byte) error {
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".seamline-*")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	err = errors.Join(err, f.Chmod(mode), f.Close())
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(f.Name()))
	}
	return nil
}

// Save writes the result of a file to its target.
func (s *Session) Save(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.find(path)
	if err != nil {
		return err
	}
	return s.save(f)
}

func (s *Session) save(f *File) error {
	if f.Target == nil {
		return errors.New("this merge has no place to write to")
	}
	if f.open() > 0 {
		return ErrOpen
	}
	if err := f.Target.write(f.data(s.Names)); err != nil {
		return err
	}
	f.saved = true
	return nil
}

// SaveAll writes every file that is settled and was not written yet, and
// returns how many that were.
func (s *Session) SaveAll() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, f := range s.files {
		if f.Target == nil || f.saved || f.open() > 0 {
			continue
		}
		if err := s.save(f); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
