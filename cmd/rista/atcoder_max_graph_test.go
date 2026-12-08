package main

import (
	"math/rand/v2"
	"strconv"
)

// Generators for TestAtCoderMax (atcoder_max_test.go): the graph and grid
// problems. Each returns a max-size input and the expected output, worked
// out in Go independently of Rista. The shapes follow the audit's inputs
// (docs/work-logs/2026-12-08-atcoder-audit.md); the bytes differ.

// text builds an input or output a line at a time.
type text struct{ b []byte }

func (t *text) line(xs ...int) {
	for i, x := range xs {
		if i > 0 {
			t.b = append(t.b, ' ')
		}
		t.b = strconv.AppendInt(t.b, int64(x), 10)
	}
	t.b = append(t.b, '\n')
}

func (t *text) str(s string) { t.b = append(append(t.b, s...), '\n') }

func (t *text) String() string { return string(t.b) }

// between returns a random integer in [lo, hi].
func between(r *rand.Rand, lo, hi int) int { return lo + r.IntN(hi-lo+1) }

// maxGridBFS: a 1000×1000 maze with a quarter of the cells walls.
func maxGridBFS(r *rand.Rand) (string, string) {
	h, w := 1000, 1000
	g := make([][]byte, h)
	for y := range g {
		g[y] = make([]byte, w)
		for x := range g[y] {
			g[y][x] = '.'
			if r.Float64() < 0.25 {
				g[y][x] = '#'
			}
		}
	}
	// Open the corners and their neighbours so that the goal is reachable
	// (the answer is a distance, not -1, for this seed).
	for _, c := range [][2]int{{0, 0}, {0, 1}, {1, 0}, {h - 1, w - 1}, {h - 1, w - 2}, {h - 2, w - 1}} {
		g[c[0]][c[1]] = '.'
	}
	in := &text{}
	in.line(h, w)
	for _, row := range g {
		in.str(string(row))
	}
	dist := make([]int, h*w)
	for i := range dist {
		dist[i] = -1
	}
	dist[0] = 0
	q := []int{0}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		y, x := v/w, v%w
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			ny, nx := y+d[0], x+d[1]
			if ny >= 0 && ny < h && nx >= 0 && nx < w && g[ny][nx] == '.' && dist[ny*w+nx] < 0 {
				dist[ny*w+nx] = dist[v] + 1
				q = append(q, ny*w+nx)
			}
		}
	}
	return in.String(), strconv.Itoa(dist[h*w-1]) + "\n"
}

// find is a union-find root with path halving.
func find(p []int, x int) int {
	for p[x] != x {
		p[x] = p[p[x]]
		x = p[x]
	}
	return x
}

func identity(n int) []int {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	return p
}

// maxComponents: 2×10^5 vertices, 2×10^5 random undirected edges.
func maxComponents(r *rand.Rand) (string, string) {
	n, m := 200000, 200000
	in := &text{}
	in.line(n, m)
	p := identity(n)
	for range m {
		a, b := between(r, 1, n), between(r, 1, n)
		in.line(a, b)
		p[find(p, a-1)] = find(p, b-1)
	}
	size := make([]int, n)
	count, biggest := 0, 0
	for i := range n {
		root := find(p, i)
		if size[root] == 0 {
			count++
		}
		size[root]++
		biggest = max(biggest, size[root])
	}
	return in.String(), strconv.Itoa(count) + " " + strconv.Itoa(biggest) + "\n"
}

// maxUnionFind: 2×10^5 elements, 2×10^5 random joins and questions.
func maxUnionFind(r *rand.Rand) (string, string) {
	n, q := 200000, 200000
	in, out := &text{}, &text{}
	in.line(n, q)
	p := identity(n)
	for range q {
		t, u, v := r.IntN(2), r.IntN(n), r.IntN(n)
		in.line(t, u, v)
		switch {
		case t == 0:
			p[find(p, u)] = find(p, v)
		case find(p, u) == find(p, v):
			out.str("Yes")
		default:
			out.str("No")
		}
	}
	return in.String(), out.String()
}

// maxDijkstra: the chain 1→2→…→N of weight 10^9 and one random edge, so
// the distances reach 2×10^14 (G-2).
func maxDijkstra(r *rand.Rand) (string, string) {
	n, m := 200000, 200000
	type edge struct{ to, cost int }
	adj := make([][]edge, n)
	in := &text{}
	in.line(n, m)
	add := func(a, b, c int) {
		in.line(a, b, c)
		adj[a-1] = append(adj[a-1], edge{b - 1, c})
	}
	for i := 1; i < n; i++ {
		add(i, i+1, 1_000_000_000)
	}
	for range m - (n - 1) {
		add(between(r, 1, n), between(r, 1, n), between(r, 1, 1_000_000_000))
	}
	dist := make([]int, n)
	for i := range dist {
		dist[i] = -1
	}
	dist[0] = 0
	h := &minHeap[edge]{less: func(x, y edge) bool { return x.cost < y.cost }}
	h.push(edge{0, 0})
	for len(h.a) > 0 {
		e := h.pop()
		if e.cost > dist[e.to] {
			continue
		}
		for _, f := range adj[e.to] {
			if d := e.cost + f.cost; dist[f.to] < 0 || d < dist[f.to] {
				dist[f.to] = d
				h.push(edge{f.to, d})
			}
		}
	}
	return in.String(), strconv.Itoa(dist[n-1]) + "\n"
}

// maxToposort: 2×10^5 vertices, 2×10^5 distinct edges along a hidden order.
func maxToposort(r *rand.Rand) (string, string) {
	n, m := 200000, 200000
	perm := r.Perm(n)
	seen := map[[2]int]bool{}
	adj := make([][]int, n+1)
	indeg := make([]int, n+1)
	in := &text{}
	in.line(n, m)
	for len(seen) < m {
		i, j := r.IntN(n), r.IntN(n)
		if i == j {
			continue
		}
		e := [2]int{perm[min(i, j)] + 1, perm[max(i, j)] + 1}
		if seen[e] {
			continue
		}
		seen[e] = true
		in.line(e[0], e[1])
		adj[e[0]] = append(adj[e[0]], e[1])
		indeg[e[1]]++
	}
	h := &minHeap[int]{less: func(x, y int) bool { return x < y }}
	for v := 1; v <= n; v++ {
		if indeg[v] == 0 {
			h.push(v)
		}
	}
	order := make([]int, 0, n)
	for len(h.a) > 0 {
		v := h.pop()
		order = append(order, v)
		for _, u := range adj[v] {
			if indeg[u]--; indeg[u] == 0 {
				h.push(u)
			}
		}
	}
	out := &text{}
	out.line(order...)
	return in.String(), out.String()
}

// maxTSP: 16 cities; Manhattan distances plus up to 1000 (not symmetric).
func maxTSP(r *rand.Rand) (string, string) {
	n := 16
	x, y := make([]int, n), make([]int, n)
	for i := range n {
		x[i], y[i] = r.IntN(1_000_001), r.IntN(1_000_001)
	}
	d := make([][]int, n)
	in := &text{}
	in.line(n)
	for i := range n {
		d[i] = make([]int, n)
		for j := range n {
			if i != j {
				d[i][j] = abs(x[i]-x[j]) + abs(y[i]-y[j]) + r.IntN(1001)
			}
		}
		in.line(d[i]...)
	}
	const inf = 1 << 60
	dp := make([][]int, 1<<n)
	for s := range dp {
		dp[s] = make([]int, n)
		for v := range dp[s] {
			dp[s][v] = inf
		}
	}
	dp[1][0] = 0
	for s := 1; s < 1<<n; s += 2 {
		for v := range n {
			if dp[s][v] == inf {
				continue
			}
			for u := range n {
				if t := s | 1<<u; t != s {
					dp[t][u] = min(dp[t][u], dp[s][v]+d[v][u])
				}
			}
		}
	}
	best := inf
	for i := 1; i < n; i++ {
		best = min(best, dp[1<<n-1][i]+d[i][0])
	}
	return in.String(), strconv.Itoa(best) + "\n"
}
