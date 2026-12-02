# Chordal graphs

A chordal graph has no induced cycle of length four or more. Every chordal graph has a perfect elimination ordering, and the ordering exposes its clique structure.

## Perfect elimination orderings

An ordering is a perfect elimination ordering when the later neighbours of every vertex form a clique. A graph is chordal exactly when such an ordering exists. The ordering is a certificate that can be checked vertex by vertex.

## Chordless cycles

A chordless cycle is an induced cycle with no edge between nonconsecutive vertices. Chordal graphs are exactly the graphs with no chordless cycle of length at least four. Checking all small induced subgraphs finds such a cycle in a finite graph.

## Clique trees

The maximal cliques of a chordal graph can be arranged in a clique tree. Consecutive cliques intersect, and the tree records how the graph decomposes. Counting maximal cliques is a direct clique-enumeration task on a small graph.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section so the three moves stay connected.

## Theorem (chordal graphs and perfect elimination orderings)

A graph is chordal when every cycle of length at least four has a chord. Chordal graphs are exactly those with a perfect elimination ordering, an order in which the later neighbours of each vertex form a clique, and for chordal graphs $\chi=\omega$.

## Proof

If a perfect elimination ordering exists, colour greedily in that order: the forbidden colours come from the later neighbours, which form a clique, so at most $\omega-1$ are forbidden and $\chi\le\omega$. Conversely, every chordal graph has a simplicial vertex, one whose neighbours form a clique, which is removed to give the ordering by induction; a minimal separator argument shows such a vertex always exists.

## Worked example

Check a chordal graph on four vertices: the triangle $1,2,3$ with a pendant vertex 4 joined to 1.

**Step 1.** The only 4-cycle would be $1,2,3,4$, but 3 and 4 are not adjacent and the pair 1,3 is a chord, so there is no induced 4-cycle.

**Step 2.** Vertex 4 has the single neighbour 1, so its neighbourhood is trivially a clique; 4 is simplicial.

**Step 3.** Removing 4 leaves a triangle, which is chordal, so the graph has a perfect elimination ordering $4,1,2,3$.

**Answer.** The graph is chordal with $\chi=\omega=3$, and the ordering $4,1,2,3$ is a perfect elimination ordering.

**Check.** Colouring in that order: 4 gets colour 1, 1 gets 2, 2 gets 3, and 3 is adjacent to both 1 and 2 so it takes 1, giving three colours for a clique of size three.

### Common mistake

Assuming every graph with no induced 4-cycle is chordal; longer induced cycles must also be excluded.
