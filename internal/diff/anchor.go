package diff

import "sort"

// deep ends the search for anchors in texts that are made to have many.
const deep = 512

// patience takes the lines that each text has once as fixed, as far as they
// are in the same order, and compares what is between them.
func (p *pair) patience(r area, depth int) {
	r = p.trim(r)
	if r.empty() {
		p.mark(r)
		return
	}
	fixed := p.anchors(r)
	if len(fixed) == 0 || depth > deep {
		p.myers(r)
		return
	}
	i, j := r.a0, r.b0
	for _, f := range fixed {
		p.patience(area{i, f[0], j, f[1]}, depth+1)
		i, j = f[0]+1, f[1]+1
	}
	p.patience(area{i, r.a1, j, r.b1}, depth+1)
}

// anchors returns the longest list of such lines that is in order.
func (p *pair) anchors(r area) [][2]int {
	type place struct{ inA, inB, a int }
	seen := make(map[int32]place, r.a1-r.a0)
	for i := r.a0; i < r.a1; i++ {
		s := seen[p.a[i]]
		seen[p.a[i]] = place{s.inA + 1, 0, i}
	}
	for _, l := range p.b[r.b0:r.b1] {
		if s, ok := seen[l]; ok {
			s.inB++
			seen[l] = s
		}
	}
	// Each pile keeps its lowest card on top; the cards point to the top of
	// the pile before.
	type card struct {
		at     [2]int
		before int
	}
	var cards []card
	var piles []int
	for j := r.b0; j < r.b1; j++ {
		s := seen[p.b[j]]
		if s.inA != 1 || s.inB != 1 {
			continue
		}
		n := sort.Search(len(piles), func(n int) bool { return cards[piles[n]].at[0] > s.a })
		c := card{[2]int{s.a, j}, -1}
		if n > 0 {
			c.before = piles[n-1]
		}
		cards = append(cards, c)
		if n == len(piles) {
			piles = append(piles, 0)
		}
		piles[n] = len(cards) - 1
	}
	out := make([][2]int, len(piles))
	if len(piles) > 0 {
		for n, c := len(piles)-1, piles[len(piles)-1]; c >= 0; n, c = n-1, cards[c].before {
			out[n] = cards[c].at
		}
	}
	return out
}
