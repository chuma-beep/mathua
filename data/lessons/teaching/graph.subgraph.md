# Subgraphs and Induced Subgraphs

**Subgraph:** A graph $H$ is a subgraph of $G$ when $V(H) \subseteq V(G)$ and $E(H) \subseteq E(G)$. A spanning subgraph keeps every vertex. An induced subgraph $G[S]$ keeps a vertex set $S$ and every edge of $G$ whose two endpoints lie in $S$.

## Keeping vertices or edges

There are two different ways to shrink a graph. Deleting edges keeps all the vertices and produces a spanning subgraph; deleting vertices removes the vertices and all their incident edges. An induced subgraph is determined entirely by its vertex set, because no edge inside $S$ may be dropped.

## Worked: induced versus spanning

1. Start with the square $C_4$ on vertices 1, 2, 3 and 4.
2. Spanning subgraph: keep all four vertices and only the edges 12 and 34. The result is two disjoint edges.
3. Induced subgraph on $S = \{1,2,3\}$: keep the edges 12 and 23, because 13 is not an edge of $C_4$. The result is the path $P_3$.

So the same vertex set can support different subgraphs, and "induced" fixes which edges survive.

## Deletion and containment

Deleting a vertex $v$ is written $G - v$, and it removes $v$ and every edge incident to it. Deleting an edge $e$ is written $G - e$ and keeps every vertex. A subgraph is proper when it is not the whole graph. These operations are the building blocks of connectivity: a cut vertex is a vertex whose deletion increases the number of components, and a bridge is an edge whose deletion does the same.

## Theorem (induced subgraphs and deletion)

A subgraph of $G$ is a graph on a subset of vertices with a subset of edges; it is spanning when it has all vertices, and induced by $S$ when it has exactly the edges of $G$ with both ends in $S$. Deleting a vertex removes exactly its degree in edges, so $e(G-v)=e(G)-\deg(v)$.

## Proof

The first sentences are the definitions. For the edge count, every edge of $G$ either has $v$ as an endpoint or does not; those with $v$ as an endpoint number exactly $\deg(v)$ and are precisely the edges missing from $G-v$.

## Worked example

**Step 1.** In $K_4$ take $S$ to be three vertices; the induced subgraph is $K_3$ with three edges.

**Step 2.** The same vertex set carries a non-induced spanning subgraph: the path $1-2-3-4$, with three of the six edges, which omits the edge $1-3$ that $K_4$ contains.

**Step 3.** Deleting a vertex of degree 3 from $K_4$ leaves $6-3=3$ edges on three vertices: the triangle.

**Answer.** The induced subgraph on three vertices of $K_4$ is $K_3$ with 3 edges, and $e(K_4-v)=3$.

**Check.** $e(K_4)=6$, $\deg(v)=3$, so $6-3=3$ edges remain on the other three vertices, all of them present.

### Common mistake

assuming a subgraph must be induced, which would rule out spanning trees of a complete graph.
