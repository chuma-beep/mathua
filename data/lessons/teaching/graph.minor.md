# Graph Minors

**Minor:** A graph $H$ is a minor of $G$ when $H$ can be obtained from $G$ by deleting vertices, deleting edges and contracting edges. Contraction identifies the two ends of an edge and removes the loop it creates.

## The three operations

A minor is built with only three moves: delete a vertex, delete an edge, or contract an edge. Each move can only shrink the graph, so a minor of a minor is a minor, and the relation is a partial order up to isomorphism. Subdivision is the opposite operation and is not allowed: a graph is generally not a minor of its own subdivision, because contraction can undo a subdivision but deletion cannot create the missing vertices.

## Worked: a K_5 minor from a larger clique

The complete graph $K_6$ contains $K_5$ as a subgraph: delete one vertex and every edge incident with it, and five mutually adjacent vertices remain. Deleting a vertex is a minor operation, so $K_5$ is a minor of $K_6$. In the other direction $K_5$ can appear without appearing as a subgraph: any graph that contains a subdivision of $K_5$ also has $K_5$ as a minor, because contracting the edges of each subdivided path identifies its endpoints. Minors detect nonplanarity that no subgraph may witness.

## Minor-closed families

A class of graphs is minor-closed when every minor of a member is again a member. Planar graphs are minor-closed: deleting and contracting edges inside a planar drawing cannot create a crossing. The Robertson-Seymour theorem says that every minor-closed class is characterised by a finite set of forbidden minors, which is why planarity has the two forbidden minors $K_5$ and $K_{3,3}$. Hadwiger's conjecture ties the chromatic number to clique minors: a graph with chromatic number $k$ is conjectured to have a $K_k$ minor.

## Theorem (minors, contraction and Wagner planarity)

$H$ is a minor of $G$ when $H$ arises from $G$ by vertex deletion, edge deletion and edge contraction. The minor relation is a partial order; planarity, outerplanarity, genus at most $g$ and treewidth at most $k$ are minor-closed, and by Wagner a graph is planar exactly when it has neither $K_5$ nor $K_{3,3}$ as a minor.

## Proof

Each operation is a special case of the others in the appropriate sense: contraction is deletion of an edge followed by identification of its ends. Composing operations keeps the result a minor, so the relation is transitive, and identical graphs give reflexivity and antisymmetry up to isomorphism. Minor-closed classes are those defined by forbidden minors, and Wagner's theorem identifies the two obstructions for the plane.

## Worked example

**Step 1.** $K_6$ has $15$ edges; delete any vertex to obtain $K_5$.
**Step 2.** So $K_5$ is a minor of $K_6$, and both are nonplanar.
**Step 3.** Contracting one edge of $C_6$ gives $C_5$, so $C_5$ is a minor of $C_6$ and both are planar.

**Answer.** $K_5$ is a minor of $K_6$; $C_5$ is a minor of $C_6$.

**Check.** $K_6-v$ has five vertices and all $\\binom52=10$ edges, exactly $K_5$.

### Common mistake

Confusing a minor with a subgraph: contracting edges can create edges that were not present, so a minor need not be a subgraph.
