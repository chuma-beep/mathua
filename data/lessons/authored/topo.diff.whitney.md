# The Whitney embedding theorem

Every smooth \(n\)-manifold embeds in Euclidean space of dimension \(2n\). The bound is sharp for projective spaces and gives the standard way to treat abstract manifolds as subsets of a Euclidean space.

## The embedding dimension

A smooth compact \(n\)-manifold embeds in \(\mathbb{R}^{2n}\). The dimension \(2n\) is the Whitney strong embedding bound.

## Immersions

An immersion only needs \(\mathbb{R}^{2n-1}\). The weaker bound allows crossings but keeps the derivative injective at every point.

## Codimension

The codimension of the Whitney embedding is \(n\). A surface therefore embeds in four-space, and a curve in the plane.

To check your understanding, double the manifold dimension, subtract one from twice the dimension and read the codimension.

Whitney doubles the dimension once and for all.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Whitney embedding).** Every smooth compact $m$-manifold embeds in $\mathbb{R}^{2m}$ and immerses in $\mathbb{R}^{2m-1}$.

## Proof

Compactness gives a finite cover by charts and a partition of unity subordinate to it. Multiplying each chart map by its bump function produces finitely many smooth functions on $M$; collecting them gives a map $F \colon M \to \mathbb{R}^N$ that is injective and an immersion, because near each point some chart coordinate is recovered and the derivative of that chart is injective. A generic linear projection $\mathbb{R}^N \to \mathbb{R}^{2m}$ keeps $F$ injective and immersive: the bad projections form a set of measure zero (Sard, applied to the difference map $M \times M \to \mathbb{R}^N$ and to the unit tangent bundle), and a finite union of measure-zero sets cannot fill the space of projections.

## Worked example

Take $M = S^2$, so $m = 2$.

**Step 1.** The inclusion $S^2 \subset \mathbb{R}^3$ is an embedding into $\mathbb{R}^{m+1}$, and $m + 1 = 3 \le 4 = 2m$.

**Step 2.** The derivative of the inclusion at $p$ is the inclusion of $T_pS^2$ into $\mathbb{R}^3$, injective, so it is also an immersion.

**Answer.** $S^2$ embeds in $\mathbb{R}^4$, and in fact in $\mathbb{R}^3$.

**Check.** $\chi(S^2) = 2 \ne 0$, so $S^2$ cannot be parallelisable, but the theorem makes no parallelisability claim; only the embedding dimension is bounded.

### Counterexample

The Klein bottle $K$ is a compact surface, so Whitney guarantees an embedding in $\mathbb{R}^4$, and it has one. It cannot be embedded in $\mathbb{R}^3$: every closed surface embedded in $\mathbb{R}^3$ is the boundary of a compact region, hence orientable, and $K$ is nonorientable. The bound $2m$ is the guarantee, not the optimum, and the optimum depends on the manifold.
