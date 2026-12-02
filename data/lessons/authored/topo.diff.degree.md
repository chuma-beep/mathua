# The degree of a smooth map

The degree of a map between closed oriented manifolds of the same dimension counts preimages with sign. It is invariant under homotopy and computes the induced map on top homology.

## The circle

The map \(z \mapsto z^k\) on the circle has degree \(k\). Each regular value has \(k\) preimages, all with the same sign.

## The antipodal map

The antipodal map on \(S^n\) has degree \((-1)^{n+1}\). It is orientation preserving on odd-dimensional spheres and reversing on even-dimensional ones.

## Constant maps

A constant map has degree zero because no regular value has a preimage. Degree zero is also the value for any map that factors through a lower-dimensional space.

To check your understanding, read the exponent, compute the exponent and count the preimages.

Degree is the signed count of preimages.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** Let $M, N$ be closed connected oriented $n$-manifolds and $f \colon M \to N$ smooth. For a regular value $y \in N$, set $\deg f = \sum_{x \in f^{-1}(y)} \operatorname{sign} \det(df_x)$. This number does not depend on the regular value $y$, is invariant under homotopy of $f$, and $\deg f \ne 0$ implies $f$ is surjective.

## Proof

The signed count is the pairing of the fundamental class of $M$ with the pullback of the orientation class of $N$, so it depends only on the homology class of $f$; any two regular values are joined by a path avoiding critical values and the signed sum is constant along it. Homotopic maps induce the same map on homology, hence the same degree. If $f$ is not surjective, pick $y$ outside the image; then $f^{-1}(y) = \emptyset$ and the count is $0$.

## Worked example

Let $f \colon S^1 \to S^1$, $f(z) = z^k$ with $k \ge 1$, and take the regular value $y = 1$.

**Step 1.** The solutions of $z^k = 1$ are the $k$-th roots of unity, $k$ points equally spaced.

**Step 2.** In the angular coordinate $f$ multiplies angles by $k$, so $f' = k > 0$ at every point; every preimage is orientation preserving.

**Answer.** $\deg f = k \cdot (+1) = k$.

**Check.** For $k = 1$ the map is the identity and the count is one point with sign $+1$, giving degree $1$ as expected.

### Counterexample

The constant map $f(z) = 1$ has degree $0$: every point is critical, and choosing any regular value other than $1$ gives an empty preimage. Yet $f$ is not surjective, so nothing is contradicted. The converse of the last clause fails: degree $0$ does not force $f$ to miss a point, since a map of degree $0$ can still be surjective, for example a map that wraps once positively and once negatively.
