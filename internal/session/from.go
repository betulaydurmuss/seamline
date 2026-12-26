package session

import (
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
