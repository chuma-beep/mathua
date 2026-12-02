# Cut Vertices

**Cut vertex:** A vertex $v$ is a cut vertex of a connected graph when deleting $v$ disconnects the remaining graph. Equivalently, some pair of vertices other than $v$ has every path between them passing through $v$.

## Vertices whose removal disconnects

Cut vertices are the bottlenecks of a connected graph. A graph with no cut vertex is 2-connected, and every connected graph decomposes into maximal 2-connected pieces, its blocks, joined at cut vertices. Finding cut vertices is a depth-first search that tracks discovery and low values.

## Worked: paths and stars

1. The path $P_4$ has two internal vertices, and removing either splits the path, so it has 2 cut vertices.
2. The path $P_5$ has three internal vertices, hence 3 cut vertices.
3. The star $K_{1,4}$ has exactly one cut vertex, its centre; removing a leaf leaves the rest connected.

A cycle has no cut vertex, because removing one vertex leaves a path, which is still connected.

## Blocks and 2-connectivity

A block is a maximal subgraph with no cut vertex; every edge lies in exactly one block. A connected graph is 2-connected exactly when it has no cut vertex, which by Menger is the same as every pair of vertices having two internally disjoint paths. The block-cut tree records how the blocks meet at cut vertices.

## Theorem (cut vertices and the component count)

A vertex $v$ is a cut vertex when $G-v$ has more components than $G$. Equivalently, there exist vertices $x,y\neq v$ such that every $x$--$y$ path passes through $v$.

## Proof

If $G-v$ has more components, two neighbours of $v$ lie in different components of $G-v$, and every path between them in $G$ must use $v$. Conversely, if every $x$--$y$ path passes through $v$, then $x$ and $y$ lie in different components of $G-v$, so the count rises. Vertices of degree 0 or 1 are never cut vertices in a graph with more than two vertices, since removing them removes a whole component.

## Worked example

**Step 1.** In the path $1-2-3$ the middle vertex is a cut vertex: removing it leaves two isolated vertices.

**Step 2.** $C_4$ has no cut vertex, because removing any vertex leaves a path on three vertices.

**Step 3.** Two triangles sharing a single vertex $v$: removing $v$ leaves two separate triangles, so the component count goes from 1 to 2.

**Answer.** $v$ is a cut vertex with two components remaining; the cycle and the path ends are not.

**Check.** In the path, $G-2$ has components $\{1\}$ and $\{3\}$, two against the original one.

### Common mistake

assuming a vertex of high degree must be a cut vertex, which fails for $K_4$.
