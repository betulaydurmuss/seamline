package tree

import (
	"bytes"
	"cmp"
	"path"
	"slices"
)

// A file is the same one under another name if this part of its lines is
// in both.
const enough = 0.6

// short is the size below which files are alike by chance.
const short = 10

// maxRenames bounds the pairs that are compared.
const maxRenames = 100_000

// Renames finds the files of the base that a side has under another path.
func Renames(base, side Files) map[string]string {
	var gone, fresh []string
	for _, p := range paths(base) {
		if _, ok := side[p]; !ok && len(base[p].Data) >= short {
			gone = append(gone, p)
		}
	}
	for _, p := range paths(side) {
		if _, ok := base[p]; !ok && len(side[p].Data) >= short {
			fresh = append(fresh, p)
		}
	}
	if len(gone)*len(fresh) > maxRenames {
		return nil
	}
	type pair struct {
		from, to string
		like     float64
	}
	var pairs []pair
	counts := map[string]map[string]int{}
	for _, p := range fresh {
		counts[p] = count(side[p].Data)
	}
	for _, from := range gone {
		have := count(base[from].Data)
		for _, to := range fresh {
			like := alike(base[from].Data, side[to].Data, have, counts[to])
			if like < enough {
				continue
			}
			if path.Base(from) == path.Base(to) {
				like += 0.05 // the name decides among equals
			}
			pairs = append(pairs, pair{from, to, like})
		}
	}
	slices.SortStableFunc(pairs, func(a, b pair) int { return cmp.Compare(b.like, a.like) })
	out, took := map[string]string{}, map[string]bool{}
	for _, p := range pairs {
		if _, ok := out[p.from]; !ok && !took[p.to] {
			out[p.from], took[p.to] = p.to, true
		}
	}
	return out
}

func count(data []byte) map[string]int {
	n := map[string]int{}
	for l := range bytes.Lines(data) {
		n[string(l)]++
	}
	return n
}

// alike is the part of the bytes that are in lines of both.
func alike(a, b []byte, inA, inB map[string]int) float64 {
	if bytes.Equal(a, b) {
		return 1
	}
	common := 0
	for l, n := range inA {
		common += len(l) * min(n, inB[l])
	}
	return float64(2*common) / float64(len(a)+len(b))
}
