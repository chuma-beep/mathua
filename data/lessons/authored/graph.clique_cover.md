# Clique covers

## Cliques

A clique is a set of vertices in which every pair is adjacent. A clique cover partitions the vertices into cliques. The minimum number of cliques is the clique cover number.

A single clique covers all vertices when the graph is complete. An empty graph needs one clique per vertex.

## Covers

A clique cover is a partition, so every vertex belongs to exactly one clique. A cover with fewer cliques is better. The minimum is the clique cover number.

Check a proposed cover by verifying that each part is a clique and that the parts are disjoint and cover every vertex.

## Complement colouring

A clique in a graph is an independent set in the complement. A clique cover of the graph is therefore a colouring of the complement. The clique cover number equals the chromatic number of the complement.

This duality turns a clique problem into a colouring problem. Use the smaller or simpler graph to compute the answer.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (clique covers and the complement)

A clique cover partitions the vertices into cliques; its minimum size $\theta(G)$ equals the chromatic number of the complement, $\theta(G)=\chi(\bar G)$, and $\alpha(G)\le\theta(G)$ with equality for perfect graphs.

## Proof

A partition into cliques of $G$ is a partition into independent sets of $\bar G$, which is exactly a colouring of the complement. Any independent set meets each clique in at most one vertex, so its size is at most the number of cliques, giving the inequality.

## Worked example

**Step 1.** $C_5$: cliques can have size at most 2, so a cover needs at least 3 parts.
**Step 2.** Three parts of size 2,2,1 work as edges plus a vertex.
**Step 3.** $\chi(\bar C_5)=\chi(C_5)=3$, matching.

**Answer.** $\theta(C_5)=3$.

**Check.** Each part is a clique of $C_5$, that is an edge or a single vertex, and three parts cover five vertices.

### Common mistake

confusing a clique cover with edge clique cover, which counts cliques covering edges rather than vertices.
