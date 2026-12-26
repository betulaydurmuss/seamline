package diff

import "strings"

// slide moves blocks that were only added or only removed to where a reader
// expects them. If a function was added behind another, the last brace of
// either fits; what comes out should be the whole function.
func slide(edits []Edit, a, b []string, same func(x, y string) bool) []Edit {
	var out []Edit
	for n, e := range edits {
		most := e.A0 // lines that did not change before the edit
		if len(out) > 0 {
			most -= out[len(out)-1].A1
		}
		least := len(a) - e.A1 // and behind it
		if n+1 < len(edits) {
			least = edits[n+1].A0 - e.A1
		}
		if e.A0 == e.A1 || e.B0 == e.B1 {
			up, down := e.reach(a, b, most, least, same)
			out = append(out, e.by(e.best(a, b, up, down)))
			continue
		}
		out = append(out, loosen(e, a, b, least, same)...)
	}
	return join(out)
}

// reach returns how far a block can move up and down.
func (e Edit) reach(a, b []string, most, least int, same func(x, y string) bool) (up, down int) {
	lines, from, to := e.block(a, b)
	for up < most && same(lines[from-up-1], lines[to-up-1]) {
		up++
	}
	for down < least && same(lines[from+down], lines[to+down]) {
		down++
	}
	return up, down
}

// block returns the lines that were added, or else those that were removed.
func (e Edit) block(a, b []string) (lines []string, from, to int) {
	if e.A0 == e.A1 {
		return b, e.B0, e.B1
	}
	return a, e.A0, e.A1
}

func (e Edit) by(d int) Edit { return Edit{e.A0 + d, e.A1 + d, e.B0 + d, e.B1 + d} }

// best returns the way with the best cuts, the furthest down of equals.
func (e Edit) best(a, b []string, up, down int) int {
	lines, from, to := e.block(a, b)
	best, by := 0, 0
	for d := down; d >= -up; d-- {
		if c := cut(lines, from+d) + cut(lines, to+d); d == down || c < best {
			best, by = c, d
		}
	}
	return by
}

// loosen parts a line that was changed from a block that was added right
// behind it, if the block can move away. If it cannot, they stay one edit.
func loosen(e Edit, a, b []string, least int, same func(x, y string) bool) []Edit {
	n := min(e.A1-e.A0, e.B1-e.B0)
	first := Edit{e.A0, e.A0 + n, e.B0, e.B0 + n}
	block := Edit{e.A0 + n, e.A1, e.B0 + n, e.B1}
	if block.A0 == block.A1 && block.B0 == block.B1 {
		return []Edit{e}
	}
	_, down := block.reach(a, b, 0, least, same)
	return []Edit{first, block.by(block.best(a, b, 0, down))}
}

// cut says how bad it is to cut a text before a line: in the depth of a
// block it is worse than at its edge, and best behind an empty line.
func cut(lines []string, at int) int {
	bad := 0
	if at > 0 && strings.TrimSpace(lines[at-1]) == "" || at == 0 {
		bad -= 3
	}
	if at < len(lines) && strings.TrimSpace(lines[at]) == "" {
		bad += 2
	}
	for at < len(lines) && strings.TrimSpace(lines[at]) == "" {
		at++
	}
	if at < len(lines) {
		bad += 4 * indent(lines[at])
	}
	return bad
}

func indent(line string) int {
	n := 0
	for _, r := range line {
		switch r {
		case ' ':
			n++
		case '\t':
			n += 8 - n%8
		default:
			return n
		}
	}
	return n
}

// join makes one edit of those that touch.
func join(edits []Edit) []Edit {
	var out []Edit
	for _, e := range edits {
		if n := len(out) - 1; n >= 0 && out[n].A1 == e.A0 && out[n].B1 == e.B0 {
			out[n].A1, out[n].B1 = e.A1, e.B1
		} else {
			out = append(out, e)
		}
	}
	return out
}
