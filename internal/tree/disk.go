package tree

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/betulaydurmuss/seamline/internal/text"
)

// Limits of a directory.
const (
	maxFiles = 20_000
	maxBytes = 512 << 20
)

// Read reads the files below a directory. It leaves out .git, and links,
// which could lead anywhere.
func Read(dir string) (Files, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	out := Files{}
	total := int64(0)
	err = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return fs.SkipDir
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if total += info.Size(); len(out) >= maxFiles || total > maxBytes || info.Size() > text.MaxSize {
			return fmt.Errorf("%s: there is too much to read", p)
		}
		data, err := root.ReadFile(p)
		if err != nil {
			return err
		}
		out[p] = File{Data: data, Exec: info.Mode()&0o111 != 0}
		return nil
	})
	return out, err
}

// Write puts the result into a directory that is new or empty.
func Write(dir string, files Files) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	have, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(have) > 0 {
		return errors.New(filepath.Base(dir) + " is not empty")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	for _, p := range paths(files) {
		if at := path.Dir(p); at != "." {
			if err := root.MkdirAll(at, 0o750); err != nil {
				return err
			}
		}
		mode := fs.FileMode(0o644)
		if files[p].Exec {
			mode = 0o755
		}
		if err := root.WriteFile(p, files[p].Data, mode); err != nil {
			return err
		}
	}
	return nil
}
