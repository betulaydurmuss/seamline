// Package resolve settles conflicts for which there is a reason to prefer
// one outcome, and says what the reason is.
package resolve

import (
	"fmt"
	"slices"
	"sort"

	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/merge"
)

// Level says how far a rule can be trusted.
type Level int

// Levels.
const (
	Never  Level = iota // no rule at all
	Sure                // nothing that either side meant is lost
	Likely              // what most people would do; look at it
	Ask                 // one way to do it among others
)

var levels = []string{"none", "sure", "likely", "ask"}

func (l Level) String() string { return levels[l] }

// MarshalText writes the name.
func (l Level) MarshalText() ([]byte, error) { return []byte(l.String()), nil }

// ParseLevel reads how far rules may go on their own.
func ParseLevel(s string) (Level, error) {
	if i := slices.Index(levels[:Ask], s); i >= 0 {
		return Level(i), nil
	}
	return Never, fmt.Errorf("level %q is not none, sure or likely", s)
}

// Example shows a rule at work.
type Example struct {
	Base   string `json:"base"`
	Ours   string `json:"ours"`
	Theirs string `json:"theirs"`
	Result string `json:"result"`
}

// Rule settles one sort of conflict.
type Rule struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Why     string  `json:"why"`
	Level   Level   `json:"level"`
	Example Example `json:"example"`
	solve   func(c *Conflict) ([]string, bool)
}

var rules []Rule

func rule(r Rule) {
	rules = append(rules, r)
	sort.Slice(rules, func(i, j int) bool { return rules[i].ID < rules[j].ID })
}

// Rules lists them.
func Rules() []Rule { return slices.Clone(rules) }

// Conflict is one conflict of a file.
type Conflict struct {
	Name               string
	Base, Ours, Theirs []string
	// Blind says that the base is not known.
	Blind bool
	file  *merge.Merge
	at    int
}

// Of returns the conflict in a chunk of a file.
func Of(m *merge.Merge, n int, name string) *Conflict {
	c := &Conflict{Name: name, Blind: m.Chunks[n].Blind, file: m, at: n}
	c.Base, c.Ours, c.Theirs = m.Sides(m.Chunks[n])
	return c
}

// Answer is what a rule makes of a conflict.
type Answer struct {
	Rule  string   `json:"rule"`
	Title string   `json:"title"`
	Level Level    `json:"level"`
	Lines []string `json:"lines"`
}

// Offers returns what the rules make of a conflict, the most trusted one
// first and each outcome once.
func Offers(c *Conflict) []Answer {
	out := []Answer{}
	for level := Sure; level <= Ask; level++ {
		for _, r := range rules {
			if r.Level != level {
				continue
			}
			lines, ok := r.solve(c)
			if ok && !slices.ContainsFunc(out, func(a Answer) bool { return slices.Equal(a.Lines, lines) }) {
				out = append(out, Answer{r.ID, r.Title, r.Level, append([]string{}, lines...)})
			}
		}
	}
	return out
}

// Solve settles the conflicts of a file as far as the level permits. The
// answers are kept by the place of the chunk.
func Solve(m *merge.Merge, name string, level Level) map[int]Answer {
	out := map[int]Answer{}
	for _, n := range m.Conflicts() {
		if as := Offers(Of(m, n, name)); len(as) > 0 && as[0].Level <= level {
			out[n] = as[0]
		}
	}
	return out
}

// Decide hands answers to the writer of a merge.
func Decide(answers map[int]Answer) merge.Decide {
	return func(n int, _ merge.Chunk) ([]string, bool) {
		a, ok := answers[n]
		return a.Lines, ok
	}
}

// changes compares the base with both sides.
func (c *Conflict) changes() (ours, theirs []diff.Edit) {
	return diff.Lines(c.Base, c.Ours, diff.Options{}), diff.Lines(c.Base, c.Theirs, diff.Options{})
}

// either tries a rule for ours and theirs, and the other way round.
func either(f func(one, other []string) ([]string, bool)) func(*Conflict) ([]string, bool) {
	return func(c *Conflict) ([]string, bool) {
		if out, ok := f(c.Ours, c.Theirs); ok {
			return out, true
		}
		return f(c.Theirs, c.Ours)
	}
}

func equal(a, b []string, f func(string) string) bool {
	return slices.EqualFunc(a, b, func(x, y string) bool { return f(x) == f(y) })
}
