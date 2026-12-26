// Package diff finds what changed between two lists of lines.
package diff

import (
	"fmt"
	"slices"
	"strings"
)

// Algorithms.
const (
	Myers     = "myers"
	Patience  = "patience"
	Histogram = "histogram"
)

// Algorithms lists them; the first one is used unless another is asked for.
var Algorithms = []string{Histogram, Patience, Myers}

// CheckAlgorithm reports an algorithm there is not.
func CheckAlgorithm(name string) error {
	if !slices.Contains(Algorithms, name) {
		return fmt.Errorf("algorithm %q is not %s", name, strings.Join(Algorithms, ", "))
	}
	return nil
}

// Edit says that the lines A0 to A1 of the old text became the lines B0 to
// B1 of the new one. Either may be empty.
type Edit struct {
	A0 int `json:"a0"`
	A1 int `json:"a1"`
	B0 int `json:"b0"`
	B1 int `json:"b1"`
}

// Options of Lines.
type Options struct {
	Algorithm string
	Space     string
}

// Lines compares two texts. The edits are in order and do not touch.
func Lines(a, b []string, opt Options) []Edit {
	edits := compare(numbers(a, b, opt), opt.Algorithm)
	return slide(edits, a, b, func(x, y string) bool { return key(x, opt.Space) == key(y, opt.Space) })
}

// pair is two texts as numbers, equal for equal lines, and what is known to
// have changed in them.
type pair struct {
	a, b       []int32
	inA, inB   []bool
	kinds      int
	fore, back []int
}

func numbers(a, b []string, opt Options) *pair {
	ids := make(map[string]int32, len(a))
	number := func(lines []string) []int32 {
		out := make([]int32, len(lines))
		for i, l := range lines {
			l = key(l, opt.Space)
			id, ok := ids[l]
			if !ok {
				id = int32(len(ids)) //nolint:gosec // a file has fewer lines
				ids[l] = id
			}
			out[i] = id
		}
		return out
	}
	p := &pair{a: number(a), b: number(b), inA: make([]bool, len(a)), inB: make([]bool, len(b))}
	p.kinds = len(ids)
	return p
}

func compare(p *pair, algorithm string) []Edit {
	whole := area{0, len(p.a), 0, len(p.b)}
	switch algorithm {
	case Myers:
		p.myers(whole)
	case Patience:
		p.patience(whole, 0)
	default:
		p.histogram(whole, 0)
	}
	return p.edits()
}

// edits reads the marks of changed lines.
func (p *pair) edits() []Edit {
	var out []Edit
	for i, j := 0, 0; i < len(p.a) || j < len(p.b); {
		e := Edit{A0: i, B0: j}
		for i < len(p.a) && p.inA[i] {
			i++
		}
		for j < len(p.b) && p.inB[j] {
			j++
		}
		if e.A1, e.B1 = i, j; e.A0 != e.A1 || e.B0 != e.B1 {
			out = append(out, e)
		}
		if i < len(p.a) && j < len(p.b) {
			i++
			j++
		}
	}
	return out
}

// area is a part of both texts.
type area struct{ a0, a1, b0, b1 int }

func (r area) empty() bool { return r.a0 == r.a1 || r.b0 == r.b1 }

// trim leaves out what is equal at both ends.
func (p *pair) trim(r area) area {
	for !r.empty() && p.a[r.a0] == p.b[r.b0] {
		r.a0++
		r.b0++
	}
	for !r.empty() && p.a[r.a1-1] == p.b[r.b1-1] {
		r.a1--
		r.b1--
	}
	return r
}

// mark says that nothing of an area is in both texts.
func (p *pair) mark(r area) {
	for i := r.a0; i < r.a1; i++ {
		p.inA[i] = true
	}
	for j := r.b0; j < r.b1; j++ {
		p.inB[j] = true
	}
}

// Count returns how many lines were added and removed.
func Count(edits []Edit) (added, removed int) {
	for _, e := range edits {
		added += e.B1 - e.B0
		removed += e.A1 - e.A0
	}
	return added, removed
}
