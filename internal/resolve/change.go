package resolve

import (
	"slices"
	"strings"

	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/text"
)

func init() {
	rule(Rule{
		ID: "SL111", Title: "One side has all of the other and more", Level: Likely,
		Why:     "Both sides wrote the same lines, and one of them went on. The longer version is taken.",
		Example: Example{"end\n", "log(a)\nlog(b)\n", "log(a)\n", "log(a)\nlog(b)\n"},
		solve: either(func(one, other []string) ([]string, bool) {
			n := len(other)
			return one, len(one) > n && diff.Letters(other) > 0 && (slices.Equal(one[:n], other) || slices.Equal(one[len(one)-n:], other))
		}),
	})
	rule(Rule{
		ID: "SL112", Title: "The changes are beside each other", Level: Likely,
		Why:     "Each side changed lines of its own; they only touch. Both changes are made.",
		Example: Example{"width = 1\nheight = 1\n", "width = 2\nheight = 1\n", "width = 1\nheight = 3\n", "width = 2\nheight = 3\n"},
		solve:   beside,
	})
	rule(Rule{
		ID: "SL114", Title: "The sides changed different words of a line", Level: Likely,
		Why:     "Compared word by word the changes do not touch. Both are made.",
		Example: Example{"open(path, 10, false)\n", "open(name, 10, false)\n", "open(path, 10, true)\n", "open(name, 10, true)\n"},
		solve:   byWords,
	})
}

// beside makes the changes of both sides, unless they change the same line
// or put lines in at the same place.
func beside(c *Conflict) ([]string, bool) {
	us, them := c.changes()
	if c.Blind || len(us) == 0 || len(them) == 0 {
		return nil, false
	}
	var out []string
	at := 0
	for len(us)+len(them) > 0 {
		var e diff.Edit
		side := c.Ours
		switch {
		case len(them) == 0 || len(us) > 0 && before(us[0], them[0]):
			e, us = us[0], us[1:]
		case len(us) == 0 || before(them[0], us[0]):
			e, them, side = them[0], them[1:], c.Theirs
		default:
			return nil, false
		}
		out = append(append(out, c.Base[at:e.A0]...), side[e.B0:e.B1]...)
		at = e.A1
	}
	return append(out, c.Base[at:]...), true
}

// before says that an edit is clearly in front of another.
func before(a, b diff.Edit) bool {
	samePlace := a.A0 == a.A1 && b.A0 == b.A1 && a.A0 == b.A0 // both put lines in
	return a.A1 <= b.A0 && !samePlace
}

func byWords(c *Conflict) ([]string, bool) {
	if c.Blind || len(c.Base) != len(c.Ours) || len(c.Base) != len(c.Theirs) || len(c.Base) == 0 {
		return nil, false
	}
	out := make([]string, len(c.Base))
	for i, base := range c.Base {
		switch ours, theirs := c.Ours[i], c.Theirs[i]; {
		case ours == theirs || theirs == base:
			out[i] = ours
		case ours == base:
			out[i] = theirs
		default:
			if diff.Like(base, ours) < 0.5 || diff.Like(base, theirs) < 0.5 {
				return nil, false
			}
			words := func(s string) text.Text { return text.Text{Lines: diff.Words(s)} }
			m := merge.Three(words(base), words(ours), words(theirs), diff.Myers)
			if len(m.Conflicts()) > 0 {
				return nil, false
			}
			t, _ := m.Write(merge.Format{}, nil)
			out[i] = strings.Join(t.Lines, "")
		}
	}
	return out, true
}
