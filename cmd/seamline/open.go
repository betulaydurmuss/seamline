package main

import (
	"errors"
	"fmt"

	"github.com/betulaydurmuss/seamline/internal/demo"
	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/repo"
	"github.com/betulaydurmuss/seamline/internal/session"
)

// openSession finds out what the panel works on: the conflicts of a
// repository, a file with markers, three files, three directories, or the
// example.
func openSession(args []string, repository, out, algorithm string) (*session.Session, error) {
	if repository != "" && len(args) > 0 || out != "" && len(args) != 3 {
		return nil, errors.New("give either -repo, or a file, or three files with -out")
	}
	switch {
	case repository != "":
		r, err := repo.Open(repository)
		if err != nil {
			return nil, err
		}
		if len(r.Entries) == 0 {
			return nil, fmt.Errorf("%s has no conflicts", r.Root)
		}
		return session.FromRepo(r, algorithm)
	case len(args) == 0:
		return demo.Session(), nil
	case len(args) == 1:
		return openMarked(args[0])
	case len(args) == 3 && isDir(args[1]):
		if out != "" {
			return nil, errors.New("-out is for three files; the command tree writes directories")
		}
		items, err := readTrees(args, algorithm)
		if err != nil {
			return nil, err
		}
		return session.New(base(args[0]), names, session.FromTree(items)), nil
	case len(args) == 3:
		t, err := readTexts(args...)
		if err != nil {
			return nil, err
		}
		f := &session.File{Path: base(args[0]), Note: "three files", Merge: merge.Three(t[1], t[0], t[2], algorithm)}
		if out != "" {
			if f.Target, err = session.NewTarget(out); err != nil {
				return nil, err
			}
		}
		return session.New(f.Path, names, []*session.File{f}), nil
	}
	return nil, errors.New("give one file with markers, or three: ours, base and theirs")
}

var names = session.Names{Base: "base", Ours: "ours", Theirs: "theirs"}

// openMarked takes a file with conflicts in it, and saves to it.
func openMarked(path string) (*session.Session, error) {
	t, err := readText(path)
	if err != nil {
		return nil, err
	}
	m, n, err := merge.Parse(t, 0)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(m.Conflicts()) == 0 {
		return nil, fmt.Errorf("%s has no conflicts", path)
	}
	f := &session.File{Path: base(path), Note: "a file with markers", Merge: m}
	if f.Target, err = session.NewTarget(path); err != nil {
		return nil, err
	}
	is := names
	for have, name := range map[*string]string{&is.Base: n.Base, &is.Ours: n.Ours, &is.Theirs: n.Theirs} {
		if name != "" {
			*have = name
		}
	}
	return session.New(f.Path, is, []*session.File{f}), nil
}
