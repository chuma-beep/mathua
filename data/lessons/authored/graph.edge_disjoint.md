# Edge-disjoint paths

Menger's theorem in its edge form equates the maximum number of edge-disjoint paths with the minimum size of an edge cut.

## The edge form

The maximum number of pairwise edge-disjoint paths from \(s\) to \(t\) equals the minimum number of edges whose removal separates \(s\) from \(t\). The value is the edge connectivity between the two vertices.

## Global connectivity

The edge connectivity of a connected graph is the minimum number of edges whose removal disconnects it. It is bounded above by the minimum degree, and a complete graph on \(n\) vertices attains \(n-1\).

## Small values

A path has edge connectivity one, a cycle has two, and a tree has one because every edge is a bridge. These values are also the numbers of edge-disjoint paths between suitable endpoint pairs.

To check your understanding, pack edge-disjoint paths, bound by the minimum degree and check a path.

Paths that share no edge and edges whose removal separates two vertices are dual quantities.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Menger theorem, edge form)

The maximum number of pairwise edge-disjoint $s$--$t$ paths equals the minimum size of an $s$--$t$ edge cut, so $\lambda(G)=\min_{s,t}\lambda(s,t)$, and this also equals the maximum number of edge-disjoint paths between the worst pair.

## Proof

Assign capacity 1 to every edge and apply integral max-flow min-cut. An integral flow of value $k$ decomposes into $k$ paths that use each edge at most once, hence are edge-disjoint; a cut of capacity $k$ is a set of $k$ edges meeting every $s$--$t$ path, hence an edge cut. The optima coincide by the max-flow min-cut theorem.

## Worked example

**Step 1.** In the 4-cycle $1-2-3-4-1$ take $s=1$, $t=3$.

**Step 2.** The paths $1-2-3$ and $1-4-3$ are edge-disjoint, so the maximum is at least 2.

**Step 3.** Every $1$--$3$ path uses one of the two edges at 1, so an edge cut of size 2 exists: the two edges at $s$.

**Answer.** Two edge-disjoint paths, minimum edge cut 2, so $\lambda(1,3)=2=\lambda(C_4)$.

**Check.** The degree of every vertex is 2, so no edge cut smaller than 2 can exist, matching $\lambda\le\delta=2$.

### Common mistake

confusing edge-disjoint with vertex-disjoint: the two paths share no edge here but do share the endpoints.
