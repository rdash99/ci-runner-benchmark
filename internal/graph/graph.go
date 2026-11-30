// Package graph has weighted directed graphs and classic algorithms.
package graph

import (
	"container/heap"
	"errors"
	"math"
	"math/rand/v2"
)

// Edge is a weighted directed edge.
type Edge struct {
	To     int
	Weight float64
}

// Graph is an adjacency list.
type Graph struct {
	Adj [][]Edge
}

// New returns a graph with n vertices and no edges.
func New(n int) *Graph { return &Graph{Adj: make([][]Edge, n)} }

// AddEdge adds u -> v with weight w.
func (g *Graph) AddEdge(u, v int, w float64) { g.Adj[u] = append(g.Adj[u], Edge{v, w}) }

// Random returns a random graph with n vertices and about n*deg edges,
// weights in [1, 100), deterministic for a seed.
func Random(n, deg int, seed uint64, dag bool) *Graph {
	r := rand.New(rand.NewPCG(seed, 1))
	g := New(n)
	for u := 0; u < n; u++ {
		for k := 0; k < deg; k++ {
			v := r.IntN(n)
			if v == u {
				continue
			}
			if dag && v < u {
				u, v := v, u
				g.AddEdge(u, v, 1+r.Float64()*99)
				continue
			}
			g.AddEdge(u, v, 1+r.Float64()*99)
		}
	}
	return g
}

type item struct {
	v int
	d float64
}
type pq []item

func (p pq) Len() int            { return len(p) }
func (p pq) Less(i, j int) bool  { return p[i].d < p[j].d }
func (p pq) Swap(i, j int)       { p[i], p[j] = p[j], p[i] }
func (p *pq) Push(x interface{}) { *p = append(*p, x.(item)) }
func (p *pq) Pop() interface{} {
	o := *p
	it := o[len(o)-1]
	*p = o[:len(o)-1]
	return it
}

// Dijkstra returns shortest distances from src (+Inf if unreachable).
func (g *Graph) Dijkstra(src int) []float64 {
	dist := make([]float64, len(g.Adj))
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	dist[src] = 0
	h := &pq{{src, 0}}
	for h.Len() > 0 {
		it := heap.Pop(h).(item)
		if it.d > dist[it.v] {
			continue
		}
		for _, e := range g.Adj[it.v] {
			if nd := it.d + e.Weight; nd < dist[e.To] {
				dist[e.To] = nd
				heap.Push(h, item{e.To, nd})
			}
		}
	}
	return dist
}

// BellmanFord is the slow reference shortest-path algorithm.
func (g *Graph) BellmanFord(src int) []float64 {
	n := len(g.Adj)
	dist := make([]float64, n)
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	dist[src] = 0
	for i := 0; i < n-1; i++ {
		changed := false
		for u := 0; u < n; u++ {
			if math.IsInf(dist[u], 1) {
				continue
			}
			for _, e := range g.Adj[u] {
				if nd := dist[u] + e.Weight; nd < dist[e.To] {
					dist[e.To] = nd
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	return dist
}

// ErrCycle is returned by TopoSort for a cyclic graph.
var ErrCycle = errors.New("graph: cycle")

// TopoSort returns a topological order (Kahn's algorithm).
func (g *Graph) TopoSort() ([]int, error) {
	n := len(g.Adj)
	in := make([]int, n)
	for _, es := range g.Adj {
		for _, e := range es {
			in[e.To]++
		}
	}
	var q, order []int
	for v := 0; v < n; v++ {
		if in[v] == 0 {
			q = append(q, v)
		}
	}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		order = append(order, v)
		for _, e := range g.Adj[v] {
			in[e.To]--
			if in[e.To] == 0 {
				q = append(q, e.To)
			}
		}
	}
	if len(order) != n {
		return nil, ErrCycle
	}
	return order, nil
}

// UnionFind is a disjoint-set forest.
type UnionFind struct{ parent, rank []int }

// NewUnionFind returns n singleton sets.
func NewUnionFind(n int) *UnionFind {
	u := &UnionFind{parent: make([]int, n), rank: make([]int, n)}
	for i := range u.parent {
		u.parent[i] = i
	}
	return u
}

// Find returns the representative of x's set.
func (u *UnionFind) Find(x int) int {
	for u.parent[x] != x {
		u.parent[x] = u.parent[u.parent[x]]
		x = u.parent[x]
	}
	return x
}

// Union merges the sets of a and b; it reports whether they were separate.
func (u *UnionFind) Union(a, b int) bool {
	ra, rb := u.Find(a), u.Find(b)
	if ra == rb {
		return false
	}
	if u.rank[ra] < u.rank[rb] {
		ra, rb = rb, ra
	}
	u.parent[rb] = ra
	if u.rank[ra] == u.rank[rb] {
		u.rank[ra]++
	}
	return true
}

// Components counts weakly connected components.
func (g *Graph) Components() int {
	u := NewUnionFind(len(g.Adj))
	n := len(g.Adj)
	for v, es := range g.Adj {
		for _, e := range es {
			if u.Union(v, e.To) {
				n--
			}
		}
	}
	return n
}
