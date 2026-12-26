package resolve

import "strings"

func trimEnd(s string) string { return strings.TrimRight(s, " \t\r") }

func loose(s string) string { return strings.Join(strings.Fields(s), " ") }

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
	rule(Rule{
		ID: "SL103", Title: "One side only indented the lines anew", Level: Sure,
		Why:     "The lines of the other side are taken and get the same indentation. All lines have to move by the same blanks.",
		Example: Example{"load()\nrun()\n", "    load()\n    run()\n", "load()\nrun(fast)\n", "    load()\n    run(fast)\n"},
		solve: func(c *Conflict) ([]string, bool) {
			return either(func(one, other []string) ([]string, bool) {
				if c.Blind {
					return nil, false
				}
				more, less, ok := shift(c.Base, one)
				if !ok {
					return nil, false
				}
				return indent(other, more, less)
			})(c)
		},
	})
	rule(Rule{
		ID: "SL104", Title: "The sides differ in blanks only", Level: Likely,
		Why:     "Both sides wrote the same words with other blanks between them. Ours is taken; a formatter may have another opinion.",
		Example: Example{"f(a)\n", "f(a, b)\n", "f(a,  b)\n", "f(a, b)\n"},
		solve: func(c *Conflict) ([]string, bool) {
			return c.Ours, equal(c.Ours, c.Theirs, loose)
		},
	})
}

// shift returns the blanks that were put before each line or taken away
// there.
func shift(from, to []string) (more, less string, ok bool) {
	if len(from) != len(to) {
		return "", "", false
	}
	found := false
	for i, l := range from {
		if blank(l) && blank(to[i]) {
			continue
		}
		var m, s string
		if p, ok := strings.CutSuffix(to[i], l); ok && blank(p) {
			m = p
		} else if p, ok := strings.CutSuffix(l, to[i]); ok && blank(p) {
			s = p
		} else {
			return "", "", false
		}
		if found && (m != more || s != less) {
			return "", "", false
		}
		more, less, found = m, s, true
	}
	return more, less, more+less != ""
}

func indent(lines []string, more, less string) ([]string, bool) {
	out := make([]string, len(lines))
	for i, l := range lines {
		if blank(l) {
			out[i] = l
			continue
		}
		rest, ok := strings.CutPrefix(l, less)
		if !ok {
			return nil, false
		}
		out[i] = more + rest
	}
	return out, len(lines) > 0
}
