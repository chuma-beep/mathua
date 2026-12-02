# Tubular neighbourhoods

A tubular neighbourhood thickens a submanifold into an open set that looks like its normal bundle. It is the smooth analogue of a regular neighbourhood in topology.

## Normal rank

If \(M\) has dimension \(m\) inside \(N\) of dimension \(n\), the normal bundle has rank \(n - m\). The tubular neighbourhood has the same dimension as \(N\).

## The boundary sphere bundle

Taking unit normal vectors leaves a sphere of dimension \(n - m - 1\) in each fibre. The boundary of the tubular neighbourhood is therefore a sphere bundle of dimension \(n - 1\).

## Collars

A tubular neighbourhood of the boundary of a manifold gives a collar. The collar identifies a neighbourhood of the boundary with the product of the boundary and an interval.

To check your understanding, subtract the dimensions, subtract one more and identify the product.

Tubular neighbourhoods convert normal data into open sets.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (tubular neighbourhood).** Let $S \subset M$ be an embedded submanifold of a smooth manifold $M$ with normal bundle $\nu S$. Then there is an open neighbourhood $U$ of $S$ in $M$ and a diffeomorphism $\Phi \colon \nu S \to U$ restricting to the zero section on $S$.

## Proof

Choose a Riemannian metric on $M$ and let $\exp$ be its exponential map. The derivative of the map $E \colon \nu S \to M$, $(p, v) \mapsto \exp_p(v)$, along the zero section identifies $T_{(p,0)}\nu S$ with $T_pS \oplus \nu_pS = T_pM$, so $E$ is a local diffeomorphism near each point of the zero section. It is injective on a small neighbourhood of the zero section because a geodesic leaving $S$ normally cannot return to $S$ before its injectivity radius. The inverse function theorem plus a compactness or a careful choice of radius gives a global diffeomorphism from a neighbourhood of the zero section onto a neighbourhood of $S$.

## Worked example

Let $S = S^1 \subset \mathbb{R}^2$ be the unit circle.

**Step 1.** The normal bundle is $\nu S = \{(p, t\, n_p) : p \in S^1, t \in \mathbb{R}\}$ with $n_p$ the outward unit normal, so $\nu S \cong S^1 \times \mathbb{R}$.

**Step 2.** $E(p, t) = (1 + t)p$, which is a diffeomorphism from $S^1 \times (-1, 1)$ onto the annulus $\{1 - \varepsilon < r < 1 + \varepsilon\}$.

**Answer.** The annulus is a tubular neighbourhood of the circle, with $\Phi^{-1}(x) = (x/|x|, |x| - 1)$.

**Check.** $\Phi$ restricted to $t = 0$ is $p \mapsto p$, the identity on $S^1$, as the definition requires.

### Counterexample

The Fox–Artin wild arc in $\mathbb{R}^3$ is a homeomorphic image of $[0,1]$ whose complement is not simply connected, and it has no tubular neighbourhood: no neighbourhood of the arc is homeomorphic to a product of the arc with a disc. The theorem is stated for embedded smooth submanifolds, and a wild embedding is not one. Smoothness of the embedding, not merely injectivity of the map, is what supplies the normal bundle and the exponential map.
