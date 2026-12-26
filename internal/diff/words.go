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
