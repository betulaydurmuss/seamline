package check

import (
	"fmt"
	"strings"

	"github.com/betulaydurmuss/seamline/internal/diff"
)

func init() {
	note(Note{ID: "SL302", Title: "A bracket has no partner", Why: "On both sides the brackets of the file add up, in the result they do not. A line that closes a block was probably merged away or is there twice.", find: brackets})
	note(Note{ID: "SL303", Title: "A line is there more often than on either side", Why: "Both sides added the same line at different places. If it defines something, it does so twice now.", find: twice})
}

const opening, closing = "([{", ")]}"

// balance returns how many brackets of each sort stay open.
func balance(lines []string) (open [3]int) {
	for _, l := range lines {
		for _, r := range l {
			if i := strings.IndexRune(opening, r); i >= 0 {
				open[i]++
			} else if i := strings.IndexRune(closing, r); i >= 0 {
				open[i]--
			}
		}
	}
	return open
}

func brackets(f *file) []Finding {
	ours, theirs, now := balance(f.Ours.Lines), balance(f.Theirs.Lines), balance(f.result.Lines)
	var out []Finding
	for i, n := range now {
		if n == 0 || ours[i] != 0 || theirs[i] != 0 {
			continue
		}
		many, sign := "opens", opening[i]
		if n < 0 {
			many, sign = "closes", closing[i]
		}
		out = append(out, Finding{Line: odd(f.result.Lines, opening[i], closing[i], n > 0), Text: fmt.Sprintf("%c %s without a partner; both sides add up", sign, many)})
	}
	return out
}

// odd returns the line of a bracket without a partner.
func odd(lines []string, open, shut byte, opens bool) int {
	var at []int
	for i, l := range lines {
		for j := range len(l) {
			switch l[j] {
			case open:
				at = append(at, i+1)
			case shut:
				if len(at) == 0 {
					if !opens {
						return i + 1
					}
					continue
				}
				at = at[:len(at)-1]
			}
		}
	}
	if len(at) > 0 {
		return at[0]
	}
	return len(lines)
}

// long is how many letters a line needs to be more than a common phrase.
const long = 12

func count(lines []string) map[string]int {
	n := map[string]int{}
	for _, l := range lines {
		n[strings.TrimSpace(l)]++
	}
	return n
}

func twice(f *file) []Finding {
	ours, theirs := count(f.Ours.Lines), count(f.Theirs.Lines)
	seen := map[string]int{}
	var out []Finding
	for i, l := range f.result.Lines {
		k := strings.TrimSpace(l)
		if seen[k]++; seen[k] > max(ours[k], theirs[k], 1) && diff.Letters([]string{k}) >= long {
			if n := len(out); n > 0 && out[n-1].Line == i {
				out[n-1].Line = i + 1 // one finding for a whole block
				continue
			}
			out = append(out, Finding{Line: i + 1, Text: "this line is here once more than on either side"})
		}
	}
	return out
}
