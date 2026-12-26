package merge

import (
	"fmt"
	"slices"
	"strings"

	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/text"
)

// Styles of conflicts in a file. They are those of git.
const (
	Plain  = "merge"  // both sides, without what they have in common
	Diff3  = "diff3"  // both sides and the base
	ZDiff3 = "zdiff3" // the same without common lines at the edges
)

// Styles lists them.
var Styles = []string{Plain, Diff3, ZDiff3}

// CheckStyle reports a style there is not.
func CheckStyle(s string) error {
	if !slices.Contains(Styles, s) {
		return fmt.Errorf("style %q is not %s", s, strings.Join(Styles, ", "))
	}
	return nil
}

// Format says how conflicts are written.
type Format struct {
	Style string
	// Width is the length of the markers; 0 is the usual 7.
	Width int
	// Names of the versions, which stand behind the markers.
	Base, Ours, Theirs string
}

// Decide returns the lines of a chunk that at least one side changed, or
// false to leave it as it is: a conflict stays open then. The number is the
// place of the chunk.
type Decide func(n int, c Chunk) ([]string, bool)

// Write puts the result together. Conflicts that are not decided stand
// between markers; it returns how many there are.
func (m *Merge) Write(f Format, decide Decide) (text.Text, int) {
	if f.Width <= 0 {
		f.Width = 7
	}
	pieces := m.pieces(f, decide)
	open := 0
	var out []string
	for _, p := range pieces {
		if !p.open {
			out = append(out, p.lines...)
			continue
		}
		open++
		mark := func(sign, name string) {
			out = append(out, strings.TrimRight(strings.Repeat(sign, f.Width)+" "+name, " "))
		}
		mark("<", f.Ours)
		out = append(out, p.lines...)
		if f.Style != Plain && !p.blind {
			mark("|", f.Base)
			out = append(out, p.base...)
		}
		mark("=", "")
		out = append(out, p.theirs...)
		mark(">", f.Theirs)
	}
	t := m.Form.With(out)
	if n := len(pieces); n > 0 && pieces[n-1].open {
		t.Open = false // the last marker is a line of its own
	}
	return t, open
}

// piece is a part of the result: lines, or both sides of a conflict.
type piece struct {
	open, blind         bool
	lines, base, theirs []string
	// even says that the lines are the same on both sides.
	even bool
}

func (m *Merge) pieces(f Format, decide Decide) []piece {
	var out []piece
	for n, c := range m.Chunks {
		if decide != nil && c.Kind != Same {
			if lines, ok := decide(n, c); ok {
				out = append(out, piece{lines: lines})
				continue
			}
		}
		if c.Kind != Conflict {
			out = append(out, piece{lines: m.Lines(c), even: c.Kind == Same || c.Kind == Both})
			continue
		}
		base, ours, theirs := m.Sides(c)
		p := piece{open: true, blind: c.Blind, lines: ours, base: base, theirs: theirs}
		switch f.Style {
		case ZDiff3:
			out = append(out, edges(p)...)
		case Diff3:
			out = append(out, p)
		default:
			out = append(out, split(p)...)
		}
	}
	if f.Style != Diff3 && f.Style != ZDiff3 {
		out = near(out)
	}
	return out
}

// edges takes common lines at both ends out of a conflict.
func edges(p piece) []piece {
	a, b := p.lines, p.theirs
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	k := 0
	for k < len(a)-n && k < len(b)-n && a[len(a)-1-k] == b[len(b)-1-k] {
		k++
	}
	head, tail := a[:n], a[len(a)-k:]
	p.lines, p.theirs = a[n:len(a)-k], b[n:len(b)-k]
	return []piece{{lines: head, even: true}, p, {lines: tail, even: true}}
}

// split makes several small conflicts of one, with what both sides have in
// common between them.
func split(p piece) []piece {
	if len(p.lines) == 0 || len(p.theirs) == 0 {
		return []piece{p}
	}
	var out []piece
	at := 0
	for _, e := range diff.Lines(p.lines, p.theirs, diff.Options{Algorithm: diff.Myers}) {
		out = append(out, piece{lines: p.lines[at:e.A0], even: true}, piece{open: true, lines: p.lines[e.A0:e.A1], theirs: p.theirs[e.B0:e.B1]})
		at = e.A1
	}
	return append(out, piece{lines: p.lines[at:], even: true})
}

// tight is how many common lines between two conflicts are not worth two
// more pairs of markers.
const tight = 3

// near joins conflicts that have hardly anything between them.
func near(in []piece) []piece {
	var out []piece
	var gap []string
	last := -1 // the conflict that the next one may join
	for _, p := range in {
		switch {
		case !p.open && !p.even:
			last = -1
		case !p.open:
			gap = append(gap, p.lines...)
		case last >= 0 && (len(gap) <= tight || diff.Letters(gap) == 0):
			q := &out[last]
			q.lines = slices.Concat(q.lines, gap, p.lines)
			q.theirs = slices.Concat(q.theirs, gap, p.theirs)
			out, gap = out[:last+1], nil
			continue
		default:
			last, gap = len(out), nil
		}
		out = append(out, p)
	}
	return out
}
