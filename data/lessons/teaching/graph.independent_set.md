# Independent Sets

**Independent set:** A set of vertices no two of which are adjacent. A maximum independent set has the largest possible size, written $\alpha(G)$. Its complement is a vertex cover, so $\alpha(G) + \tau(G) = |V(G)|$.

## Vertices with no edges between them

An independent set is a set of vertices that can share a color, which is why independent sets and colorings are linked. In a bipartite graph, each side is independent. In a complete graph, only a single vertex is independent. Finding a maximum independent set is NP-hard in general, but polynomial on bipartite graphs through König's theorem.

## Worked: paths and complete bipartite

1. $P_4$ has maximum independent set 2, for example vertices 1 and 3.
2. $C_6$ has size 3, the alternate vertices.
3. The star $K_{1,5}$ has size 5, all the leaves.
4. $K_{2,3}$ has size 3, the larger side.

## Complement of a cover

If $C$ is a vertex cover, then $V \setminus C$ is independent: an edge with both ends outside $C$ would not be covered. Conversely, the complement of an independent set covers every edge. So maximizing an independent set is the same as minimizing a cover, and in bipartite graphs König's theorem turns both into maximum matching.

## Theorem (independent sets and the greedy bound)

An independent set contains no edge; the independence number $\alpha(G)$ satisfies $\alpha(G)\ge\sum_v1/(d(v)+1)$, and $\alpha(G)=n-\tau(G)$ where $\tau$ is the minimum vertex cover size.

## Proof

For the bound, order the vertices arbitrarily and greedily select a vertex, deleting it and its neighbours: a vertex of degree $d$ is selected with probability at least $1/(d+1)$ in a random ordering, so the expected selected size is the stated sum. For the identity, the complement of a vertex cover is independent because an edge inside it would be uncovered, and conversely the complement of an independent set covers every edge.

## Worked example

**Step 1.** $C_5$: every degree is 2, so the bound gives $5/3=1.67$.
**Step 2.** $\alpha(C_5)=2$, the two non-adjacent vertices.
**Step 3.** The minimum vertex cover has size 3 and $5-3=2$.

**Answer.** $\alpha(C_5)=2$ and $\tau(C_5)=3$.

**Check.** Taking vertices 1 and 3 of the 5-cycle leaves them non-adjacent, and no set of three is independent since the cycle would force two adjacent.

### Common mistake

assuming greedy always finds the maximum; the bound is an expectation over random orderings, not a guarantee for one ordering.
