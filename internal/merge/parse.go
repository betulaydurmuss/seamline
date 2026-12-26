package merge

import (
	"fmt"
	"slices"
	"strings"

	"github.com/betulaydurmuss/seamline/internal/text"
)

// Names are what stands behind the markers of a file.
type Names struct {
	Base   string `json:"base"`
	Ours   string `json:"ours"`
	Theirs string `json:"theirs"`
}

// marker returns what stands behind a marker. Longer ones belong to a
// conflict inside of the base, which is kept as it is.
func marker(line string, sign byte, width int) (string, bool) {
	line = strings.TrimSuffix(line, "\r")
	if len(line) < width || strings.Trim(line[:width], string(sign)) != "" {
		return "", false
	}
	if len(line) == width {
		return "", true
	}
	return strings.TrimSpace(line[width:]), line[width] == ' '
}

// Marked says whether a line looks like a marker that starts, parts or ends
// a conflict.
func Marked(line string) bool {
	_, start := marker(line, '<', 7)
	_, end := marker(line, '>', 7)
	return start || end
}

// Parse reads a file with conflicts in it. The three versions are what the
// file would be without the markers; where the base of a conflict is not
// given, its place in the base is empty.
func Parse(t text.Text, width int) (*Merge, Names, error) {
	if width <= 0 {
		width = 7
	}
	m := &Merge{Form: t.With(nil)}
	m.Base, m.Ours, m.Theirs = m.Form, m.Form, m.Form
	var names Names
	at := 0
	lines := t.Lines
	plain := func(to int) {
		if at == to {
			return
		}
		c := Chunk{Kind: Same}
		c.Base, c.Ours, c.Theirs = put(&m.Base, lines[at:to]), put(&m.Ours, lines[at:to]), put(&m.Theirs, lines[at:to])
		m.Chunks = append(m.Chunks, c)
	}
	for i := 0; i < len(lines); i++ {
		name, ok := marker(lines[i], '<', width)
		if !ok {
			continue
		}
		plain(i)
		start, base, middle := i, -1, -1
		end := ""
		for i++; ; i++ {
			if i == len(lines) {
				return nil, names, fmt.Errorf("line %d: this conflict is never closed", start+1)
			}
			if _, ok := marker(lines[i], '<', width); ok && middle < 0 {
				return nil, names, fmt.Errorf("line %d: a conflict starts inside of the one of line %d", i+1, start+1)
			}
			if s, ok := marker(lines[i], '|', width); ok && base < 0 && middle < 0 {
				base = i
				keep(&names.Base, s)
			} else if s, ok := marker(lines[i], '=', width); ok && s == "" && middle < 0 {
				middle = i
			} else if s, ok := marker(lines[i], '>', width); ok {
				end = s
				break
			}
		}
		if middle < 0 {
			return nil, names, fmt.Errorf("line %d: this conflict has no line of %s", start+1, strings.Repeat("=", width))
		}
		keep(&names.Ours, name)
		keep(&names.Theirs, end)
		c := Chunk{Kind: Conflict, Blind: base < 0}
		if base < 0 {
			base = middle
		}
		c.Ours = put(&m.Ours, lines[start+1:base])
		c.Base = put(&m.Base, lines[min(base+1, middle):middle])
		c.Theirs = put(&m.Theirs, lines[middle+1:i])
		if slices.Equal(lines[start+1:base], lines[middle+1:i]) {
			c.Kind = Both
		}
		m.Chunks = append(m.Chunks, c)
		at = i + 1
	}
	plain(len(lines))
	return m, names, nil
}

func keep(name *string, s string) {
	if *name == "" {
		*name = s
	}
}

func put(t *text.Text, lines []string) Span {
	from := len(t.Lines)
	t.Lines = append(t.Lines, lines...)
	return Span{from, len(t.Lines)}
}
