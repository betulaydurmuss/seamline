// Package merge joins two versions of a text that come from the same base.
package merge

import (
	"slices"

	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/text"
)

// Kind says who changed a chunk.
type Kind string

// Kinds.
const (
	Same     Kind = "same"
	Ours     Kind = "ours"
	Theirs   Kind = "theirs"
	Both     Kind = "both" // in the same way
	Conflict Kind = "conflict"
)

// Span is a range of lines.
type Span struct {
	From int `json:"from"`
	To   int `json:"to"`
}

// Len is the number of lines.
func (s Span) Len() int { return s.To - s.From }

// Chunk is a part of all three versions. The chunks of a merge are in order
// and hold every line of each version once.
type Chunk struct {
	Kind   Kind `json:"kind"`
	Base   Span `json:"base"`
	Ours   Span `json:"ours"`
	Theirs Span `json:"theirs"`
	// Blind says that the base of a conflict is not known.
	Blind bool `json:"blind,omitempty"`
}

// Merge is three versions and what became of them.
type Merge struct {
	Base, Ours, Theirs text.Text
	Chunks             []Chunk
	// Form is how the result is written: line ends and the like.
	Form text.Text
}

// Three merges three versions.
func Three(base, ours, theirs text.Text, algorithm string) *Merge {
	opt := diff.Options{Algorithm: algorithm}
	return &Merge{
		Base: base, Ours: ours, Theirs: theirs,
		Chunks: chunks(base.Lines, ours.Lines, theirs.Lines, diff.Lines(base.Lines, ours.Lines, opt), diff.Lines(base.Lines, theirs.Lines, opt)),
		Form:   text.Blend(base, ours, theirs),
	}
}

// chunks walks through both lists of edits. Edits of the two sides that
// overlap or touch are one chunk: nobody can tell in which order lines
// belong that were changed right beside each other.
func chunks(base, ours, theirs []string, us, them []diff.Edit) []Chunk {
	var out []Chunk
	at, i, j := 0, 0, 0 // lines of base, ours and theirs that are done
	same := func(to int) {
		if n := to - at; n > 0 {
			out = append(out, Chunk{Kind: Same, Base: Span{at, to}, Ours: Span{i, i + n}, Theirs: Span{j, j + n}})
			at, i, j = to, i+n, j+n
		}
	}
	for len(us)+len(them) > 0 {
		from, to := 0, 0
		if len(them) == 0 || len(us) > 0 && us[0].A0 <= them[0].A0 {
			from, to = us[0].A0, us[0].A1
		} else {
			from, to = them[0].A0, them[0].A1
		}
		same(from)
		c := Chunk{Kind: Same}
		grewOurs, grewTheirs := 0, 0 // how much longer the side is than the base
		for more := true; more; {
			switch {
			case len(us) > 0 && us[0].A0 <= to:
				to, c.Kind = max(to, us[0].A1), add(c.Kind, Ours)
				grewOurs += us[0].B1 - us[0].B0 - us[0].A1 + us[0].A0
				us = us[1:]
			case len(them) > 0 && them[0].A0 <= to:
				to, c.Kind = max(to, them[0].A1), add(c.Kind, Theirs)
				grewTheirs += them[0].B1 - them[0].B0 - them[0].A1 + them[0].A0
				them = them[1:]
			default:
				more = false
			}
		}
		c.Base = Span{from, to}
		c.Ours = Span{i, i + to - from + grewOurs}
		c.Theirs = Span{j, j + to - from + grewTheirs}
		if c.Kind == Conflict && slices.Equal(ours[c.Ours.From:c.Ours.To], theirs[c.Theirs.From:c.Theirs.To]) {
			c.Kind = Both
		}
		at, i, j = to, c.Ours.To, c.Theirs.To
		out = append(out, c)
	}
	same(len(base))
	return out
}

func add(k, side Kind) Kind {
	if k == Same || k == side {
		return side
	}
	return Conflict
}

// Lines returns the lines of a chunk that need no decision.
func (m *Merge) Lines(c Chunk) []string {
	switch c.Kind {
	case Theirs:
		return m.Theirs.Lines[c.Theirs.From:c.Theirs.To]
	case Same, Ours, Both, Conflict:
	}
	return m.Ours.Lines[c.Ours.From:c.Ours.To]
}

// Conflicts returns the places of the conflicts among the chunks.
func (m *Merge) Conflicts() []int {
	var out []int
	for n, c := range m.Chunks {
		if c.Kind == Conflict {
			out = append(out, n)
		}
	}
	return out
}

// Sides returns the three versions of a chunk.
func (m *Merge) Sides(c Chunk) (base, ours, theirs []string) {
	return m.Base.Lines[c.Base.From:c.Base.To], m.Ours.Lines[c.Ours.From:c.Ours.To], m.Theirs.Lines[c.Theirs.From:c.Theirs.To]
}
