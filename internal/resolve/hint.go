package resolve

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/betulaydurmuss/seamline/internal/diff"
)

// Hint tells what a conflict is about when no rule can settle it.
type Hint struct {
	Rule string `json:"rule"`
	Text string `json:"text"`
}

// Hints returns what there is to say about a conflict.
func Hints(c *Conflict) []Hint {
	out := []Hint{}
	for _, f := range []func(*Conflict) *Hint{lockFile, moved, deleted} {
		if h := f(c); h != nil {
			out = append(out, *h)
		}
	}
	return out
}

var lockFiles = []string{"package-lock.json", "yarn.lock", "pnpm-lock.yaml", "go.sum", "Cargo.lock", "poetry.lock", "composer.lock", "Gemfile.lock"}

func lockFile(c *Conflict) *Hint {
	if n := path.Base(c.Name); slices.Contains(lockFiles, n) {
		return &Hint{"SL201", "A tool writes " + n + ". Merge the file it is made from, take either side here, and run the tool again."}
	}
	return nil
}

// moved finds the lines of the base at another place of the side that took
// them out.
func moved(c *Conflict) *Hint {
	if c.Blind || c.file == nil || len(c.Base) < 2 || diff.Letters(c.Base) < 12 {
		return nil
	}
	look := func(side, other string, now, file []string, from, to int) *Hint {
		if len(now) >= len(c.Base) {
			return nil
		}
		for i := 0; i+len(c.Base) <= len(file); i++ {
			if i < to && i+len(c.Base) > from {
				continue
			}
			if equal(file[i:i+len(c.Base)], c.Base, strings.TrimSpace) {
				return &Hint{"SL202", fmt.Sprintf("%s moved these lines to line %d. What %s changed belongs there.", side, i+1, other)}
			}
		}
		return nil
	}
	k := c.file.Chunks[c.at]
	if h := look("Ours", "theirs", c.Ours, c.file.Ours.Lines, k.Ours.From, k.Ours.To); h != nil {
		return h
	}
	return look("Theirs", "ours", c.Theirs, c.file.Theirs.Lines, k.Theirs.From, k.Theirs.To)
}

func deleted(c *Conflict) *Hint {
	if c.Blind || len(c.Base) == 0 {
		return nil
	}
	switch {
	case len(c.Ours) == 0:
		return &Hint{"SL203", "Ours removed these lines while theirs changed them. Find out whether the change is still needed somewhere."}
	case len(c.Theirs) == 0:
		return &Hint{"SL203", "Theirs removed these lines while ours changed them. Find out whether the change is still needed somewhere."}
	}
	return nil
}
