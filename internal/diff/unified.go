package diff

import (
	"fmt"
	"strings"

	"github.com/betulaydurmuss/seamline/internal/text"
)

// Hunk is some edits with the lines around them.
type Hunk struct {
	Edit
	Edits []Edit `json:"edits"`
}

// Hunks puts edits together whose surroundings overlap.
func Hunks(edits []Edit, lines, context int) []Hunk {
	var out []Hunk
	for _, e := range edits {
		if n := len(out) - 1; n >= 0 && e.A0-out[n].A1 <= 2*context {
			h := &out[n]
			h.A1, h.B1, h.Edits = e.A1, e.B1, append(h.Edits, e)
			continue
		}
		out = append(out, Hunk{e, []Edit{e}})
	}
	for n := range out {
		h := &out[n]
		before, behind := min(context, h.A0), min(context, lines-h.A1)
		h.Edit = Edit{h.A0 - before, h.A1 + behind, h.B0 - before, h.B1 + behind}
	}
	return out
}

// Unified writes edits as a patch that other tools can apply, or nothing if
// there are none.
func Unified(from, to string, a, b text.Text, edits []Edit, context int) string {
	edits = lastLine(a, b, edits)
	if len(edits) == 0 {
		return ""
	}
	end := func(t text.Text) string {
		if t.End == text.CRLF {
			return "\r\n"
		}
		return "\n"
	}
	var s strings.Builder
	line := func(sign string, t text.Text, i int) {
		s.WriteString(sign + t.Lines[i])
		if i == len(t.Lines)-1 && t.Open {
			s.WriteString("\n\\ No newline at end of file\n")
		} else {
			s.WriteString(end(t))
		}
	}
	fmt.Fprintf(&s, "--- %s\n+++ %s\n", from, to)
	for _, h := range Hunks(edits, len(a.Lines), context) {
		fmt.Fprintf(&s, "@@ -%s +%s @@\n", span(h.A0, h.A1), span(h.B0, h.B1))
		i := h.A0
		for _, e := range h.Edits {
			for ; i < e.A0; i++ {
				line(" ", a, i)
			}
			for ; i < e.A1; i++ {
				line("-", a, i)
			}
			for j := e.B0; j < e.B1; j++ {
				line("+", b, j)
			}
		}
		for ; i < h.A1; i++ {
			line(" ", a, i)
		}
	}
	return s.String()
}

func span(from, to int) string {
	switch to - from {
	case 0:
		return fmt.Sprintf("%d,0", from)
	case 1:
		return fmt.Sprint(from + 1)
	}
	return fmt.Sprintf("%d,%d", from+1, to-from)
}

// lastLine adds a change of the last line if only its end was changed: a
// line that ends the file without an end differs from one that has it.
func lastLine(a, b text.Text, edits []Edit) []Edit {
	n, m := len(a.Lines), len(b.Lines)
	var tail Edit
	if k := len(edits); k > 0 {
		tail = edits[k-1]
	}
	kept := len(edits)
	i, j := n-1, m-1
	switch {
	case tail.A1 != n || tail.B1 != m || kept == 0:
	case tail.A0 == n: // something was put in behind the last line
		j = tail.B0 - 1
		kept--
	case tail.B0 == m:
		i = tail.A0 - 1
		kept--
	default:
		return edits
	}
	if i < 0 || j < 0 || (a.Open && i == n-1) == (b.Open && j == m-1) {
		return edits
	}
	out := append(append([]Edit{}, edits[:kept]...), Edit{i, i + 1, j, j + 1})
	return join(append(out, edits[kept:]...))
}
