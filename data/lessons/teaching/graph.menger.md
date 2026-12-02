# Menger's Theorem

**Menger's theorem:** For non-adjacent vertices $u$ and $v$ in a graph, the maximum number of internally vertex-disjoint $u$-$v$ paths equals the minimum number of vertices whose deletion separates $u$ from $v$. The edge version replaces paths by edge-disjoint paths and vertex cuts by edge cuts.

## Disjoint paths and cuts

The theorem is a min-max duality. A family of disjoint paths is a packing of routes, and a separating set is a cover of all routes. No packing can be larger than any cover, and Menger says the two optima are equal. This is the same shape as König's theorem for matchings and the max-flow min-cut theorem.

## Worked: a small separation

1. Take two triangles sharing a single vertex $x$.
2. Any path from a vertex in the first triangle to a vertex in the second passes through $x$.
3. So the minimum separating set has size 1, and there is exactly one internally disjoint path between such a pair.

The equality holds: the packing and the cut both have size 1.

## Packing and covering

Menger implies the connectivity chain $\kappa(G) \le \lambda(G) \le \delta(G)$ and characterizes $k$-connected graphs as those with $k$ internally disjoint paths between every pair of vertices. The theorem is the combinatorial prototype of the max-flow min-cut theorem, which is its weighted, directed generalization.

## Theorem (Menger theorem, vertex form)

For non-adjacent vertices $s,t$ of a graph, the maximum number of pairwise internally vertex-disjoint $s$--$t$ paths equals the minimum number of vertices whose removal separates $s$ from $t$. Consequently $\kappa(G)$ is the minimum over all pairs of that number.

## Proof

Split every vertex $v\notin\{s,t\}$ into $v^-\to v^+$ with capacity 1, keep the original edges as arcs of infinite capacity, and apply the integral max-flow min-cut theorem. An integral flow of value $k$ decomposes into $k$ paths whose only shared vertices are $s$ and $t$; a minimum cut of capacity $k$ consists of $k$ unit vertex arcs, whose tails form a separator of size $k$. Equality of the optima gives the theorem.

## Worked example

**Step 1.** Take $s$ joined to $a,b$, each of $a,b$ joined to $t$: two internally disjoint paths $s-a-t$ and $s-b-t$.

**Step 2.** Any separator must meet both paths, so it needs at least two vertices, and $\{a,b\}$ works.

**Step 3.** The maximum is 2 and the minimum separator is 2.

**Answer.** Two disjoint paths and minimum separator size 2, so $\kappa$ between $s$ and $t$ is 2.

**Check.** Removing one of $a,b$ leaves the other path intact, so no single vertex separates $s$ from $t$.

### Common mistake

using edge-disjoint paths where the theorem is about internally vertex-disjoint ones, which is strictly stronger.
