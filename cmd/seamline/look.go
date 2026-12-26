package main

import (
	"io"

	"github.com/betulaydurmuss/seamline/internal/check"
	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/report"
	"github.com/betulaydurmuss/seamline/internal/resolve"
	"github.com/betulaydurmuss/seamline/internal/tree"
)

func init() {
	register(command{"diff", "compare two files", diffCmd})
	register(command{"check", "look for what a merge broke without a conflict", checkCmd})
	register(command{"tree", "merge two versions of a directory", treeCmd})
	register(command{"rules", "list the rules and the checks", rulesCmd})
	register(command{"setup", "print how git is told to use seamline", setupCmd})
}

func diffCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("diff", stderr, "OLD NEW")
	space := fs.String("space", "", "blanks that do not count: end, amount or all")
	context := fs.Int("context", 3, "equal lines around a change")
	columns := fs.Int("columns", 120, "width of the side by side view")
	algorithm := fs.algorithm()
	format := report.Patch
	fs.Func("format", "patch, side, json or markdown (default patch)", func(v string) error {
		format = v
		return report.CheckDiffFormat(v)
	})
	if err := fs.read(args); err != nil {
		return err
	}
	if err := fs.want(2, "two files"); err != nil {
		return err
	}
	if err := diff.CheckSpace(*space); err != nil {
		return err
	}
	t, err := readTexts(fs.args...)
	if err != nil {
		return err
	}
	c := &report.Comparison{From: fs.args[0], To: fs.args[1], A: t[0], B: t[1], Context: max(0, *context), Width: *columns}
	c.Edits = diff.Lines(t[0].Lines, t[1].Lines, diff.Options{Algorithm: *algorithm, Space: *space})
	if err := report.Diff(stdout, format, c); err != nil {
		return err
	}
	return left(len(c.Edits))
}

func checkCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("check", stderr, "OURS BASE THEIRS RESULT")
	name := fs.String("name", "", "name of the file (default that of the result)")
	format := fs.format()
	if err := fs.read(args); err != nil {
		return err
	}
	if err := fs.want(4, "four files: ours, base, theirs and the result"); err != nil {
		return err
	}
	t, err := readTexts(fs.args...)
	if err != nil {
		return err
	}
	if *name == "" {
		*name = base(fs.args[3])
	}
	list := check.Run(*name, merge.Three(t[1], t[0], t[2], ""), t[3])
	if err := report.Check(stdout, *format, list); err != nil {
		return err
	}
	return left(len(list))
}

func treeCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("tree", stderr, "OURS BASE THEIRS")
	out := fs.String("out", "", "write the result to this directory, which is new or empty")
	style, algorithm, level, format := fs.styles(), fs.algorithm(), fs.auto(resolve.Sure), fs.format()
	if err := fs.read(args); err != nil {
		return err
	}
	if err := fs.want(3, "three directories: ours, base and theirs"); err != nil {
		return err
	}
	items, err := readTrees(fs.args, *algorithm)
	if err != nil {
		return err
	}
	open := 0
	files := tree.Files{}
	for n := range items {
		i := &items[n]
		if i.Merge != nil {
			t, left := i.Merge.Write(*style, resolve.Decide(resolve.Solve(i.Merge, i.Path, *level)))
			i.File.Data = []byte(t.String())
			if left == 0 && len(i.Merge.Conflicts()) > 0 && i.From == "" {
				i.Status, i.Note = tree.Merged, i.Note+", settled by rules"
			}
		}
		if i.Status == tree.Conflict {
			open++
		}
		if !i.Gone {
			files[i.Path] = i.File
		}
	}
	if *out != "" {
		if err := tree.Write(*out, files); err != nil {
			return err
		}
	}
	if err := report.Tree(stdout, *format, items); err != nil {
		return err
	}
	return left(open)
}

// readTrees merges three directories: ours, base and theirs.
func readTrees(dirs []string, algorithm string) ([]tree.Item, error) {
	var t [3]tree.Files
	for i, d := range dirs {
		var err error
		if t[i], err = tree.Read(d); err != nil {
			return nil, err
		}
	}
	return tree.Merge(t[1], t[0], t[2], algorithm), nil
}

func rulesCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("rules", stderr, "")
	format := fs.format()
	if err := fs.read(args); err != nil {
		return err
	}
	if err := fs.want(0, "no arguments"); err != nil {
		return err
	}
	return report.Rules(stdout, *format)
}

const setup = `# Let git merge with seamline. Conflicts that a rule settles for sure do not
# come up any more; everything else looks as before.
git config --global merge.seamline.name "seamline"
git config --global merge.seamline.driver "seamline driver -name %P -width %L -names %X,%S,%Y %A %O %B"

# Then choose the files, in .gitattributes of a repository or in
# ~/.config/git/attributes for all of them:
*  merge=seamline

# Work on conflicts that are left, in the repository:
seamline serve -repo .
`

func setupCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("setup", stderr, "")
	if err := fs.read(args); err != nil {
		return err
	}
	_, err := io.WriteString(stdout, setup)
	return err
}
