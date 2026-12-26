package diff

import "math"

// myers finds the shortest list of changes in an area, by the method of
// Eugene Myers that needs memory for two lines of its table only.
func (p *pair) myers(r area) {
	r = p.trim(r)
	if r.empty() {
		p.mark(r)
		return
	}
	small, ia, ib := p.shrink(r)
	small.meet(area{0, len(small.a), 0, len(small.b)})
	for i, changed := range small.inA {
		p.inA[ia[i]] = changed
	}
	for j, changed := range small.inB {
		p.inB[ib[j]] = changed
	}
}

// shrink leaves out lines that only one of the texts has: they changed
// anyway. The lists say where the others were.
func (p *pair) shrink(r area) (small *pair, ia, ib []int) {
	seen := make([]uint8, p.kinds)
	for _, l := range p.a[r.a0:r.a1] {
		seen[l] |= 1
	}
	for _, l := range p.b[r.b0:r.b1] {
		seen[l] |= 2
	}
	small = &pair{kinds: p.kinds}
	for i := r.a0; i < r.a1; i++ {
		if p.inA[i] = seen[p.a[i]] != 3; !p.inA[i] {
			small.a, ia = append(small.a, p.a[i]), append(ia, i)
		}
	}
	for j := r.b0; j < r.b1; j++ {
		if p.inB[j] = seen[p.b[j]] != 3; !p.inB[j] {
			small.b, ib = append(small.b, p.b[j]), append(ib, j)
		}
	}
	small.inA, small.inB = make([]bool, len(small.a)), make([]bool, len(small.b))
	size := len(small.a) + len(small.b) + 3
	small.fore, small.back = make([]int, size), make([]int, size)
	return small, ia, ib
}

func (p *pair) meet(r area) {
	r = p.trim(r)
	if r.empty() {
		p.mark(r)
		return
	}
	i, j := p.split(r)
	p.meet(area{r.a0, i, r.b0, j})
	p.meet(area{i, r.a1, j, r.b1})
}

// cost is how many changes are tried before a split that is good enough is
// taken. Texts that have little in common would take too long otherwise.
func cost(r area) int {
	return max(256, int(math.Sqrt(float64(r.a1-r.a0+r.b1-r.b0))))
}

// split looks for the shortest way from both ends at once and returns the
// point where the two meet. The diagonal d holds the points with i-j = d;
// fore and back hold the furthest i that was reached on each.
func (p *pair) split(r area) (int, int) {
	off := len(p.b) + 1
	fore, back := p.fore, p.back
	low, high := r.a0-r.b1, r.a1-r.b0
	start, end := r.a0-r.b0, r.a1-r.b1
	odd := (start-end)%2 != 0
	fmin, fmax, bmin, bmax := start, start, end, end
	fore[off+start], back[off+end] = r.a0, r.a1
	for tried, limit := 1, cost(r); ; tried++ {
		fmin, fmax = widen(fore, off, fmin, fmax, low, high, -1)
		for d := fmax; d >= fmin; d -= 2 {
			i := max(fore[off+d-1]+1, fore[off+d+1])
			for i < r.a1 && i-d < r.b1 && p.a[i] == p.b[i-d] {
				i++
			}
			fore[off+d] = i
			if odd && bmin <= d && d <= bmax && back[off+d] <= i {
				return i, i - d
			}
		}
		bmin, bmax = widen(back, off, bmin, bmax, low, high, math.MaxInt)
		for d := bmax; d >= bmin; d -= 2 {
			i := min(back[off+d-1], back[off+d+1]-1)
			for i > r.a0 && i-d > r.b0 && p.a[i-1] == p.b[i-d-1] {
				i--
			}
			back[off+d] = i
			if !odd && fmin <= d && d <= fmax && i <= fore[off+d] {
				return i, i - d
			}
		}
		if tried >= limit {
			return p.settle(r, fmin, fmax, bmin, bmax)
		}
	}
}

// widen moves the diagonals to look at one step out, or back in where the
// area ends.
func widen(reach []int, off, least, most, low, high, none int) (int, int) {
	if least > low {
		least--
		reach[off+least-1] = none
	} else {
		least++
	}
	if most < high {
		most++
		reach[off+most+1] = none
	} else {
		most--
	}
	return least, most
}

// settle takes the point that got furthest from its end.
func (p *pair) settle(r area, fmin, fmax, bmin, bmax int) (int, int) {
	off := len(p.b) + 1
	far, fi, fj := -1, 0, 0
	for d := fmax; d >= fmin; d -= 2 {
		i := min(p.fore[off+d], r.a1, r.b1+d)
		if way := i + i - d - r.a0 - r.b0; way > far {
			far, fi, fj = way, i, i-d
		}
	}
	for d := bmax; d >= bmin; d -= 2 {
		i := max(p.back[off+d], r.a0, r.b0+d)
		if way := r.a1 + r.b1 - i - i + d; way > far {
			far, fi, fj = way, i, i-d
		}
	}
	return fi, fj
}
