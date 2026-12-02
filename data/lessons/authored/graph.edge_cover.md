# Edge covers

## Covering every vertex

An edge cover is a set of edges that touches every vertex of a graph. The minimum edge cover is the smallest such set. A graph with an isolated vertex has no edge cover, so the concept applies to graphs in which every vertex has at least one incident edge. For a star with one centre and k leaves, every leaf needs its own edge, so the minimum has k edges.

## Testing a proposed cover

Mark the endpoints of every edge in the proposed set. Any unmarked vertex is uncovered. The number of uncovered vertices is a direct test, and zero means the proposed set is an edge cover. This test is independent of whether the set is minimum. A proposed set can be an edge cover and still be larger than necessary.

## Edge covers and matchings

For a graph with no isolated vertices, the minimum edge cover size plus the maximum matching size equals the number of vertices. If a graph has 7 vertices and a maximum matching of size 3, the minimum edge cover has size 4. The relation converts one problem into the other and gives a fast check.

## Theorem (edge covers and matching duality)

A minimum edge cover has size $n-\nu(G)$, where $\nu$ is the maximum matching size, provided $G$ has no isolated vertices; in bipartite graphs the maximum matching, the minimum vertex cover and the minimum edge cover are linked by $\tau=\nu$ and $\rho=n-\nu$.

## Proof

Start from a maximum matching and, for each unmatched vertex, add one incident edge: this covers all vertices with $\nu+(n-2\nu)=n-\nu$ edges. Conversely an edge cover with $\rho$ edges contains a matching of size at least $n-\rho$ by choosing one edge per component of the cover, giving $\nu\ge n-\rho$ and hence $\rho\ge n-\nu$.

## Worked example

**Step 1.** $P_4$ has $n=4$ and $\nu=2$.
**Step 2.** So the minimum edge cover has size $4-2=2$.
**Step 3.** Indeed the perfect matching covers all vertices with two edges.

**Answer.** Minimum edge cover size 2.

**Check.** For $K_{1,3}$, $n=4$ and $\nu=1$, so the cover size is 3, exactly the three pendant edges.

### Common mistake

confusing edge covers with vertex covers; the formulas involve different parameters.
