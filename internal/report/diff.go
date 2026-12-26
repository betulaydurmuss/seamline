package report

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/text"
)

// Formats of a comparison besides JSON and Markdown.
const (
	Patch  = "patch"
	Beside = "side"
)

// Comparison is what Diff writes.
type Comparison struct {
	From, To string
	A, B     text.Text
	Edits    []diff.Edit
	Context  int
	Width    int // of the side by side view
}

// CheckDiffFormat reports a format that Diff does not know.
func CheckDiffFormat(f string) error {
	switch f {
	case Patch, Beside, JSON, Markdown:
		return nil
	}
	return fmt.Errorf("format %q is not patch, side, json or markdown", f)
}

// Diff writes a comparison.
func Diff(w io.Writer, format string, c *Comparison) error {
	patch := diff.Unified(c.From, c.To, c.A, c.B, c.Edits, c.Context)
	added, removed := diff.Count(c.Edits)
	moves := diff.Moves(c.A.Lines, c.B.Lines, c.Edits)
	var b strings.Builder
	switch format {
	case JSON:
		return writeJSON(w, map[string]any{"from": c.From, "to": c.To, "added": added, "removed": removed, "edits": append([]diff.Edit{}, c.Edits...), "moves": append([]diff.Move{}, moves...)})
	case Beside:
		beside(&b, c)
	case Markdown:
		heading(&b, format, 2, c.From+" to "+c.To)
		b.WriteString(plural(added, "line") + " added, " + plural(removed, "line") + " removed.\n")
		tellMoves(&b, moves)
		if patch != "" {
			fence := "```"
			for strings.Contains(patch, fence) {
				fence += "`"
			}
			b.WriteString("\n" + fence + "diff\n" + patch + fence + "\n")
		}
	default:
		b.WriteString(patch)
	}
	return finish(w, &b)
}

func tellMoves(b *strings.Builder, moves []diff.Move) {
	for _, m := range moves {
		fmt.Fprintf(b, "%s moved from line %d to line %d.\n", plural(m.A1-m.A0, "line"), m.A0+1, m.B0+1)
	}
}

func beside(b *strings.Builder, c *Comparison) {
	width := max(20, (c.Width-15)/2)
	line := func(ps []diff.Part) string {
		var s strings.Builder
		for _, p := range ps {
			s.WriteString(p.Text)
		}
		out := plain(strings.ReplaceAll(s.String(), "\t", "    "))
		if n := utf8.RuneCountInString(out); n > width {
			return string([]rune(out)[:width-1]) + "~"
		}
		return out
	}
	number := func(n int) string {
		if n == 0 {
			return ""
		}
		return fmt.Sprint(n)
	}
	for _, r := range diff.Side(c.A.Lines, c.B.Lines, c.Edits, c.Context) {
		if r.Fold > 0 {
			fmt.Fprintf(b, "%5s ... %s\n", "", plural(r.Fold, "equal line"))
			continue
		}
		sign, right := "|", r.New
		switch {
		case r.A == 0:
			sign = ">"
		case r.B == 0:
			sign = "<"
		case r.New == nil:
			sign, right = " ", r.Old
		}
		old := line(r.Old)
		b.WriteString(strings.TrimRight(fmt.Sprintf("%5s %s%s %s %5s %s", number(r.A), old, strings.Repeat(" ", width-utf8.RuneCountInString(old)), sign, number(r.B), line(right)), " ") + "\n")
	}
}
