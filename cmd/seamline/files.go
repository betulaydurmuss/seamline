package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/report"
	"github.com/betulaydurmuss/seamline/internal/resolve"
	"github.com/betulaydurmuss/seamline/internal/text"
)

func readText(path string) (text.Text, error) {
	f, err := os.Open(path) //nolint:gosec // it was named on the command line
	if err != nil {
		return text.Text{}, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, text.MaxSize+1))
	if err != nil {
		return text.Text{}, err
	}
	t, err := text.Read(data)
	if err != nil {
		return t, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

// readTexts reads the files of a command.
func readTexts(paths ...string) ([]text.Text, error) {
	out := make([]text.Text, len(paths))
	for i, p := range paths {
		var err error
		if out[i], err = readText(p); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// writeFile replaces a file; one that is there keeps its rights.
func writeFile(path string, data string) error {
	return os.WriteFile(path, []byte(data), 0o644) //nolint:gosec // sources can be read by others
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// want checks how many arguments there are.
func (f *flags) want(n int, what string) error {
	if len(f.args) != n {
		return errors.New("give " + what)
	}
	return nil
}

func (f *flags) format() *string {
	format := report.Table
	f.Func("format", "table, json or markdown (default table)", func(v string) error {
		format = v
		return report.CheckFormat(v)
	})
	return &format
}

func (f *flags) algorithm() *string {
	name := diff.Histogram
	f.Func("algorithm", "histogram, patience or myers (default histogram)", func(v string) error {
		name = v
		return diff.CheckAlgorithm(v)
	})
	return &name
}

// auto says how far the rules may go.
func (f *flags) auto(level resolve.Level) *resolve.Level {
	f.Func("auto", "conflicts that rules may settle: none, sure or likely (default "+level.String()+")", func(v string) (err error) {
		level, err = resolve.ParseLevel(v)
		return err
	})
	return &level
}

func base(path string) string { return filepath.ToSlash(filepath.Base(path)) }
