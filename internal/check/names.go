package check

import (
	"fmt"
	"strings"
)

func init() {
	note(Note{ID: "SL302", Title: "A bracket has no partner", Why: "On both sides the brackets of the file add up, in the result they do not. A line that closes a block was probably merged away or is there twice.", find: brackets})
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
