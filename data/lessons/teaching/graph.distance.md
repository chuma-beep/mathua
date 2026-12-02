# Distance and Diameter

**Distance:** The distance $d(u,v)$ between two vertices is the length of a shortest path joining them, or infinity when they lie in different components. The diameter of a connected graph is the largest distance over all pairs, and the radius is the smallest eccentricity.

## Shortest paths between vertices

Distance counts edges, not weighted lengths. In an unweighted graph it is computed by breadth-first search from a source, which visits vertices in nondecreasing distance. The eccentricity of a vertex is its largest distance to any other vertex; the diameter is the largest eccentricity, and the radius is the smallest.

## Worked: paths, cycles and grids

1. In the path $P_5$ the endpoints are four edges apart, so the diameter is 4.
2. In the cycle $C_6$ the farthest pair is three steps apart, so the diameter is 3.
3. In the complete graph $K_5$ every pair is adjacent, so the diameter is 1.

For an $r \times c$ grid, opposite corners are $(r-1) + (c-1)$ steps apart, which is the diameter.

## Diameter and radius

Every connected graph satisfies $\mathrm{rad}(G) \le \mathrm{diam}(G) \le 2\,\mathrm{rad}(G)$. A graph with diameter 1 is complete; a graph with diameter 2 is common in networks, where a small diameter means short routing. Removing a vertex can increase the diameter, which is one reason connectivity and distance are studied together.

## Theorem (distance, eccentricity and the diameter)

The distance $d(u,v)$ is the length of a shortest $u$-$v$ path; the eccentricity of $v$ is $\max_u d(v,u)$, the radius is the minimum eccentricity, the diameter the maximum, and $\mathrm{rad}\le\mathrm{diam}\le2\,\mathrm{rad}$.

## Proof

Distances are well defined on each component by breadth-first search from any vertex, and satisfy the triangle inequality, so eccentricities obey $|e(u)-e(v)|\le d(u,v)$. The lower bound on the diameter is immediate from the definitions. For the upper bound, take a centre $c$ of minimum eccentricity and any two vertices $u,v$: the triangle inequality through $c$ gives $d(u,v)\le d(u,c)+d(c,v)\le2\,\mathrm{rad}$.

## Worked example

**Step 1.** For the cycle $C_6$, every vertex has eccentricity 3.
**Step 2.** So radius $=$ diameter $=3$.
**Step 3.** For a path $P_6$ the eccentricities run $5,4,3,3,4,5$, giving radius 3 and diameter 5.

**Answer.** $C_6$: radius 3, diameter 3. $P_6$: radius 3, diameter 5.

**Check.** For $P_6$ the centre is the middle edge, and the two ends are at distance 5, which is at most $2\cdot3=6$.

### Common mistake

assuming radius equals diameter; they differ by up to a factor of two, as the path shows.
