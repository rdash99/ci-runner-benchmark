package graph

import (
	"fmt"
	"math"
	"testing"
)

func TestDijkstraMatchesBellmanFord(t *testing.T) {
	for seed := uint64(1); seed <= 30; seed++ {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) {
			t.Parallel()
			g := Random(300, 4, seed, false)
			d, b := g.Dijkstra(0), g.BellmanFord(0)
			for v := range d {
				if math.Abs(d[v]-b[v]) > 1e-9 && !(math.IsInf(d[v], 1) && math.IsInf(b[v], 1)) {
					t.Fatalf("vertex %d: dijkstra %v, bellman-ford %v", v, d[v], b[v])
				}
			}
		})
	}
}

func TestTopoSortRandomDAGs(t *testing.T) {
	for seed := uint64(1); seed <= 30; seed++ {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) {
			g := Random(500, 3, seed, true)
			order, err := g.TopoSort()
			if err != nil {
				t.Fatal(err)
			}
			pos := make([]int, len(order))
			for i, v := range order {
				pos[v] = i
			}
			for u, es := range g.Adj {
				for _, e := range es {
					if pos[u] >= pos[e.To] {
						t.Fatalf("edge %d->%d out of order", u, e.To)
					}
				}
			}
		})
	}
}

func TestTopoSortCycle(t *testing.T) {
	g := New(3)
	g.AddEdge(0, 1, 1)
	g.AddEdge(1, 2, 1)
	g.AddEdge(2, 0, 1)
	if _, err := g.TopoSort(); err != ErrCycle {
		t.Fatalf("got %v, want ErrCycle", err)
	}
}

func TestUnreachable(t *testing.T) {
	g := New(3)
	g.AddEdge(0, 1, 5)
	d := g.Dijkstra(0)
	if d[1] != 5 || !math.IsInf(d[2], 1) {
		t.Fatalf("got %v", d)
	}
}

func TestComponents(t *testing.T) {
	tests := []struct {
		n     int
		edges [][2]int
		want  int
	}{
		{1, nil, 1},
		{4, nil, 4},
		{4, [][2]int{{0, 1}, {2, 3}}, 2},
		{4, [][2]int{{0, 1}, {1, 2}, {2, 3}}, 1},
		{5, [][2]int{{0, 1}, {1, 0}, {3, 4}}, 3},
		{6, [][2]int{{0, 5}, {1, 4}, {2, 3}, {5, 4}}, 2},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			g := New(tt.n)
			for _, e := range tt.edges {
				g.AddEdge(e[0], e[1], 1)
			}
			if got := g.Components(); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestUnionFind(t *testing.T) {
	u := NewUnionFind(10)
	for i := 0; i < 10; i += 2 {
		u.Union(i, i+1)
	}
	for i := 0; i < 10; i += 2 {
		if u.Find(i) != u.Find(i+1) {
			t.Fatalf("%d and %d should be joined", i, i+1)
		}
	}
	if u.Union(0, 1) {
		t.Fatal("re-union should report false")
	}
	if u.Find(0) == u.Find(2) {
		t.Fatal("0 and 2 should be separate")
	}
}

func BenchmarkDijkstra(b *testing.B) {
	g := Random(10_000, 5, 1, false)
	for b.Loop() {
		g.Dijkstra(0)
	}
}
