# Vertex and Edge Connectivity

**Connectivity numbers:** The vertex connectivity $\kappa(G)$ is the minimum number of vertices whose deletion disconnects $G$ or leaves one vertex. The edge connectivity $\lambda(G)$ is the minimum number of edges whose deletion disconnects $G$. A disconnected graph has both numbers equal to 0.

## How hard a graph is to disconnect

These numbers measure redundancy. A large $\kappa$ means many vertex-disjoint routes between any two vertices; a large $\lambda$ means many edge-disjoint routes. For a complete graph $K_n$, $\kappa = \lambda = n-1$, because deleting all but one vertex is necessary to disconnect it.

## Worked: complete, cycle and bipartite

1. $\kappa(K_5) = 4$, since four deletions leave one vertex.
2. $\kappa(C_6) = 2$, since one deletion leaves a connected path and two can split it.
3. $\kappa(P_5) = 1$, since any internal vertex is a cut vertex.
4. $\kappa(K_{3,3}) = 3$, because deleting one side disconnects the graph and no smaller set does.

## The inequality chain

Menger's theorem gives $\kappa(G) \le \lambda(G) \le \delta(G)$, where $\delta$ is the minimum degree. A vertex cut can be built from the edges at a vertex, and an edge cut from the edges at a minimum-degree vertex. The chain is often strict: a graph can have minimum degree 4 but vertex connectivity 2.

## Theorem (the connectivity inequality)

Let $\kappa(G)$ be the minimum number of vertices whose removal disconnects $G$ or leaves one vertex, $\lambda(G)$ the minimum number of edges whose removal disconnects $G$, and $\delta(G)$ the minimum degree. Then $\kappa(G)\le\lambda(G)\le\delta(G)$.

## Proof

For the right inequality, deleting all $\delta(G)$ edges at a vertex of minimum degree isolates it, so $\lambda\le\delta$. For the left, take a minimum edge cut $F$ of size $\lambda$ and choose one endpoint from each edge of $F$; deleting those at most $\lambda$ vertices destroys every edge of $F$, so the graph is disconnected or trivial, giving $\kappa\le\lambda$.

## Worked example

**Step 1.** Two triangles joined by a bridge: $\delta=2$ at the four non-bridge vertices.

**Step 2.** The bridge is a single-edge cut and its removal disconnects, so $\lambda=1$.

**Step 3.** Removing the bridge endpoint separates one triangle, so $\kappa=1$.

**Answer.** $1=\kappa\le\lambda=1\le\delta=2$.

**Check.** For $K_n$ all three numbers are $n-1$: removing $n-2$ vertices leaves an edge, and every vertex has degree $n-1$.

### Common mistake

assuming the three numbers always agree; the bridged triangles show a strict gap at the top.
