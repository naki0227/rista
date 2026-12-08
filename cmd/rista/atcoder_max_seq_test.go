package main

import (
	"math/rand/v2"
	"slices"
	"sort"
	"strconv"
)

// Generators for TestAtCoderMax: the problems on sequences. See
// atcoder_max_graph_test.go.

// maxBsearchAnswer: 2×10^5 logs of length up to 10^9, K = 10^9 cuts.
func maxBsearchAnswer(r *rand.Rand) (string, string) {
	n, k := 200000, 1_000_000_000
	a := make([]int, n)
	for i := range a {
		a[i] = between(r, 1, 1_000_000_000)
	}
	in := &text{}
	in.line(n, k)
	in.line(a...)
	lo, hi := 0, 1_000_000_000
	for hi-lo > 1 {
		mid, cuts := (lo+hi)/2, 0
		for _, x := range a {
			cuts += (x+mid-1)/mid - 1
		}
		if cuts <= k {
			hi = mid
		} else {
			lo = mid
		}
	}
	return in.String(), strconv.Itoa(hi) + "\n"
}

// maxPrefix2D: a 1000×1000 table of values in ±10^9 and 10^5 rectangles.
func maxPrefix2D(r *rand.Rand) (string, string) {
	h, w, q := 1000, 1000, 100000
	in, out := &text{}, &text{}
	in.line(h, w)
	s := make([][]int, h+1)
	s[0] = make([]int, w+1)
	row := make([]int, w)
	for y := range h {
		s[y+1] = make([]int, w+1)
		for x := range row {
			row[x] = between(r, -1_000_000_000, 1_000_000_000)
			s[y+1][x+1] = s[y][x+1] + s[y+1][x] - s[y][x] + row[x]
		}
		in.line(row...)
	}
	in.line(q)
	for range q {
		r1, r2 := between(r, 1, h), between(r, 1, h)
		c1, c2 := between(r, 1, w), between(r, 1, w)
		r1, r2 = min(r1, r2), max(r1, r2)
		c1, c2 = min(c1, c2), max(c1, c2)
		in.line(r1, c1, r2, c2)
		out.line(s[r2][c2] - s[r1-1][c2] - s[r2][c1-1] + s[r1-1][c1-1])
	}
	return in.String(), out.String()
}

// maxCompress: 2×10^5 values in ±10^18.
func maxCompress(r *rand.Rand) (string, string) {
	n, v := 200000, 1_000_000_000_000_000_000
	a := make([]int, n)
	for i := range a {
		a[i] = between(r, -v, v)
	}
	u := slices.Compact(slices.Sorted(slices.Values(a)))
	rank := make([]int, n)
	for i, x := range a {
		rank[i] = sort.SearchInts(u, x)
	}
	in, out := &text{}, &text{}
	in.line(n)
	in.line(a...)
	out.line(rank...)
	return in.String(), out.String()
}

// maxBITInversions: a random permutation of 1..2×10^5.
func maxBITInversions(r *rand.Rand) (string, string) {
	n := 200000
	p := r.Perm(n)
	bit := make([]int, n+1)
	inv := 0
	for i := range p {
		p[i]++
		for j := p[i]; j > 0; j -= j & -j {
			inv += bit[j]
		}
		for j := p[i]; j <= n; j += j & -j {
			bit[j]++
		}
	}
	inv = n*(n-1)/2 - inv // pairs i < j with p[i] > p[j]
	in := &text{}
	in.line(n)
	in.line(p...)
	return in.String(), strconv.Itoa(inv) + "\n"
}

// maxLIS: 2×10^5 values in [1, 10^9].
func maxLIS(r *rand.Rand) (string, string) {
	n := 200000
	a := make([]int, n)
	var tails []int
	for i := range a {
		a[i] = between(r, 1, 1_000_000_000)
		if j := sort.SearchInts(tails, a[i]); j == len(tails) {
			tails = append(tails, a[i])
		} else {
			tails[j] = a[i]
		}
	}
	in := &text{}
	in.line(n)
	in.line(a...)
	return in.String(), strconv.Itoa(len(tails)) + "\n"
}

// maxSegtreeRMQ: 2×10^5 values and 2×10^5 updates and range minima.
func maxSegtreeRMQ(r *rand.Rand) (string, string) {
	n, q := 200000, 200000
	a := make([]int, n)
	for i := range a {
		a[i] = between(r, -1_000_000_000, 1_000_000_000)
	}
	in, out := &text{}, &text{}
	in.line(n, q)
	in.line(a...)
	size := 1
	for size < n {
		size *= 2
	}
	t := make([]int, 2*size)
	for i := range t {
		t[i] = 1<<63 - 1
	}
	copy(t[size:], a)
	for i := size - 1; i > 0; i-- {
		t[i] = min(t[2*i], t[2*i+1])
	}
	for range q {
		if r.IntN(2) == 0 {
			i, x := r.IntN(n), between(r, -1_000_000_000, 1_000_000_000)
			in.line(1, i, x)
			for j := i + size; j > 0; j /= 2 {
				if j == i+size {
					t[j] = x
				} else {
					t[j] = min(t[2*j], t[2*j+1])
				}
			}
			continue
		}
		l := r.IntN(n)
		rr := between(r, l+1, n)
		in.line(2, l, rr)
		res := 1<<63 - 1
		for lo, hi := l+size, rr+size; lo < hi; lo, hi = lo/2, hi/2 {
			if lo&1 == 1 {
				res = min(res, t[lo])
				lo++
			}
			if hi&1 == 1 {
				hi--
				res = min(res, t[hi])
			}
		}
		out.line(res)
	}
	return in.String(), out.String()
}
