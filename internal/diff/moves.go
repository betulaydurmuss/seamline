package diff

import (
	"strings"
	"unicode"
)

// Move says that lines were taken out at one place and put in at another.
// Their indentation may have changed.
type Move Edit

// A block has to be this large to be found again: fewer lines, or less text
// in them, are equal by chance.
const (
	moveLines   = 3
	moveLetters = 30
)

// Moves finds blocks among the removed lines that are among the added ones.
func Moves(a, b []string, edits []Edit) []Move {
	added := map[string][]int{}
	inB := make([]int, len(b)) // the edit that added a line, from 1
	for n, e := range edits {
		for j := e.B0; j < e.B1; j++ {
			inB[j] = n + 1
			if k := strings.TrimSpace(b[j]); k != "" {
				added[k] = append(added[k], j)
			}
		}
	}
	taken := make([]bool, len(b))
	var out []Move
	for _, e := range edits {
		for i := e.A0; i < e.A1; {
			var best Move
			at := added[strings.TrimSpace(a[i])]
			if len(at) > often {
				at = nil
			}
			for _, j := range at {
				m := Move{i, i, j, j}
				for m.A1 < e.A1 && m.B1 < len(b) && inB[m.B1] == inB[j] && !taken[m.B1] && strings.TrimSpace(a[m.A1]) == strings.TrimSpace(b[m.B1]) {
					m.A1++
					m.B1++
				}
				if m.A1-m.A0 > best.A1-best.A0 {
					best = m
				}
			}
			if best.A1-best.A0 < moveLines || Letters(a[best.A0:best.A1]) < moveLetters {
				i++
				continue
			}
			for j := best.B0; j < best.B1; j++ {
				taken[j] = true
			}
			out = append(out, best)
			i = best.A1
		}
	}
	return out
}

// Letters counts the letters and digits of some lines.
func Letters(lines []string) int {
	n := 0
	for _, l := range lines {
		for _, r := range l {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				n++
			}
		}
	}
	return n
}
