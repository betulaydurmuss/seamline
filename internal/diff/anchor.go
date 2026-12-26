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

// often is how many times a line may be in the old text to be an anchor.
const often = 64

// histogram looks for the block both texts have whose lines are the rarest,
// and compares what is before and behind it.
func (p *pair) histogram(r area, depth int) {
	r = p.trim(r)
	if r.empty() {
		p.mark(r)
		return
	}
	at, n := p.rarest(r)
	if n == 0 || depth > deep {
		p.myers(r)
		return
	}
	p.histogram(area{r.a0, at.a0, r.b0, at.b0}, depth+1)
	p.histogram(area{at.a1, r.a1, at.b1, r.b1}, depth+1)
}

func (p *pair) rarest(r area) (best area, count int) {
	places := make(map[int32][]int, r.a1-r.a0)
	for i := r.a0; i < r.a1; i++ {
		places[p.a[i]] = append(places[p.a[i]], i)
	}
	count = often + 1
	for j := r.b0; j < r.b1; {
		next := j + 1
		at := places[p.b[j]]
		if len(at) > count {
			at = nil
		}
		past := -1
		for _, i := range at {
			if i < past {
				continue // it is in the block that was found before
			}
			b, n := p.block(r, i, j, places)
			past, next = b.a1, max(next, b.b1)
			if n < count || n == count && b.a1-b.a0 > best.a1-best.a0 {
				best, count = b, n
			}
		}
		j = next
	}
	if count > often {
		return best, 0
	}
	return best, count
}

// block grows a line that both texts have to both sides, and returns how
// often its rarest line is in the old text.
func (p *pair) block(r area, i, j int, places map[int32][]int) (b area, count int) {
	b, count = area{i, i + 1, j, j + 1}, len(places[p.a[i]])
	for b.a0 > r.a0 && b.b0 > r.b0 && p.a[b.a0-1] == p.b[b.b0-1] {
		b.a0--
		b.b0--
		count = min(count, len(places[p.a[b.a0]]))
	}
	for b.a1 < r.a1 && b.b1 < r.b1 && p.a[b.a1] == p.b[b.b1] {
		count = min(count, len(places[p.a[b.a1]]))
		b.a1++
		b.b1++
	}
	return b, count
}
