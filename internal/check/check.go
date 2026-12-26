// Package check looks at a merged file for what went wrong without a
// conflict: every line has its place, and yet the parts do not fit.
package check

import (
	"cmp"
	"slices"

	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/text"
)

// Note describes a check.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Why   string `json:"why"`
	find  func(*file) []Finding
}

// Finding is something to look at.
type Finding struct {
	Rule string `json:"rule"`
	Line int    `json:"line"` // of the result, from 1
	Text string `json:"text"`
}

type file struct {
	name string
	*merge.Merge
	result text.Text
}

var notes []Note

func note(n Note) {
	notes = append(notes, n)
	slices.SortFunc(notes, func(a, b Note) int { return cmp.Compare(a.ID, b.ID) })
}

// Notes lists the checks.
func Notes() []Note { return slices.Clone(notes) }

// Run looks at the result of a merge.
func Run(name string, m *merge.Merge, result text.Text) []Finding {
	f := &file{name, m, result}
	out := []Finding{}
	for _, n := range notes {
		for _, x := range n.find(f) {
			x.Rule = n.ID
			out = append(out, x)
		}
	}
	slices.SortStableFunc(out, func(a, b Finding) int { return cmp.Compare(a.Line, b.Line) })
	return out
}

func init() {
	note(Note{ID: "SL301", Title: "A marker was left behind", Why: "A line that starts or ends a conflict is still in the file.", find: func(f *file) []Finding {
		var out []Finding
		for i, l := range f.result.Lines {
			if merge.Marked(l) && !slices.Contains(f.Ours.Lines, l) && !slices.Contains(f.Theirs.Lines, l) {
				out = append(out, Finding{Line: i + 1, Text: "a line of a conflict is still here"})
			}
		}
		return out
	}})
}
