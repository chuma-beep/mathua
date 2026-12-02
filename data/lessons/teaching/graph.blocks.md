# Blocks and Biconnected Components

## Cut Vertices and Blocks

A cut vertex is a vertex whose removal disconnects the graph. Blocks are the maximal connected subgraphs that contain no cut vertex of the subgraph itself. Every edge belongs to exactly one block, and blocks meet only at cut vertices.

The block structure turns a graph into a tree of pieces, which is useful because many problems can be solved inside each block and then combined. Bridges are blocks with two vertices, while a cycle is a single block with no cut vertex.

## Block Structure of a Tree

Every edge of a tree is a bridge, so each edge is its own block. A tree on n vertices therefore has exactly n-1 blocks. Removing any internal vertex disconnects the tree, so every internal vertex is a cut vertex.

A path on n vertices has n-2 cut vertices, because the two endpoints are the only vertices whose removal leaves a connected path. This gives a clean way to test the definitions on a familiar family.

## Biconnected Components

A graph is biconnected when it remains connected after any single vertex is removed. A cycle is the simplest biconnected graph, and a complete graph is biconnected for three or more vertices. A single edge is not biconnected in the strict sense but is still a block.

Finding blocks is a standard depth-first search task: low-link values identify the edges that cannot be bypassed. The resulting decomposition supports network reliability questions and separates independent cycles from connecting bridges.

## Theorem (blocks are the maximal 2-connected pieces)

A block of a connected graph is a maximal subgraph with no cut vertex: a maximal 2-connected subgraph, or a bridge together with its endpoints, or an isolated vertex. Distinct blocks meet in at most one vertex, every edge lies in exactly one block, and the block-cut graph is a tree.

## Proof

If two blocks shared two vertices $u,v$, then any two vertices of their union could be joined through $u$ or $v$ without a cut vertex, making the union 2-connected and contradicting maximality. Every edge lies in some block (a bridge is its own), and the blocks partition the edges. A cycle in the block-cut graph would make the union of the blocks along it 2-connected, contradicting maximality, so the block-cut graph is acyclic and connected, hence a tree.

## Worked example

**Step 1.** Two triangles sharing the vertex $v$ have two blocks, the two triangles.

**Step 2.** They meet only in $v$, the single cut vertex.

**Step 3.** The block-cut graph has three nodes and two edges: a path, hence a tree.

**Answer.** 2 blocks, 1 cut vertex, block-cut tree with 3 nodes.

**Check.** The six edges of the two triangles partition as three and three, as the edge-partition property requires.

### Common mistake

treating a bridge as a 2-connected block; it is a block of the degenerate kind, with two vertices and one edge.
