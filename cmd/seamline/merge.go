package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/report"
	"github.com/betulaydurmuss/seamline/internal/resolve"
	"github.com/betulaydurmuss/seamline/internal/text"
)

func init() {
	register(command{"merge", "merge two versions of a file", mergeCmd})
	register(command{"fix", "settle conflicts in a file that has markers", fixCmd})
	register(command{"driver", "merge for git, which calls it (see setup)", driverCmd})
}

// styles adds the flags for how conflicts are written.
func (f *flags) styles() *merge.Format {
	m := &merge.Format{Style: merge.Diff3, Base: "base", Ours: "ours", Theirs: "theirs"}
	f.Func("style", "conflicts as merge, diff3 or zdiff3 (default diff3)", func(v string) error {
		m.Style = v
		return merge.CheckStyle(v)
	})
	f.IntVar(&m.Width, "width", 7, "length of the markers")
	f.Func("names", "names of ours, base and theirs, parted by commas", func(v string) error {
		n := strings.Split(v, ",")
		if len(n) != 3 {
			return errors.New("there have to be three")
		}
		m.Ours, m.Base, m.Theirs = n[0], n[1], n[2]
		return nil
	})
	return m
}

// favor settles what the rules left open.
func favor(m *merge.Merge, side string, rules merge.Decide) merge.Decide {
	return func(n int, c merge.Chunk) ([]string, bool) {
		if lines, ok := rules(n, c); ok || c.Kind != merge.Conflict {
			return lines, ok
		}
		_, ours, theirs := m.Sides(c)
		switch side {
		case "ours":
			return ours, true
		case "theirs":
			return theirs, true
		case "union":
			return slices.Concat(ours, theirs), true
		}
		return nil, false
	}
}

func mergeCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("merge", stderr, "OURS BASE THEIRS")
	out := fs.String("o", "", "write the result to this file")
	name := fs.String("name", "", "name of the file, for rules that look at it")
	side := fs.String("favor", "", "settle what is left with ours, theirs or union")
	quiet := fs.Bool("q", false, "do not report on the standard error")
	style, algorithm, level, format := fs.styles(), fs.algorithm(), fs.auto(resolve.Sure), fs.format()
	if err := fs.read(args); err != nil {
		return err
	}
	if err := fs.want(3, "three files: ours, base and theirs"); err != nil {
		return err
	}
	if !slices.Contains([]string{"", "ours", "theirs", "union"}, *side) {
		return fmt.Errorf("-favor %q is not ours, theirs or union", *side)
	}
	t, err := readTexts(fs.args...)
	if err != nil {
		return err
	}
	if *name == "" {
		*name = base(fs.args[0])
	}
	m := merge.Three(t[1], t[0], t[2], *algorithm)
	answers := resolve.Solve(m, *name, *level)
	result, open := m.Write(*style, favor(m, *side, resolve.Decide(answers)))
	if err := put(result, *out, stdout); err != nil {
		return err
	}
	if !*quiet {
		if err := report.Merge(stderr, *format, report.Tell(*name, m, answers)); err != nil {
			return err
		}
	}
	return left(open)
}

// put writes a text to a file or, without a path, to the output.
func put(t text.Text, path string, stdout io.Writer) error {
	if path != "" {
		return writeFile(path, t.String())
	}
	_, err := io.WriteString(stdout, t.String())
	return err
}

func left(open int) error {
	if open > 0 {
		return errFailed
	}
	return nil
}

func fixCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("fix", stderr, "FILE")
	write := fs.Bool("w", false, "write the result back to the file")
	width := fs.Int("width", 7, "length of the markers")
	level, format := fs.auto(resolve.Likely), fs.format()
	if err := fs.read(args); err != nil {
		return err
	}
	if err := fs.want(1, "a file with conflicts in it"); err != nil {
		return err
	}
	t, err := readText(fs.args[0])
	if err != nil {
		return err
	}
	m, names, err := merge.Parse(t, *width)
	if err != nil {
		return fmt.Errorf("%s: %w", fs.args[0], err)
	}
	name := base(fs.args[0])
	answers := resolve.Solve(m, name, *level)
	f := merge.Format{Style: merge.Diff3, Width: *width, Base: names.Base, Ours: names.Ours, Theirs: names.Theirs}
	result, open := m.Write(f, resolve.Decide(answers))
	path := ""
	if *write {
		path = fs.args[0]
	}
	if err := put(result, path, stdout); err != nil {
		return err
	}
	if err := report.Merge(stderr, *format, report.Tell(name, m, answers)); err != nil {
		return err
	}
	return left(open)
}

// driverCmd is called by git with the files %A, %O and %B. The result has
// to go to the first one.
func driverCmd(args []string, _, stderr io.Writer) error {
	fs := newFlags("driver", stderr, "OURS BASE THEIRS")
	name := fs.String("name", "", "path of the file in the repository")
	style, algorithm, level := fs.styles(), fs.algorithm(), fs.auto(resolve.Sure)
	if err := fs.read(args); err != nil {
		return err
	}
	if err := fs.want(3, "three files: ours, base and theirs"); err != nil {
		return err
	}
	t, err := readTexts(fs.args...)
	if err != nil {
		return err
	}
	m := merge.Three(t[1], t[0], t[2], *algorithm)
	answers := resolve.Solve(m, *name, *level)
	result, open := m.Write(*style, resolve.Decide(answers))
	if err := writeFile(fs.args[0], result.String()); err != nil {
		return err
	}
	r := report.Tell(*name, m, answers)
	for _, s := range r.Settled {
		if !s.Open {
			fmt.Fprintf(stderr, "seamline: %s:%d: %s %s\n", *name, s.Line, s.Rule, s.Title)
		}
	}
	for _, f := range r.Findings {
		fmt.Fprintf(stderr, "seamline: %s:%d: %s %s\n", *name, f.Line, f.Rule, f.Text)
	}
	return left(open)
}
