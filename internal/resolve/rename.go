package resolve

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/betulaydurmuss/seamline/internal/diff"
)

func init() {
	rule(Rule{
		ID: "SL113", Title: "One side only renamed something", Level: Likely,
		Why:     "One side gave names another spelling, everywhere in the file. The lines of the other side are taken with the new names.",
		Example: Example{"sum := add(cnt)\nreturn cnt\n", "sum := add(count)\nreturn count\n", "sum := add(cnt, cnt)\nreturn cnt\n", "sum := add(count, count)\nreturn count\n"},
		solve: func(c *Conflict) ([]string, bool) {
			if c.Blind || c.file == nil {
				return nil, false
			}
			if names := renamed(c.Base, c.Ours, c.file.Base.Lines, c.file.Ours.Lines); names != nil {
				return spell(c.Theirs, names), true
			}
			if names := renamed(c.Base, c.Theirs, c.file.Base.Lines, c.file.Theirs.Lines); names != nil {
				return spell(c.Ours, names), true
			}
			return nil, false
		},
	})
}

func name(word string) bool {
	r, _ := utf8.DecodeRuneInString(word)
	return r == '_' || unicode.IsLetter(r)
}

// renamed returns the old and new names if that is all that changed, and
// if the file has none of the old ones left.
func renamed(base, now, from, to []string) map[string]string {
	a, b := diff.Words(strings.Join(base, "\n")), diff.Words(strings.Join(now, "\n"))
	if len(a) != len(b) {
		return nil
	}
	names, old := map[string]string{}, map[string]string{}
	for i, w := range a {
		if w == b[i] {
			continue
		}
		if !name(w) || !name(b[i]) || names[w] != "" && names[w] != b[i] || old[b[i]] != "" && old[b[i]] != w {
			return nil
		}
		names[w], old[b[i]] = b[i], w
	}
	before, after := uses(from, names), uses(to, names)
	for w := range names {
		// A word that was there once may have been replaced by another one.
		if before[w] < 2 || after[w] > 0 {
			return nil
		}
	}
	if len(names) == 0 {
		return nil
	}
	return names
}

// uses counts the words of a file that have a new name.
func uses(lines []string, names map[string]string) map[string]int {
	n := map[string]int{}
	for _, l := range lines {
		for _, w := range diff.Words(l) {
			if names[w] != "" {
				n[w]++
			}
		}
	}
	return n
}

func spell(lines []string, names map[string]string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		words := diff.Words(l)
		for j, w := range words {
			if n := names[w]; n != "" {
				words[j] = n
			}
		}
		out[i] = strings.Join(words, "")
	}
	return out
}
