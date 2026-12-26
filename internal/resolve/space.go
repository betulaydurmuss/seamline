package resolve

import "strings"

func trimEnd(s string) string { return strings.TrimRight(s, " \t\r") }

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func init() {
	rule(Rule{
		ID: "SL101", Title: "Only blanks at the ends of lines differ", Level: Sure,
		Why:     "Both sides wrote the same. Blanks that nobody sees are left out.",
		Example: Example{"a = 1\n", "a = 2  \n", "a = 2\n", "a = 2\n"},
		solve: func(c *Conflict) ([]string, bool) {
			if !equal(c.Ours, c.Theirs, trimEnd) {
				return nil, false
			}
			out := make([]string, len(c.Ours))
			for i := range out {
				if out[i] = c.Ours[i]; len(c.Theirs[i]) < len(out[i]) {
					out[i] = c.Theirs[i]
				}
			}
			return out, true
		},
	})
	rule(Rule{
		ID: "SL102", Title: "One side only touched blanks at the ends of lines", Level: Sure,
		Why:     "The other side changed what the lines say, so its lines are taken.",
		Example: Example{"a = 1  \n", "a = 1\n", "a = 2  \n", "a = 2  \n"},
		solve: func(c *Conflict) ([]string, bool) {
			return either(func(one, other []string) ([]string, bool) {
				return other, !c.Blind && equal(c.Base, one, trimEnd)
			})(c)
		},
	})
}
