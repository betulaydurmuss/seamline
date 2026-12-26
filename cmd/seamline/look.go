package main

import (
	"io"

	"github.com/betulaydurmuss/seamline/internal/check"
	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/report"
)

func init() {
	register(command{"diff", "compare two files", diffCmd})
	register(command{"check", "look for what a merge broke without a conflict", checkCmd})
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
