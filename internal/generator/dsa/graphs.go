package dsa

import (
	"fmt"
	"math/rand"
	"sort"

	"github.com/chuma-beep/mathua/internal/generator"
)

type ugraph struct {
	n   int
	adj [][]int
}

func newConnectedGraph(n, extra int) *ugraph {
	g := &ugraph{n: n, adj: make([][]int, n)}
	add := func(a, b int) {
		for _, v := range g.adj[a] {
			if v == b {
				return
			}
		}
		g.adj[a] = append(g.adj[a], b)
		g.adj[b] = append(g.adj[b], a)
	}
	for v := 1; v < n; v++ {
		add(v, rand.Intn(v))
	}
	for i := 0; i < extra; i++ {
		a, b := rand.Intn(n), rand.Intn(n)
		if a != b {
			add(a, b)
		}
	}
	for i := range g.adj {
		sort.Ints(g.adj[i])
	}
	return g
}

func (g *ugraph) edges() [][2]int {
	out := make([][2]int, 0)
	for u := 0; u < g.n; u++ {
		for _, v := range g.adj[u] {
			if u < v {
				out = append(out, [2]int{u, v})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] != out[j][0] {
			return out[i][0] < out[j][0]
		}
		return out[i][1] < out[j][1]
	})
	return out
}

func (g *ugraph) bfs(start int) []int {
	seen := make([]bool, g.n)
	seen[start] = true
	queue := []int{start}
	order := make([]int, 0, g.n)
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		order = append(order, u)
		for _, v := range g.adj[u] {
			if !seen[v] {
				seen[v] = true
				queue = append(queue, v)
			}
		}
	}
	return order
}

func (g *ugraph) dfs(start int) []int {
	seen := make([]bool, g.n)
	order := make([]int, 0, g.n)
	var visit func(int)
	visit = func(u int) {
		seen[u] = true
		order = append(order, u)
		for _, v := range g.adj[u] {
			if !seen[v] {
				visit(v)
			}
		}
	}
	visit(start)
	return order
}

func graphLines(g *ugraph) string {
	edges := g.edges()
	lines := make([]string, len(edges))
	for i, e := range edges {
		lines[i] = fmt.Sprintf("%s-%s", string(rune('A'+e[0])), string(rune('A'+e[1])))
	}
	return joinStrings(lines, ", ")
}

func orderLetters(order []int) string {
	parts := make([]string, len(order))
	for i, v := range order {
		parts[i] = string(rune('A' + v))
	}
	return joinStrings(parts, ",")
}

func traversalProblem(kp int) generator.Problem {
	n := pick(5, 7)
	g := newConnectedGraph(n, pick(1, 3))
	start := rand.Intn(n)
	switch kp {
	case 1:
		order := g.bfs(start)
		return orderingProblem(
			fmt.Sprintf("Breadth-first search starts at %s on the undirected graph with edges %s. Neighbours are visited in alphabetical order. Give the BFS visit order as letters separated by commas.", string(rune('A'+start)), graphLines(g)),
			orderLetters(order),
			fmt.Sprintf("BFS marks the start, enqueues %s and visits every vertex at distance d before any at distance d+1. With alphabetical neighbour order the visit sequence is %s. The queue is what makes the order breadth-first.", string(rune('A'+start)), orderLetters(order)))
	case 2:
		order := g.dfs(start)
		return orderingProblem(
			fmt.Sprintf("Depth-first search starts at %s on the undirected graph with edges %s. Neighbours are visited in alphabetical order. Give the DFS preorder as letters separated by commas.", string(rune('A'+start)), graphLines(g)),
			orderLetters(order),
			fmt.Sprintf("DFS follows the first unvisited neighbour to the end before backtracking, so the preorder is %s. Discovery and finish times bracket the descendants of each vertex, which is what makes the DFS forest useful for cycle and connectivity arguments.", orderLetters(order)))
	default:
		e := len(g.edges())
		if rand.Intn(2) == 0 {
			return numericProblem(
				fmt.Sprintf("An undirected graph has V = %d vertices and E = %d edges and is stored as adjacency lists. A full BFS examines every adjacency entry once. How many entries does it examine?", n, e),
				num(2*e),
				fmt.Sprintf("Each undirected edge appears twice, once in each endpoint's list, so the lists hold 2E = 2*%d = %d entries. The traversal cost is Theta(V+E), not Theta(V^2).", e, 2*e))
		}
		return numericProblem(
			fmt.Sprintf("A graph has V = %d vertices and is stored as an adjacency matrix. A full BFS checks every possible neighbour of every vertex. How many matrix entries does it inspect?", n),
			num(n*n),
			fmt.Sprintf("The matrix has V^2 = %d entries and a traversal that scans a row per vertex inspects all of them. This is worse than adjacency lists when the graph is sparse, which is the representation half of the cost claim.", n*n))
	}
}

type wedge struct {
	from, to, weight int
}

func dijkstraGraph() (int, []wedge) {
	n := pick(4, 5)
	edges := make([]wedge, 0)
	for i := 0; i < n-1; i++ {
		edges = append(edges, wedge{from: i, to: i + 1, weight: pick(1, 9)})
	}
	for i := 0; i < n; i++ {
		for j := i + 2; j < n; j++ {
			if rand.Intn(3) != 0 {
				edges = append(edges, wedge{from: i, to: j, weight: pick(1, 9)})
			}
		}
	}
	return n, edges
}

func dijkstra(n int, edges []wedge, source int) []int {
	const inf = 1 << 30
	dist := make([]int, n)
	for i := range dist {
		dist[i] = inf
	}
	dist[source] = 0
	settled := make([]bool, n)
	for {
		u := -1
		for i := 0; i < n; i++ {
			if !settled[i] && dist[i] < inf && (u == -1 || dist[i] < dist[u]) {
				u = i
			}
		}
		if u == -1 {
			break
		}
		settled[u] = true
		for _, e := range edges {
			if e.from == u && dist[u]+e.weight < dist[e.to] {
				dist[e.to] = dist[u] + e.weight
			}
		}
	}
	return dist
}

func shortestPathProblem(kp int) generator.Problem {
	n, edges := dijkstraGraph()
	dist := dijkstra(n, edges, 0)
	switch kp {
	case 1:
		lines := make([]string, len(edges))
		for i, e := range edges {
			lines[i] = fmt.Sprintf("%s->%s (%d)", string(rune('A'+e.from)), string(rune('A'+e.to)), e.weight)
		}
		return tupleProblem(
			fmt.Sprintf("A directed graph has vertices A through %s and edges %s. Run Dijkstra from A and give the shortest distances to all vertices in order A, B, ..., separated by commas.", string(rune('A'+n-1)), joinStrings(lines, ", ")),
			nums(dist),
			fmt.Sprintf("Dijkstra settles the closest unsettled vertex, then relaxes its outgoing edges. Every edge has nonnegative weight, so a settled distance cannot later improve. The final distance vector is [%s].", nums(dist)))

	case 2:
		return dijkstraProofProblem()

	default:
		e := len(edges)
		switch rand.Intn(4) {
		case 0:
			return numericProblem(
				fmt.Sprintf("A directed graph has V = %d vertices and E = %d edges. Dijkstra with a binary heap performs one extract-minimum per vertex. How many extract-minimum operations does it perform?", n, e),
				num(n),
				fmt.Sprintf("Each of the %d vertices is extracted once, giving %d extract-minimum operations. Each extract costs O(log V), which contributes the V log V part of O((V+E) log V).", n, n))
		case 1:
			return numericProblem(
				fmt.Sprintf("A directed graph has V = %d vertices and E = %d edges. How many edge relaxation attempts does Dijkstra make in the worst case, one per outgoing edge?", n, e),
				num(e),
				fmt.Sprintf("Each directed edge is examined once when its tail is settled, so there are E = %d relaxations. Each relaxation may update the heap in O(log V), giving the E log V part of the bound.", e))
		case 2:
			return numericProblem(
				fmt.Sprintf("A directed graph has V = %d vertices. An array-based Dijkstra scans all V distances to find the minimum on each extraction. How many distance scans does it perform over the whole run?", n),
				num(n*n),
				fmt.Sprintf("There are V = %d extractions and each scans V = %d distances, so the scans total V^2 = %d. This is why the array implementation is Theta(V^2), which can beat a heap on a dense graph.", n, n, n*n))
		default:
			return numericProblem(
				fmt.Sprintf("A directed graph has V = %d vertices and E = %d edges. Bellman-Ford relaxes every edge once per round for V-1 rounds. How many relaxation attempts does it make?", n, e),
				num(e*(n-1)),
				fmt.Sprintf("Each round examines all E = %d edges and there are V-1 = %d rounds, so the total is %d. Bellman-Ford pays this extra factor to tolerate negative edges, which Dijkstra cannot.", e, n-1, e*(n-1)))
		}
	}
}

type mstEdge struct {
	id, u, v, weight int
}

func mstGraph() (int, []mstEdge) {
	n := pick(4, 6)
	edges := make([]mstEdge, 0)
	seen := map[[2]int]bool{}
	add := func(a, b int) {
		if a > b {
			a, b = b, a
		}
		if a == b || seen[[2]int{a, b}] {
			return
		}
		seen[[2]int{a, b}] = true
		edges = append(edges, mstEdge{u: a, v: b})
	}
	for v := 1; v < n; v++ {
		add(v, rand.Intn(v))
	}
	extra := pick(1, 3)
	for i := 0; i < extra; i++ {
		add(rand.Intn(n), rand.Intn(n))
	}
	weights := rand.Perm(len(edges))
	for i := range edges {
		edges[i].id = i + 1
		edges[i].weight = weights[i] + 1
	}
	return n, edges
}

func kruskal(n int, edges []mstEdge) (chosen []int, total, examined int) {
	order := make([]int, len(edges))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return edges[order[i]].weight < edges[order[j]].weight })
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			x = parent[x]
		}
		return x
	}
	chosen = make([]int, 0, n-1)
	for _, idx := range order {
		examined++
		e := edges[idx]
		ru, rv := find(e.u), find(e.v)
		if ru != rv {
			parent[ru] = rv
			chosen = append(chosen, idx)
			total += e.weight
			if len(chosen) == n-1 {
				break
			}
		}
	}
	return chosen, total, examined
}

func mstProblem(kp int) generator.Problem {
	n, edges := mstGraph()
	chosen, total, examined := kruskal(n, edges)
	lines := make([]string, len(edges))
	for i, e := range edges {
		lines[i] = fmt.Sprintf("e%d: %s-%s weight %d", e.id, string(rune('A'+e.u)), string(rune('A'+e.v)), e.weight)
	}
	list := joinStrings(lines, ", ")
	switch kp {
	case 1:
		return problem(
			fmt.Sprintf("An undirected weighted graph has vertices A through %s and edges %s. Give the total weight of a minimum spanning tree.", string(rune('A'+n-1)), list),
			num(total),
			fmt.Sprintf("Kruskal sorts the edges by weight and accepts an edge exactly when it joins two different components. The accepted edges have total weight %d, and the cut property guarantees no spanning tree can do better.", total))
	case 2:
		ids := make([]string, len(chosen))
		for i, idx := range chosen {
			ids[i] = fmt.Sprintf("e%d", edges[idx].id)
		}
		return orderingProblem(
			fmt.Sprintf("An undirected weighted graph has vertices A through %s and edges %s. Kruskal processes edges in increasing weight. Give the accepted edges in the order Kruskal accepts them, as e-labels separated by commas.", string(rune('A'+n-1)), list),
			joinStrings(ids, ","),
			fmt.Sprintf("Kruskal examines edges from lightest to heaviest and accepts one when union-find says its endpoints are in different components. The safe choices are %s, and rejecting all others gives a spanning tree of minimum total weight.", joinStrings(ids, ", ")))
	default:
		switch rand.Intn(2) {
		case 0:
			return problem(
				fmt.Sprintf("An undirected weighted graph has vertices A through %s and edges %s. Kruskal processes edges in increasing weight. How many edges does it examine before the spanning tree is complete?", string(rune('A'+n-1)), list),
				num(examined),
				fmt.Sprintf("Kruskal examines edges in weight order and stops as soon as %d edges have been accepted. That happens after %d examinations, including the edges rejected for closing a cycle. The stop is safe because every accepted edge was safe for the cut it crossed.", n-1, examined))
		default:
			return problem(
				fmt.Sprintf("An undirected weighted graph has vertices A through %s, %d edges and a minimum spanning tree with %d edges. Kruskal examines %d edges in weight order. How many edges does it reject because they close a cycle?", string(rune('A'+n-1)), len(edges), n-1, examined),
				num(examined-(n-1)),
				fmt.Sprintf("Of the %d examined edges, %d are accepted and form the tree. The remaining %d are rejected because their endpoints are already connected. The cycle property explains why rejecting them cannot lose a minimum spanning tree.", examined, n-1, examined-(n-1)))
		}
	}
}
