// Package repo finds the files that a git repository has in conflict. It
// asks the git command and changes nothing.
package repo

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/betulaydurmuss/seamline/internal/text"
)

// Entry is a file in conflict. A version that is nil is not there.
type Entry struct {
	Path               string
	Base, Ours, Theirs []byte
}

// Repo is a repository in the middle of a merge.
type Repo struct {
	Root string
	// Doing is what git was asked to do: merge, rebase, cherry-pick, revert
	// or nothing that is known.
	Doing string
	// Ours and Theirs name the two sides.
	Ours, Theirs string
	Entries      []Entry
}

const maxOutput = 256 << 20

// git runs a command that only reads. The file system monitor is a program
// that the repository names, so it stays off.
func git(dir string, in io.Reader, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "core.fsmonitor=false", "-C", dir}, args...)...) //nolint:gosec // the arguments are ours
	cmd.Stdin = in
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C")
	out, err := cmd.Output()
	if ee := new(exec.ExitError); errors.As(err, &ee) {
		return nil, fmt.Errorf("git: %s", strings.TrimSpace(string(ee.Stderr)))
	}
	if err == nil && len(out) > maxOutput {
		err = errors.New("git: there is too much to read")
	}
	return out, err
}

// Open reads the conflicts of the repository that a directory is in.
func Open(dir string) (*Repo, error) {
	top, err := git(dir, nil, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	r := &Repo{Root: filepath.FromSlash(strings.TrimRight(string(top), "\r\n"))}
	list, err := git(r.Root, nil, "ls-files", "-u", "-z")
	if err != nil {
		return nil, err
	}
	if err := r.read(list); err != nil {
		return nil, err
	}
	r.sides()
	return r, nil
}

// read takes the list of versions apart: mode, hash, stage and path.
func (r *Repo) read(list []byte) error {
	type version struct{ entry, stage int }
	var ask bytes.Buffer
	var versions []version
	for _, l := range strings.Split(strings.TrimRight(string(list), "\x00"), "\x00") {
		head, path, ok := strings.Cut(l, "\t")
		f := strings.Fields(head)
		if !ok || len(f) != 3 || f[0] == "160000" {
			continue // nothing, or a repository inside of this one
		}
		stage, err := strconv.Atoi(f[2])
		if err != nil || stage < 1 || stage > 3 {
			return fmt.Errorf("git: cannot read %q", l)
		}
		if n := len(r.Entries); n == 0 || r.Entries[n-1].Path != path {
			r.Entries = append(r.Entries, Entry{Path: path})
		}
		versions = append(versions, version{len(r.Entries) - 1, stage})
		fmt.Fprintln(&ask, f[1])
	}
	if len(versions) == 0 {
		return nil
	}
	out, err := git(r.Root, &ask, "cat-file", "--batch")
	if err != nil {
		return err
	}
	in := bufio.NewReader(bytes.NewReader(out))
	for _, v := range versions {
		data, err := object(in)
		if err != nil {
			return err
		}
		e := &r.Entries[v.entry]
		*[]*[]byte{&e.Base, &e.Ours, &e.Theirs}[v.stage-1] = data
	}
	return nil
}

// object reads "hash blob size", the content and a line end.
func object(in *bufio.Reader) ([]byte, error) {
	head, err := in.ReadString('\n')
	if err != nil {
		return nil, err
	}
	f := strings.Fields(head)
	if len(f) != 3 || f[1] != "blob" {
		return nil, fmt.Errorf("git: cannot read %q", head)
	}
	size, err := strconv.Atoi(f[2])
	if err != nil {
		return nil, err
	}
	if size > text.MaxSize {
		return nil, text.ErrLarge
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(in, data); err != nil {
		return nil, err
	}
	_, err = in.Discard(1)
	return data, err
}

// sides finds out what git is doing, and gives the sides names.
func (r *Repo) sides() {
	r.Ours, r.Theirs = "ours", "theirs"
	if b, err := git(r.Root, nil, "symbolic-ref", "--short", "-q", "HEAD"); err == nil {
		r.Ours = strings.TrimSpace(string(b))
	}
	for _, x := range []struct{ file, doing string }{
		{"rebase-merge", "rebase"}, {"rebase-apply", "rebase"}, {"MERGE_HEAD", "merge"}, {"CHERRY_PICK_HEAD", "cherry-pick"}, {"REVERT_HEAD", "revert"},
	} {
		p, err := git(r.Root, nil, "rev-parse", "--git-path", x.file)
		if err != nil {
			return
		}
		at := strings.TrimSpace(string(p))
		if !filepath.IsAbs(at) {
			at = filepath.Join(r.Root, at)
		}
		if _, err := os.Stat(at); err != nil {
			continue
		}
		r.Doing = x.doing
		if x.doing == "rebase" {
			// A rebase puts your commits on top of the others: they are theirs.
			r.Ours, r.Theirs = "the new base", "your commit"
		} else if name, err := git(r.Root, nil, "name-rev", "--name-only", "--no-undefined", x.file); err == nil {
			r.Theirs = strings.TrimSpace(string(name))
		}
		return
	}
}
