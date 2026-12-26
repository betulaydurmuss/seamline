package report

import (
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/betulaydurmuss/seamline/internal/check"
	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/resolve"
	"github.com/betulaydurmuss/seamline/internal/tree"
)

// Settled is a conflict and what became of it.
type Settled struct {
	Line   int              `json:"line"` // of ours, from 1
	Rule   string           `json:"rule,omitempty"`
	Title  string           `json:"title"`
	Open   bool             `json:"open"`
	Offers []resolve.Answer `json:"offers"`
	Hints  []resolve.Hint   `json:"hints"`
}

// Merged is what Merge writes.
type Merged struct {
	Name     string          `json:"name"`
	Changes  map[string]int  `json:"changes"`
	Settled  []Settled       `json:"conflicts"`
	Open     int             `json:"open"`
	Findings []check.Finding `json:"findings"`
}

// Tell sums a merge up. Findings are looked for when nothing is open.
func Tell(name string, m *merge.Merge, answers map[int]resolve.Answer) *Merged {
	r := &Merged{Name: name, Changes: map[string]int{}, Settled: []Settled{}, Findings: []check.Finding{}}
	for n, c := range m.Chunks {
		if c.Kind != merge.Same {
			r.Changes[string(c.Kind)]++
		}
		if c.Kind != merge.Conflict {
			continue
		}
		k := resolve.Of(m, n, name)
		s := Settled{Line: c.Ours.From + 1, Offers: resolve.Offers(k), Hints: resolve.Hints(k)}
		if a, ok := answers[n]; ok {
			s.Rule, s.Title = a.Rule, a.Title
		} else {
			s.Open, s.Title = true, "Both sides changed this"
			r.Open++
		}
		r.Settled = append(r.Settled, s)
	}
	if r.Open == 0 {
		out, _ := m.Write(merge.Format{}, resolve.Decide(answers))
		r.Findings = check.Run(name, m, out)
	}
	return r
}

// Merge writes what happened in a merge.
func Merge(w io.Writer, format string, r *Merged) error {
	if format == JSON {
		return writeJSON(w, r)
	}
	var b strings.Builder
	heading(&b, format, 2, r.Name)
	var kinds []string
	for k := range r.Changes {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for i, k := range kinds {
		kinds[i] = k + " " + strconv.Itoa(r.Changes[k])
	}
	if len(kinds) == 0 {
		kinds = []string{"nothing"}
	}
	b.WriteString("Changed: " + strings.Join(kinds, ", ") + ". Conflicts left: " + strconv.Itoa(r.Open) + ".\n")
	if len(r.Settled) > 0 {
		b.WriteString("\n")
		var rows [][]string
		for _, s := range r.Settled {
			rows = append(rows, []string{strconv.Itoa(s.Line), state(s), s.Title, advice(s)})
		}
		table(&b, format, []string{"line", "state", "what", "advice"}, rows)
	}
	if len(r.Findings) > 0 {
		b.WriteString("\n")
		findings(&b, format, r.Findings)
	}
	return finish(w, &b)
}

func state(s Settled) string {
	if s.Open {
		return "open"
	}
	return s.Rule
}

func advice(s Settled) string {
	if len(s.Hints) > 0 {
		return s.Hints[0].Text
	}
	if s.Open && len(s.Offers) > 0 {
		return s.Offers[0].Rule + " (" + s.Offers[0].Level.String() + "): " + s.Offers[0].Title
	}
	return ""
}

func findings(b *strings.Builder, format string, list []check.Finding) {
	var rows [][]string
	for _, f := range list {
		rows = append(rows, []string{strconv.Itoa(f.Line), f.Rule, f.Text})
	}
	table(b, format, []string{"line", "check", "finding"}, rows)
}

// Check writes findings.
func Check(w io.Writer, format string, list []check.Finding) error {
	if format == JSON {
		return writeJSON(w, list)
	}
	var b strings.Builder
	if len(list) == 0 {
		b.WriteString("Nothing to say against it.\n")
	} else {
		findings(&b, format, list)
	}
	return finish(w, &b)
}

// Tree writes the files of a merged directory. Those that did not change
// are only counted.
func Tree(w io.Writer, format string, items []tree.Item) error {
	if format == JSON {
		return writeJSON(w, items)
	}
	var b strings.Builder
	var rows [][]string
	same := 0
	for _, i := range items {
		if i.Status == tree.Same {
			same++
			continue
		}
		p := i.Path
		if i.From != "" {
			p = i.From + " -> " + i.Path
		}
		rows = append(rows, []string{string(i.Status), p, i.Note})
	}
	if len(rows) > 0 {
		table(&b, format, []string{"status", "file", "what"}, rows)
		b.WriteString("\n")
	}
	b.WriteString(plural(same, "file") + " did not change.\n")
	return finish(w, &b)
}

// Line is a rule or a check in a list.
type Line struct {
	ID    string `json:"id"`
	Level string `json:"level"`
	Title string `json:"title"`
	Why   string `json:"why"`
}

// Lines returns the rules and the checks.
func Lines() []Line {
	var out []Line
	for _, r := range resolve.Rules() {
		out = append(out, Line{r.ID, r.Level.String(), r.Title, r.Why})
	}
	for _, n := range check.Notes() {
		out = append(out, Line{n.ID, "check", n.Title, n.Why})
	}
	return out
}

// Rules writes them.
func Rules(w io.Writer, format string) error {
	if format == JSON {
		return writeJSON(w, Lines())
	}
	var b strings.Builder
	var rows [][]string
	for _, l := range Lines() {
		rows = append(rows, []string{l.ID, l.Level, l.Title})
		if format == Markdown {
			rows[len(rows)-1] = append(rows[len(rows)-1], l.Why)
		}
	}
	head := []string{"rule", "level", "title"}
	if format == Markdown {
		head = append(head, "why")
	}
	table(&b, format, head, rows)
	return finish(w, &b)
}
