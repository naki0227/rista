package main

import "testing"

// TestAtCoderEdgeCases runs examples/atcoder on the inputs that their
// .in files do not reach: the -1 answers (no path, a blocked start, a
// cycle) and the smallest inputs. The answers were worked out by hand.
func TestAtCoderEdgeCases(t *testing.T) {
	for _, tt := range []struct{ name, file, in, want string }{
		{"grid: start is a wall", "grid_bfs", "2 2\n#.\n..\n", "-1\n"},
		{"grid: goal is a wall", "grid_bfs", "2 2\n..\n.#\n", "-1\n"},
		{"grid: walled off", "grid_bfs", "2 3\n.#.\n.#.\n", "-1\n"},
		{"grid: one cell", "grid_bfs", "1 1\n.\n", "0\n"},
		{"toposort: cycle", "toposort", "3 3\n1 2\n2 3\n3 1\n", "-1\n"},
		{"toposort: cycle after a free vertex", "toposort", "4 3\n2 3\n3 4\n4 2\n", "-1\n"},
		{"toposort: no edges", "toposort", "3 0\n", "1 2 3\n"},
		{"dijkstra: unreachable", "dijkstra_map", "3 1\n2 3 5\n", "-1\n"},
		{"dijkstra: only edges into 1", "dijkstra_map", "3 2\n2 1 1\n3 1 1\n", "-1\n"},
		{"dijkstra: one vertex", "dijkstra_map", "1 0\n", "0\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			code, out, errOut := call(t, tt.in, "run", "../../examples/atcoder/"+tt.file+".rist")
			if code != 0 || out != tt.want || errOut != "" {
				t.Errorf("exit %d, stdout %q, stderr %q; want 0, %q", code, out, errOut, tt.want)
			}
		})
	}
}
