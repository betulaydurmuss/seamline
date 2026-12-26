package resolve

import (
	"regexp"
	"slices"
	"strings"

	"github.com/betulaydurmuss/seamline/internal/merge"
)

func init() {
	rule(Rule{
		ID: "SL121", Title: "Both sides changed the imports", Level: Likely,
		Why:     "The order of imports hardly ever matters. What either side added is added, what either side removed is gone, and a sorted list stays sorted.",
		Example: Example{"import fs\n", "import fs\nimport net\n", "import fs\nimport log\n", "import fs\nimport log\nimport net\n"},
		solve: func(c *Conflict) ([]string, bool) {
			return union(c, func(l string) (string, bool) { return strings.TrimSpace(l), importLine.MatchString(l) })
		},
	})
}

var importLine = regexp.MustCompile(`^\s*(import\s+[^(\s].*|from\s+\S+\s+import\s.*|#\s*include\s.*|using\s+[\w.:=\s]+;|(pub\s+)?use\s+[\w:{}*,\s]+;|require\s*\(?['"].*|const\s.*=\s*require\(.*|([\w.]+\s+)?"[\w./-]+/[\w./-]+")\s*$`)

// sorted says whether the list is in order on both sides, together with the
// entries around the conflict. Without those there is no telling.
func (c *Conflict) sorted(named func(string) (string, bool)) bool {
	if c.file == nil {
		return false
	}
	k := c.file.Chunks[c.at]
	check := func(lines []string, s merge.Span) bool {
		from, to := s.From, s.To
		for from > 0 && is(lines[from-1], named) {
			from--
		}
		for to < len(lines) && is(lines[to], named) {
			to++
		}
		return to-from > s.Len() && slices.IsSorted(lines[from:to])
	}
	return check(c.file.Ours.Lines, k.Ours) && check(c.file.Theirs.Lines, k.Theirs)
}

func is(line string, named func(string) (string, bool)) bool {
	_, ok := named(line)
	return ok
}

// union merges two lists whose lines all have a name.
func union(c *Conflict, named func(string) (string, bool)) ([]string, bool) {
	if c.Blind || len(c.Ours) == 0 || len(c.Theirs) == 0 {
		return nil, false
	}
	read := func(lines []string) (map[string]string, bool) {
		m := map[string]string{}
		for _, l := range lines {
			n, ok := named(l)
			if _, twice := m[n]; !ok || twice {
				return nil, false
			}
			m[n] = l
		}
		return m, true
	}
	base, ok0 := read(c.Base)
	ours, ok1 := read(c.Ours)
	theirs, ok2 := read(c.Theirs)
	if !ok0 || !ok1 || !ok2 {
		return nil, false
	}
	var out []string
	for _, l := range c.Ours {
		n, _ := named(l)
		b, inBase := base[n]
		t, inTheirs := theirs[n]
		switch {
		case !inTheirs && inBase && b != l:
			return nil, false // one side changed what the other removed
		case !inTheirs && inBase:
			continue
		case !inTheirs || t == l || inBase && t == b:
			out = append(out, l)
		case inBase && l == b:
			out = append(out, t)
		default:
			return nil, false // two values
		}
	}
	more := out
	for _, l := range c.Theirs {
		n, _ := named(l)
		if _, ok := ours[n]; ok {
			continue
		}
		if b, ok := base[n]; ok {
			if b != l {
				return nil, false
			}
			continue
		}
		more = append(more, l)
	}
	if c.sorted(named) {
		slices.Sort(more)
	}
	return more, true
}
