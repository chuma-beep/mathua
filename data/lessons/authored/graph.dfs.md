# Depth-first search

Depth-first search follows one path as far as possible before backtracking. Its discovery and finish times describe the structure of the search tree.

## Discovery and finish times

A clock increments when a vertex is first reached and again when the search leaves it. The discovery time is the first increment and the finish time is the second. The interval between them contains the intervals of all descendants.

## The DFS tree

The edge used to discover an unvisited vertex becomes a tree edge. The vertex from which it was discovered is the parent. The root has no parent and is recorded as minus 1.

## Why order matters

Visiting neighbours in increasing order makes the search deterministic. A different neighbour order can produce a different tree. The question always states the order so the answer is unique.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (depth-first search and its classification of edges)

Depth-first search explores as deep as possible before backtracking, and every edge of a directed graph is a tree, back, forward or cross edge depending on the timestamps $d[u],f[u]$: tree and forward edges satisfy $d[u]<d[v]<f[v]<f[u]$, back edges satisfy $d[v]<d[u]<f[v]$, and cross edges satisfy $f[v]<d[u]$.

## Proof

The recursion maintains the invariant that the stack holds exactly the vertices whose interval contains the current time, so intervals are nested or disjoint and never overlap partially. That bracket structure forces each edge into one of the four classes according to how its endpoints' intervals relate.

## Worked example

**Step 1.** On the path $1\to2\to3$ with an edge $3\to1$.
**Step 2.** Timestamps give $d[1]=1$, $d[2]=2$, $d[3]=3$, then the edge to 1 is a back edge.
**Step 3.** A vertex is a cut vertex exactly when it has a child whose subtree has no back edge above it.

**Answer.** The cycle $1\to2\to3\to1$ produces one back edge, and no cut vertices.

**Check.** The back edge $3\to1$ reaches a vertex with $d[1]<d[3]$ still on the stack, which is the definition of a back edge.

### Common mistake

classifying edges by vertex order rather than by timestamps; a cross edge can point to a lower-numbered vertex.
