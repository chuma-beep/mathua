# Manifolds with boundary

## Charts with Half-Space

A manifold with boundary is locally homeomorphic either to Euclidean space or to a half-space. Points of the second type form the boundary. The definition is local, so a single space can have interior points and boundary points at once.

The closed interval is the simplest example. Its interior is an open interval, and its boundary is the two endpoints. The closed disk is a two-dimensional manifold with boundary, and its boundary is the circle.

The boundary of an n-dimensional manifold with boundary is an (n-1)-dimensional manifold without boundary. This dimension drop is the key structural fact and is used constantly in Stokes' theorem and in cobordism theory.

## The Boundary

The boundary is a topological invariant of the manifold with boundary. A point cannot be both interior and boundary, because the half-space and Euclidean space are not homeomorphic. That statement is a nontrivial theorem, not a definition.

Boundary components can be empty. A manifold without boundary is a manifold with boundary whose boundary is empty, so the terminology is inclusive. Spheres, tori and projective spaces are examples.

The boundary operation is compatible with products. The boundary of a product is the union of the product of one boundary with the other factor and the product of the other boundary with the first factor, with overlaps counted once.

## Products and Examples

The product of two manifolds with boundary is a manifold with boundary. The closed square is the product of two closed intervals, and its boundary is the four sides. The closed cube is the product of three intervals.

The n-dimensional cube has 2n boundary faces. The n-dimensional ball has boundary the (n-1)-sphere. These two families supply most of the concrete examples in a first course.

Orientation behaves well for manifolds with boundary. An orientation of the manifold induces an orientation of the boundary, and the induced boundary orientation is used in the statement of Stokes' theorem. Reversing the orientation of the manifold reverses the boundary orientation.

## Theorem

**Theorem.** If $M$ is an $n$-manifold with boundary, then $\partial M$ is an $(n-1)$-manifold without boundary, and $\partial(M \times N) = (\partial M \times N) \cup (M \times \partial N)$.

## Proof

A boundary point has a chart onto an open set of the half-space $\mathbb{H}^n = \{x_n \geq 0\}$ sending it into $\{x_n = 0\}$. Restricted to the boundary, the chart lands in $\mathbb{H}^{n-1} \times \{0\} \cong \mathbb{R}^{n-1}$, which gives the local Euclidean structure. No boundary point is an interior point: if a half-ball were homeomorphic to an open ball in $\mathbb{R}^n$, invariance of domain would make the half-ball open in $\mathbb{R}^n$, and it is not, because a sequence approaching a boundary point from outside the half-space converges inside $\mathbb{R}^n$ but not inside the half-ball.

For the product formula, a point of $M \times N$ is a boundary point exactly when at least one factor is a boundary point: the tangent space splits, and the product is locally a product of half-spaces, which is a half-space only when one factor is a half-space.

## Worked example

Let $M = [0,1] \times [0,1]$.

**Step 1.** Interior points have both coordinates strictly between $0$ and $1$, a neighbourhood homeomorphic to $\mathbb{R}^2$.

**Step 2.** Points with exactly one coordinate at an endpoint have a neighbourhood homeomorphic to $\mathbb{H}^2$, so they are boundary points.

**Step 3.** The four corners are also boundary points, each with a neighbourhood homeomorphic to a quadrant, which is $\mathbb{H}^2$ after a linear change of coordinates.

**Answer.** $\partial M$ is the union of the four edges, a disjoint union of four closed intervals, hence a 1-manifold without boundary.

**Check.** The collar neighbourhood theorem predicts $\partial M$ has a neighbourhood $\partial M \times [0,1)$ inside $M$; along an edge that is exactly the strip of points within distance $\varepsilon$ of it.

### Counterexample

The topological boundary of a subset is not the manifold boundary. The open unit disc in $\mathbb{R}^2$ has topological boundary the unit circle, yet as a manifold it has empty boundary, because every one of its points, including those near the circle, has a neighbourhood homeomorphic to $\mathbb{R}^2$. Conversely the closed unit disc has manifold boundary equal to the circle and topological boundary also the circle, so the two notions coincide there only because the disc is closed. Conflating them leads to claiming that a surface without boundary has an edge.
