# Minimum Spanning Trees

## Spanning Trees and Weight

A spanning tree of a connected graph is a tree that uses every vertex. Its weight is the sum of its edge weights, and a minimum spanning tree has the smallest possible weight. Every connected graph has at least one spanning tree.

A spanning tree on n vertices always has exactly n-1 edges. This is why the edge count of an MST depends only on the number of vertices, while the total weight depends on the chosen edges.

## Kruskal's Algorithm

Kruskal's algorithm sorts the edges by weight and adds each edge that does not create a cycle. The process stops when n-1 edges have been added. The greedy choice is safe because of the cut property of minimum spanning trees.

The algorithm is easy to simulate on small graphs. Sorting the weights first and then checking connectivity with a disjoint-set structure gives an efficient implementation.

## Minimum Weight Examples

In a star with unit weights, every spanning tree must use all n-1 edges, so the minimum weight is n-1. In a path with listed weights, the graph is already a tree, so the only spanning tree is the path itself and its weight is the sum of the listed weights.

These examples separate the two quantities that students often confuse: the number of edges in an MST and the total weight of an MST. The first is always n-1, while the second varies with the weights.

## Theorem (the cut property and Kruskal)

A minimum spanning tree of a connected weighted graph is produced by Kruskal's algorithm, which sorts edges by weight and adds each edge joining two different components; the correctness rests on the cut property, that the lightest edge crossing any cut belongs to some minimum spanning tree.

## Proof

For the cut property, take a minimum spanning tree $T$ and a lightest crossing edge $e$. Adding $e$ to $T$ creates a cycle containing another crossing edge $e$; swapping $e$ for that edge keeps a spanning tree and does not increase the weight, so some minimum tree contains $e$. Kruskal always adds a lightest edge crossing the cut between a component and the rest, so its choices are safe, and it terminates with $n-1$ edges, a tree.

## Worked example

**Step 1.** Edges: $ab=1$, $bc=2$, $ac=3$, $cd=4$.
**Step 2.** Kruskal takes $ab$ (1), $bc$ (2), then skips $ac$ (cycle), takes $cd$ (4).
**Step 3.** Total weight 7.

**Answer.** Spanning tree $\{ab,bc,cd\}$ of weight 7.

**Check.** Any spanning tree has three edges, and the three cheapest are $ab,bc,cd$ with total $1+2+4=7$; $ac$ at 3 would create a cycle with $ab,bc$.

### Common mistake

adding the globally cheapest edges without checking connectivity, which can create cycles and miss a cheaper combination.
