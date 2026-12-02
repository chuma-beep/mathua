# Perfect Matchings

**Perfect matching:** A matching that covers every vertex exactly once. It pairs all the vertices into disjoint edges, so the graph must have an even number of vertices. A graph with a perfect matching has one when the vertices can be paired along existing edges.

## Covering every vertex

Perfect matchings are the strongest form of pairing. Every regular bipartite graph has one, every complete graph with an even number of vertices has one, and every cycle with an even number of vertices has one. An odd path or an odd cycle cannot, because one vertex would remain uncovered.

## Worked: even versus odd

1. $P_4$ has the perfect matching consisting of edges 1-2 and 3-4.
2. $P_5$ has an odd number of vertices, so no perfect matching exists; its maximum matching leaves one vertex out.
3. $C_6$ has the alternate-edge perfect matching.

## Hall and regular bipartite graphs

Hall's marriage theorem characterizes perfect matchings in bipartite graphs: every set of vertices on one side must have at least as many neighbours on the other. Regular bipartite graphs satisfy Hall's condition, so they have perfect matchings. Tutte's theorem removes the bipartite restriction and characterizes perfect matchings in all graphs.

## Theorem (Tutte and perfect matchings)

A graph has a perfect matching if and only if for every $S\subseteq V$ the number of odd components of $G-S$ is at most $|S|$; in particular a bipartite graph with equal parts has a perfect matching exactly when Hall's condition holds.

## Proof

Necessity: each odd component of $G-S$ must send a matched edge to $S$, and distinct components use distinct vertices of $S$, so there are at most $|S|$ of them. Sufficiency is Tutte's theorem, proved by taking a maximal matching and showing that a violating set would exist otherwise, using the factor-critical structure of the components. The bipartite case follows by applying Hall to both parts.

## Worked example

**Step 1.** The path $P_4$: remove the middle vertex 2, leaving components $\{1\}$ and $\{3,4\}$, one odd.
**Step 2.** $|S|=1$ and the odd count is 1, so Tutte does not obstruct.
**Step 3.** A perfect matching $\{12,34\}$ exists.

**Answer.** $P_4$ has a perfect matching.

**Check.** For the star $K_{1,3}$ take $S$ to be the centre: three odd components against $|S|=1$, so no perfect matching, consistent with the three leaves.

### Common mistake

using Hall only on one side for a non-bipartite graph; Tutte is the general criterion.
