package resolve

import (
	"regexp"
	"strconv"
	"strings"
)

func init() {
	rule(Rule{
		ID: "SL131", Title: "Both sides raised a version", Level: Likely,
		Why:     "The lines are the same but for version numbers, and both sides went up. The higher number is taken.",
		Example: Example{"image: web:1.4.0\n", "image: web:1.5.0\n", "image: web:1.4.2\n", "image: web:1.5.0\n"},
		solve:   higher,
	})
}

var version = regexp.MustCompile(`\d+(?:\.\d+)+`)

func higher(c *Conflict) ([]string, bool) {
	if c.Blind || len(c.Ours) != len(c.Theirs) || len(c.Base) != len(c.Ours) {
		return nil, false
	}
	out := make([]string, len(c.Ours))
	found := false
	for i, ours := range c.Ours {
		theirs, base := c.Theirs[i], c.Base[i]
		switch {
		case ours == theirs || theirs == base:
			out[i] = ours
			continue
		case ours == base:
			out[i] = theirs
			continue
		}
		b, o, t := version.FindAllString(base, -1), version.FindAllString(ours, -1), version.FindAllString(theirs, -1)
		rest := version.ReplaceAllString(ours, "#")
		if len(o) != 1 || len(t) != 1 || len(b) != 1 || rest != version.ReplaceAllString(theirs, "#") || rest != version.ReplaceAllString(base, "#") {
			return nil, false
		}
		if order(o[0], b[0]) < 0 || order(t[0], b[0]) < 0 {
			return nil, false // somebody went back on purpose
		}
		if out[i] = ours; order(t[0], o[0]) > 0 {
			out[i] = theirs
		}
		found = true
	}
	return out, found
}

// order compares two versions number by number.
func order(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(x), len(y)) {
		var n, m int
		if i < len(x) {
			n, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			m, _ = strconv.Atoi(y[i])
		}
		if n != m {
			return n - m
		}
	}
	return 0
}
