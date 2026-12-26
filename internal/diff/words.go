package diff

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Words cuts a text into names and numbers, runs of blanks, and single
// other characters. A number keeps its points: half of a version is none.
func Words(s string) []string {
	var out []string
	last := 0
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		k := class(r)
		if r == '.' && i > 0 && digit(s[i-1]) && digit(out[len(out)-1][0]) && i+1 < len(s) && digit(s[i+1]) {
			k = 1
		}
		if i > 0 && (k == 0 || k != last) || i == 0 {
			out = append(out, s[i:i+n])
			last = k
		} else {
			out[len(out)-1] += s[i : i+n]
		}
		i += n
	}
	return out
}

func digit(c byte) bool { return '0' <= c && c <= '9' }

// class tells the characters of names from blanks and from all others.
func class(r rune) int {
	switch {
	case r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
		return 1
	case r == ' ' || r == '\t':
		return 2
	}
	return 0
}

// Part is a piece of a line that changed or did not.
type Part struct {
	Text    string `json:"text"`
	Changed bool   `json:"changed,omitempty"`
}

// Inside compares two lines word by word. If they have next to nothing in
// common each is one changed part.
func Inside(a, b string) (old, now []Part) {
	x, y := Words(a), Words(b)
	edits := compare(numbers(x, y, Options{}), Myers)
	kept := 0
	at := 0
	for _, e := range append(edits, Edit{A0: len(x)}) {
		for _, w := range x[at:e.A0] {
			kept += len(strings.TrimSpace(w))
		}
		at = e.A1
	}
	if 4*kept < min(len(strings.TrimSpace(a)), len(strings.TrimSpace(b))) {
		return []Part{{a, true}}, []Part{{b, true}}
	}
	return parts(x, edits, func(e Edit) (int, int) { return e.A0, e.A1 }), parts(y, edits, func(e Edit) (int, int) { return e.B0, e.B1 })
}

func parts(words []string, edits []Edit, side func(Edit) (int, int)) []Part {
	var out []Part
	add := func(from, to int, changed bool) {
		if from < to {
			out = append(out, Part{strings.Join(words[from:to], ""), changed})
		}
	}
	at := 0
	for _, e := range edits {
		from, to := side(e)
		add(at, from, false)
		add(from, to, true)
		at = to
	}
	add(at, len(words), false)
	return out
}

// Like says how much two lines have in common, from 0 to 1.
func Like(a, b string) float64 {
	if a == b {
		return 1
	}
	have := map[string]int{}
	size, common := 0, 0
	for _, w := range Words(a) {
		if n := len(strings.TrimSpace(w)); n > 0 {
			have[w]++
			size += n
		}
	}
	for _, w := range Words(b) {
		if n := len(strings.TrimSpace(w)); n > 0 {
			size += n
			if have[w] > 0 {
				have[w]--
				common += 2 * n
			}
		}
	}
	if size == 0 {
		return 1
	}
	return float64(common) / float64(size)
}

// maxPairs bounds the table of Pairs.
const maxPairs = 40000

// Pairs sets the lines of a changed block side by side, those together that
// are alike. A place without a line is -1.
func Pairs(a, b []string) [][2]int {
	if len(a)*len(b) > maxPairs {
		return simple(len(a), len(b))
	}
	// best[i][j] is the most that a[i:] and b[j:] have in common.
	best := make([][]float64, len(a)+1)
	like := make([][]float64, len(a))
	best[len(a)] = make([]float64, len(b)+1)
	for i := len(a) - 1; i >= 0; i-- {
		best[i], like[i] = make([]float64, len(b)+1), make([]float64, len(b))
		for j := len(b) - 1; j >= 0; j-- {
			if like[i][j] = Like(a[i], b[j]); like[i][j] < 0.4 {
				like[i][j] = 0
			}
			best[i][j] = max(best[i+1][j], best[i][j+1], best[i+1][j+1]+like[i][j])
		}
	}
	var out [][2]int
	i, j := 0, 0
	from, onto := 0, 0
	fill := func() {
		for _, p := range simple(i-from, j-onto) {
			if p[0] >= 0 {
				p[0] += from
			}
			if p[1] >= 0 {
				p[1] += onto
			}
			out = append(out, p)
		}
	}
	for i < len(a) && j < len(b) {
		switch {
		case like[i][j] > 0 && best[i][j] == best[i+1][j+1]+like[i][j]:
			fill()
			out = append(out, [2]int{i, j})
			i++
			j++
			from, onto = i, j
		case best[i][j] == best[i+1][j]:
			i++
		case best[i][j] == best[i][j+1]:
			j++
		default:
			i++
			j++
		}
	}
	i, j = len(a), len(b)
	fill()
	return out
}

func simple(n, m int) [][2]int {
	var out [][2]int
	for i := range max(n, m) {
		p := [2]int{i, i}
		if i >= n {
			p[0] = -1
		}
		if i >= m {
			p[1] = -1
		}
		out = append(out, p)
	}
	return out
}
