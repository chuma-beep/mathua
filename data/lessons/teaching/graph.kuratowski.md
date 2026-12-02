# Kuratowski's Theorem

**Kuratowski's theorem:** A finite graph is planar if and only if it contains no subdivision of $K_5$ or $K_{3,3}$. Those two graphs are the complete graph on five vertices and the complete bipartite graph with three vertices on each side.

## Subdivisions

A subdivision of a graph replaces an edge by a path whose internal vertices are new and have degree two. Subdivision neither creates nor destroys a planar embedding: stretching an edge cannot make a drawing cross, and shortening a path back to an edge cannot remove a crossing. Kuratowski's theorem therefore says that the two graphs are the only obstructions up to subdivision, and that every nonplanar graph hides one of them.

## Worked: why K_{3,3} is not planar

Suppose $K_{3,3}$ were planar. It has $n = 6$ vertices and $m = 9$ edges. A planar embedding with $n$ vertices and $m$ edges satisfies $m \le 3n - 6$ when $n \ge 3$, which gives $9 \le 12$, so the crude bound does not settle it. The sharper bipartite bound does: a triangle-free planar graph has every face of length at least four, so $2m \ge 4f$. With Euler's formula $n - m + f = 2$ this gives $m \le 2n - 4 = 8$, and $9 > 8$ is the contradiction. So $K_{3,3}$ is nonplanar.

## Forbidden subdivisions and minors

The theorem is often stated in terms of minors instead of subdivisions. Wagner's theorem says that a graph is planar exactly when it has neither $K_5$ nor $K_{3,3}$ as a minor. The two statements are equivalent because a graph contains a subdivision of $H$ exactly when it has an $H$ minor whose branch vertices have degree at least three, and for $K_5$ and $K_{3,3}$ the two conditions coincide.

## Theorem (Kuratowski and Wagner: planarity is a forbidden-minor property)

A finite graph is planar if and only if it contains neither $K_5$ nor $K_{3,3}$ as a subdivision, equivalently (Wagner) neither as a minor.

## Proof

Necessity: both $K_5$ and $K_{3,3}$ are nonplanar, and planarity is preserved by subdividing or deleting edges, so a planar graph cannot contain a subdivision of either. Sufficiency is Kuratowski's theorem: take a minimal nonplanar graph; a $3$-connected such graph has a unique embedding up to the sphere, and analysing the three available separations forces either $K_5$ or $K_{3,3}$ as a subdivision. The minor form follows because subdividing an edge of degree $2$ can be undone by contracting one of the two new edges.

## Worked example

**Step 1.** $K_{3,3}$ has $n=6$ vertices and $m=9$ edges, so the planar bound $m\le 3n-6=12$ does not exclude it.
**Step 2.** But $K_{3,3}$ is bipartite, so every face in any drawing would have length at least $4$, giving $2m\ge 4f$ and, with $f=2-n+m=5$, the bound $18\ge 20$, a contradiction.
**Step 3.** Hence $m\le 2n-4=8$ for bipartite planar graphs, and $9>8$ rules $K_{3,3}$ out.

**Answer.** $K_{3,3}$ is nonplanar by the bipartite edge bound $m\le 2n-4=8$.

**Check.** For $K_5$, $n=5$ and $m=10>3n-6=9$, so the general bound already excludes it.

### Common mistake

Checking only $m\le 3n-6$ and declaring a graph planar; the counting bound is necessary, never sufficient.
