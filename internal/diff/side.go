package diff

// Row is a line of a comparison side by side.
type Row struct {
	// A and B are the numbers of the lines, from 1; 0 is no line.
	A int `json:"a,omitempty"`
	B int `json:"b,omitempty"`
	// Old and New are the lines in pieces. Lines that did not change have
	// the old one only.
	Old []Part `json:"old,omitempty"`
	New []Part `json:"new,omitempty"`
	// Fold is how many equal lines are left out here.
	Fold int `json:"fold,omitempty"`
}

// Side sets two texts side by side with some lines around each change.
func Side(a, b []string, edits []Edit, context int) []Row {
	rows := []Row{}
	at := 0 // lines of a that are done
	for _, h := range Hunks(edits, len(a), context) {
		if h.A0 > at {
			rows = append(rows, Row{Fold: h.A0 - at})
		}
		i, j := h.A0, h.B0
		even := func(to int) {
			for ; i < to; i, j = i+1, j+1 {
				rows = append(rows, Row{A: i + 1, B: j + 1, Old: []Part{{Text: a[i]}}})
			}
		}
		for _, e := range h.Edits {
			even(e.A0)
			for _, p := range Pairs(a[e.A0:e.A1], b[e.B0:e.B1]) {
				rows = append(rows, row(a, b, e, p))
			}
			i, j = e.A1, e.B1
		}
		even(h.A1)
		at = h.A1
	}
	if at < len(a) {
		rows = append(rows, Row{Fold: len(a) - at})
	}
	return rows
}

func row(a, b []string, e Edit, p [2]int) Row {
	switch i, j := e.A0+p[0], e.B0+p[1]; {
	case p[0] < 0:
		return Row{B: j + 1, New: []Part{{b[j], true}}}
	case p[1] < 0:
		return Row{A: i + 1, Old: []Part{{a[i], true}}}
	default:
		old, now := Inside(a[i], b[j])
		return Row{A: i + 1, B: j + 1, Old: old, New: now}
	}
}
