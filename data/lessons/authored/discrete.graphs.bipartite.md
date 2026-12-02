# Bipartite graphs and matchings

A graph is **bipartite** when its vertices split into two parts with every edge running between them. Equivalently, it is bipartite exactly when it is 2-colourable: colour one part black and the other white, and every edge joins different colours.

## Two-colourable graphs

The equivalence is operational. Colour a vertex, colour its neighbours the other colour, and continue; a conflict means an odd cycle, and a graph is bipartite precisely when it has no odd cycle. So bipartiteness is testable by breadth-first colouring, and a single odd cycle is the obstruction.

Complete bipartite graphs \(K_{m,n}\) have all \(mn\) edges between the parts and none inside. Their degrees are read off the parts: each of the \(m\) vertices has degree \(n\), and each of the \(n\) has degree \(m\).

## Matchings

A **matching** is a set of edges with no shared endpoint. In a bipartite graph the question is how many pairs can be formed at once, and the maximum matching size is the answer to assignment problems: workers to jobs, machines to tasks.

For a small graph the maximum is found by trying assignments: left vertices \(a, b, c\) with edges \(a1, a2, b2, c3\) admit the matching \(\{a1, b2, c3\}\), of size three, and no matching can be larger because there are only three left vertices.

## Hall's condition

**Hall's theorem** says a matching saturating the left part exists exactly when every set \(S\) of left vertices has at least \(\lvert S \rvert\) neighbours. The condition is necessary because those neighbours must supply the partners, and it is sufficient, which is the hard direction and the content of the theorem.

Hall's condition is also a way to *prove* a maximum is not larger than it is: exhibit a set \(S\) whose neighbourhood is smaller than \(S\), and no matching can saturate \(S\). That is the certificate a learner can check without searching.

## Theorem (bipartite iff no odd cycle)

A graph is bipartite if and only if it contains no cycle of odd length.

## Proof

If the graph is bipartite with parts $X,Y$, then along any cycle the parts alternate, so returning to the starting vertex requires an even number of steps; hence no odd cycle exists.

Conversely, suppose there is no odd cycle. Colour each connected component by breadth-first search from a vertex $r$: give $r$ colour $0$ and give a newly discovered neighbour the opposite colour of the vertex that discovered it. If some edge $uv$ joins two vertices of the same colour, then the tree paths from $r$ to $u$ and to $v$, together with $uv$, form a closed walk whose length is $\mathrm{dist}(r,u)+\mathrm{dist}(r,v)+1$; because $u$ and $v$ received the same colour their distances have the same parity, so this length is odd. An odd closed walk contains an odd cycle, a contradiction. Hence the colouring is proper and the two colour classes are the required parts.

## Worked example

Colour the 6-cycle $1-2-3-4-5-6-1$ and then the 5-cycle $1-2-3-4-5-1$.

**Step 1.** Start at 1 with colour 0. Neighbours 2 and 6 get colour 1.

**Step 2.** Vertex 3 (from 2) gets 0, vertex 5 (from 6) gets 0, vertex 4 (from 3 or 5) gets 1.

**Step 3.** Parts are $\{1,3,5\}$ and $\{2,4,6\}$; every edge joins different parts.

**Step 4.** For the 5-cycle, the same procedure assigns $0,1,0,1,0$ and then edge $5-1$ joins colour 0 to colour 0, so the attempt fails.

**Answer.** The 6-cycle is bipartite with parts $\{1,3,5\}$ and $\{2,4,6\}$; the 5-cycle is not bipartite.

**Check.** The 6-cycle has length 6, even, and the 5-cycle length 5, odd, matching the theorem.

### Common mistake

Testing bipartiteness by looking for a triangle is not enough: the 5-cycle has no triangle and is still not bipartite. The obstruction is any odd cycle, and the search must run over the whole component, not just one neighbourhood.
