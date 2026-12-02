# Bridges

**Bridge:** An edge $e$ is a bridge of a connected graph when deleting $e$ disconnects the graph. Equivalently, $e$ lies on no cycle, because an edge on a cycle has an alternate route between its endpoints.

## Edges whose removal disconnects

Bridges are the edge analogue of cut vertices. Every edge of a tree is a bridge; a cycle has none. A connected graph with no bridge is 2-edge-connected, and its maximal 2-edge-connected pieces are its 2-edge-connected components, joined by bridges.

## Worked: trees and cycles

1. The path $P_4$ has three edges and every one is a bridge.
2. The cycle $C_5$ has five edges and none is a bridge.
3. The star $K_{1,4}$ has four bridges, one at each leaf.
4. A tree on six vertices has five edges and all five are bridges.

A square with one diagonal has no bridge: every edge lies on a triangle or on the square.

## Bridges and cut vertices

A bridge's endpoints need not be cut vertices: in a path of two edges, the middle vertex is a cut vertex and both edges are bridges, but in a single edge both endpoints have degree 1 and the edge is a bridge without either endpoint being a cut vertex of a larger graph. A bridge always produces a separation of the graph into two sides, which is why bridges appear in matching conditions such as Tutte's theorem.

## Theorem (bridges are exactly the edges on no cycle)

An edge $e$ is a bridge if and only if it lies on no cycle of $G$. Equivalently, $G-e$ has more components than $G$, so a bridge is exactly an edge not belonging to the cycle space, whose dimension is $m-n+c$.

## Proof

If $e=uv$ lies on a cycle $C$, then $C-e$ is a $u$--$v$ path in $G-e$, so $G-e$ stays connected across the cut and $e$ is not a bridge. Conversely if $e$ is not a bridge then $G-e$ contains a $u$--$v$ path $P$, and $P+e$ is a cycle through $e$.

## Worked example

**Step 1.** Every edge of a tree is a bridge, since a tree has no cycles.

**Step 2.** In a triangle with a pendant edge $vw$, the pendant edge is a bridge and the three triangle edges are not.

**Step 3.** For the connected graph with $n=5$, $m=6$ and $c=1$, the cycle rank is $6-5+1=2$, and the two extra edges beyond the spanning tree lie on cycles.

**Answer.** The pendant edge is the only bridge; the triangle edges all lie on the 3-cycle.

**Check.** Deleting the pendant edge raises the component count from 1 to 2 while deleting a triangle edge leaves the graph connected.

### Common mistake

calling an edge a bridge because its removal disconnects some pair, when it must disconnect the whole graph into more components.
