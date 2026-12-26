package session

import (
	"path/filepath"

	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/repo"
	"github.com/betulaydurmuss/seamline/internal/text"
	"github.com/betulaydurmuss/seamline/internal/tree"
)

// FromTree takes what needs a look from the merge of three directories:
// files with conflicts, and files that both sides changed.
func FromTree(items []tree.Item) []*File {
	var out []*File
	for _, i := range items {
		switch {
		case i.Merge != nil:
			out = append(out, &File{Path: i.Path, Note: i.Note, Merge: i.Merge})
		case i.Versions != nil:
			out = append(out, &File{Path: i.Path, Note: i.Note, Versions: i.Versions})
		}
	}
	return out
}

// join merges the versions line by line if they are text.
func (f *File) join(algorithm string) {
	f.Note = "changed by both sides"
	if f.Versions.Base == nil {
		f.Note = "added by both sides"
	}
	var t [3]text.Text
	for i, v := range []*tree.File{f.Versions.Base, f.Versions.Ours, f.Versions.Theirs} {
		if v == nil {
			continue
		}
		var err error
		if t[i], err = text.Read(v.Data); err != nil {
			f.Note += ", and it is not text"
			return
		}
	}
	f.Merge, f.Versions = merge.Three(t[0], t[1], t[2], algorithm), nil
}

// FromRepo opens the conflicts of a git repository. The results go to its
// working tree.
func FromRepo(r *repo.Repo, algorithm string) (*Session, error) {
	var out []*File
	for _, e := range r.Entries {
		f := &File{Path: e.Path}
		file := func(data []byte) *tree.File {
			if data == nil {
				return nil
			}
			return &tree.File{Data: data}
		}
		f.Versions = &tree.Versions{Base: file(e.Base), Ours: file(e.Ours), Theirs: file(e.Theirs)}
		switch {
		case e.Ours == nil:
			f.Note = "removed by ours, changed by theirs"
		case e.Theirs == nil:
			f.Note = "removed by theirs, changed by ours"
		default:
			f.join(algorithm)
		}
		var err error
		if f.Target, err = NewTarget(filepath.Join(r.Root, filepath.FromSlash(e.Path))); err != nil {
			return nil, err
		}
		if end := f.Target.End(); f.Merge != nil && end != "" {
			f.Merge.Form.End = end
		}
		out = append(out, f)
	}
	s := New(filepath.Base(r.Root), Names{"base", r.Ours, r.Theirs}, out)
	if r.Doing == "rebase" {
		s.Hint = "This is a rebase: ours is the branch that your commits are put on, theirs is your own commit."
	}
	return s, nil
}
