# Outerplanar Graphs

**Outerplanar:** A graph is outerplanar when it can be drawn in the plane so that every vertex lies on the outer face. Every outerplanar graph is planar, but the drawing is more restrictive.

## Drawing on the outer face

Put the vertices on a circle in order and draw the edges inside without crossings. Maximal outerplanar graphs are exactly the triangulations of a polygon: every bounded face is a triangle and the outer face contains all the vertices. Trees are outerplanar with the trivial drawing, and so is every cycle. A graph that needs an interior vertex, such as $K_4$, is not outerplanar.

## Worked: the edge bound

A maximal outerplanar graph on $n$ vertices is a triangulation of an $n$-gon. The polygon has $n$ sides, and a triangulation of an $n$-gon uses $n - 3$ non-crossing diagonals, for $n + (n-3) = 2n - 3$ edges. No outerplanar graph has more, because adding an edge inside a maximal one would cross an existing edge or leave the outer face. For $n = 5$ the bound is $2 \cdot 5 - 3 = 7$ edges.

## Forbidden minors and treewidth

Outerplanar graphs are characterised by forbidden minors: a graph is outerplanar exactly when it has no $K_4$ minor and no $K_{2,3}$ minor. Since outerplanar graphs are a subclass of planar graphs with a single outer face, they have treewidth at most two. The maximal outerplanar graphs are the graphs of treewidth two that are planar and have a drawing with all vertices outside, which is why they are also called triangulated polygons.

## Theorem (outerplanar graphs have a linear edge bound)

A graph is outerplanar when it has a drawing with every vertex on the outer face. Then $m\le 2n-3$ for $n\ge2$, every outerplanar graph is $3$-colourable, and it is characterised by having no $K_4$ and no $K_{2,3}$ minor.

## Proof

Add a new vertex joined to all $n$ old ones; the result is planar with $n+1$ vertices and $m+n$ edges, so $m+n\le 3(n+1)-6=3n-3$, giving $m\le 2n-3$. A maximal outerplanar graph is a triangulation whose dual is a tree, hence $3$-colourable by induction on the tree, and every subgraph inherits a colouring. Both $K_4$ and $K_{2,3}$ violate the bound and are not outerplanar.

## Worked example

**Step 1.** The wheel $W_5$ has $n=6$ vertices and $m=10$ edges.
**Step 2.** The bound gives $2n-3=9$, and indeed the hub is not on the outer face, so $W_5$ is planar but not outerplanar.
**Step 3.** A triangulated pentagon has $n=5$, $m=7=2\\cdot5-3$, the maximum.

**Answer.** $W_5$ is not outerplanar; the triangulated pentagon attains the bound $m=2n-3=7$.

**Check.** A pentagon drawn in the plane with a diagonal costs one edge per added triangle, and $3+2+2=7$ matches Euler with the outer face counted once.

### Common mistake

Confusing planar with outerplanar, or applying $3n-6$ instead of $2n-3$.
