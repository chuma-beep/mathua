# Poincare duality

Poincare duality studies Poincare duality pairs cohomology in complementary degrees on a closed orientable manifold. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Betti numbers

Betti numbers starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Euler parity

Euler parity carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Dimension

Dimension interprets the result and checks it against the definition. Compare with a second example and state what the answer means in poincare duality.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem

**Theorem (Poincaré duality).** Let $M$ be a closed orientable topological $n$-manifold. Then for every $k$ there is an isomorphism $H_k(M; \mathbb{Z}) \cong H^{n-k}(M; \mathbb{Z})$, induced by cap product with the fundamental class $[M] \in H_n(M)$.

## Proof

Triangulate $M$ (Radó in dimension two, and existence of a handle decomposition in general). The dual block complex assigns to each $k$-simplex $\sigma$ the union of the $(n-k)$-cells dual to simplices having $\sigma$ as a face; this gives a chain isomorphism $C_k(K) \to C^{n-k}(K')$ between the simplicial chain complex and the cochain complex of the dual complex, both computing the homology of $M$. Cap product with the sum of all top-dimensional simplices, oriented consistently, is exactly that chain map, and its compatibility with boundaries gives the stated isomorphism.

## Worked example

Take $M = T^2$, $n = 2$.

**Step 1.** $H_0 = \mathbb{Z}$, $H_1 = \mathbb{Z}^2$, $H_2 = \mathbb{Z}$.

**Step 2.** The dual statement predicts $H^2 = H_0 = \mathbb{Z}$, $H^1 = H_1 = \mathbb{Z}^2$, $H^0 = H_2 = \mathbb{Z}$.

**Answer.** Cohomology agrees with homology shifted by degree, as duality requires.

**Check.** $\chi(T^2) = 1 - 2 + 1 = 0$, and the alternating sum of Betti numbers is unchanged under the shift.

### Counterexample

Take $M = \mathbb{R}^n$, which is an orientable $n$-manifold but not closed. Then $H_0(\mathbb{R}^n) = \mathbb{Z}$ while $H^n(\mathbb{R}^n) = 0$ for $n \ge 1$, so duality fails. Compactness is essential: the fundamental class exists only when the manifold is compact, and for non-compact manifolds the correct statement uses compactly supported cohomology, $H_k \cong H^{n-k}_c$.
