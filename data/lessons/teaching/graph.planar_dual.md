# Planar Dual Graphs

## Faces and Euler's Formula

A planar drawing divides the plane into faces, including the unbounded outside face. Euler's formula for a connected planar graph says V - E + F = 2. Rearranging gives F = E - V + 2, which is the quickest way to count faces once the drawing is fixed.

The formula assumes that the graph is connected and that the drawing has no unnecessary crossings. For disconnected graphs the count changes by the number of components, so the connected case is the one used in most exercises.

## Constructing the Dual

The dual graph places one vertex inside each face of the original drawing and joins two dual vertices whenever the corresponding faces share an edge. Bridges become loops in the dual, because the same face lies on both sides of a bridge.

The dual depends on the drawing, not only on the abstract graph, although different planar drawings of the same connected graph give duals that are related by planar isomorphism. The number of dual vertices always equals the number of faces.

## Dual Edge Counts

Each edge of the original graph corresponds to one edge of the dual, so the two graphs have the same number of edges. The dual of the dual returns the original connected planar graph. These two facts let you move counts back and forth without redrawing.

Face counts, dual vertex counts and dual edge counts are therefore three views of the same Euler-formula calculation. Checking one against another is a useful way to catch arithmetic slips in a hand computation.

## Theorem (planar duality)

For a connected plane graph $G$ with $n$ vertices, $m$ edges and $f$ faces, the dual $G^*$ has $f$ vertices, $m$ edges and $n$ faces, and $e$ is a bridge of $G$ exactly when $e^*$ is a loop of $G^*$; cycles of $G$ correspond to cuts of $G^*$.

## Proof

Each face of $G$ becomes a vertex of $G^*$ and each edge of $G$ separates two faces, giving an edge of $G^*$ between them; counting the incidences in both directions yields the stated vertex and face counts. A bridge borders the same face on both sides, so its dual is a loop, and a cycle encloses faces on the inside and outside, so the dual edges cross a cut.

## Worked example

**Step 1.** The cube has $n=8$, $m=12$, $f=6$.
**Step 2.** Its dual has 6 vertices, 12 edges and 8 faces, the octahedron.
**Step 3.** Euler holds on both: $8-12+6=2$ and $6-12+8=2$.

**Answer.** The octahedron is the dual of the cube: six vertices for the six cube faces and eight faces for the eight cube vertices.

**Check.** Dualising the tetrahedron$\\'$s four triangular faces gives four vertices, each pair of faces sharing an edge, which is $K_4$ again.

### Common mistake

dualising a non-planar graph, or forgetting that the dual depends on the embedding when the graph is only planar.
