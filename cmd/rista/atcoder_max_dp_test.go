package main

import (
	"math/rand/v2"
	"slices"
	"strconv"
)

// Generators for TestAtCoderMax: counting, DP and sorting. See
// atcoder_max_graph_test.go.

// maxNCR: 2×10^5 questions (n, r) with n ≤ 2×10^5; the corner cases first,
// then random ones, a few with r outside 0..n.
func maxNCR(r *rand.Rand) (string, string) {
	const md, mx, q = 1_000_000_007, 200000, 200000
	fact, inv := make([]int, mx+1), make([]int, mx+1)
	fact[0] = 1
	for i := 1; i <= mx; i++ {
		fact[i] = fact[i-1] * i % md
	}
	inv[mx] = 1
	for b, e := fact[mx], md-2; e > 0; b, e = b*b%md, e>>1 {
		if e&1 == 1 {
			inv[mx] = inv[mx] * b % md
		}
	}
	for i := mx; i > 0; i-- {
		inv[i-1] = inv[i] * i % md
	}
	in, out := &text{}, &text{}
	in.line(q)
	fixed := [][2]int{{0, 0}, {mx, mx / 2}, {mx, 0}, {mx, mx}, {5, 7}, {5, -1}, {1, 1}, {mx, 1}}
	for i := range q {
		var n, k int
		if i < len(fixed) {
			n, k = fixed[i][0], fixed[i][1]
		} else {
			n = r.IntN(mx + 1)
			switch c := r.IntN(10000); {
			case c == 0:
				k = -1 - r.IntN(2)
			case c == 1:
				k = n + 1 + r.IntN(2)
			default:
				k = r.IntN(n + 1)
			}
		}
		in.line(n, k)
		if k < 0 || k > n {
			out.line(0)
		} else {
			out.line(fact[n] * inv[k] % md * inv[n-k] % md)
		}
	}
	return in.String(), out.String()
}

// maxKnapsack: 100 items of weight up to 10^5 and value up to 10^9,
// capacity 10^5.
func maxKnapsack(r *rand.Rand) (string, string) {
	n, w := 100, 100000
	in := &text{}
	in.line(n, w)
	dp := make([]int, w+1)
	for range n {
		wi, vi := between(r, 1, w), between(r, 1, 1_000_000_000)
		in.line(wi, vi)
		for c := w; c >= wi; c-- {
			dp[c] = max(dp[c], dp[c-wi]+vi)
		}
	}
	return in.String(), strconv.Itoa(dp[w]) + "\n"
}

// maxEditDist: two strings of 3000 and 2999 letters from abcd. The answer
// is the edit distance, the LCS length and the LCS that editdist.rist's
// traceback picks.
func maxEditDist(r *rand.Rand) (string, string) {
	word := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = "abcd"[r.IntN(4)]
		}
		return string(b)
	}
	s, t := word(3000), word(2999)
	n, m := len(s), len(t)
	lcs, ed := make([][]int, n+1), make([][]int, n+1)
	for i := range n + 1 {
		lcs[i], ed[i] = make([]int, m+1), make([]int, m+1)
		ed[i][0] = i
	}
	for j := range m + 1 {
		ed[0][j] = j
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			if s[i-1] == t[j-1] {
				lcs[i][j], ed[i][j] = lcs[i-1][j-1]+1, ed[i-1][j-1]
			} else {
				lcs[i][j] = max(lcs[i-1][j], lcs[i][j-1])
				ed[i][j] = min(ed[i-1][j], ed[i][j-1], ed[i-1][j-1]) + 1
			}
		}
	}
	var common []byte
	for i, j := n, m; i > 0 && j > 0; {
		switch {
		case s[i-1] == t[j-1]:
			common = append(common, s[i-1])
			i, j = i-1, j-1
		case lcs[i-1][j] >= lcs[i][j-1]:
			i--
		default:
			j--
		}
	}
	slices.Reverse(common)
	out := &text{}
	out.line(ed[n][m])
	out.line(lcs[n][m])
	out.str(string(common))
	return s + "\n" + t + "\n", out.String()
}

// maxSortPairs: 2×10^5 points with x ≤ 1000 and y one of 0, 5, 10^9 or a
// random value up to 10^9, so many keys repeat.
func maxSortPairs(r *rand.Rand) (string, string) {
	n := 200000
	x, y := make([]int, n), make([]int, n)
	in := &text{}
	in.line(n)
	for i := range n {
		x[i] = r.IntN(1001)
		y[i] = [4]int{0, 5, 1_000_000_000, r.IntN(1_000_000_001)}[r.IntN(4)]
		in.line(x[i], y[i])
	}
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(a, b int) int {
		if x[a] != x[b] {
			return x[a] - x[b]
		}
		return y[b] - y[a]
	})
	out := &text{}
	for _, i := range idx {
		out.line(x[i], y[i], i+1)
	}
	return in.String(), out.String()
}
