# Euler Characteristic

**Euler characteristic:** For a finite cell complex, $\chi = V - E + F$, and more generally the alternating sum of the number of cells in each dimension. For a closed orientable surface, $\chi = 2 - 2g$, where $g$ is the genus.

## Vertices minus edges plus faces

The alternating sum is unchanged by subdividing a cell complex: adding a vertex to an edge adds one vertex and one edge, and adding an edge across a face adds one edge and one face. That invariance is why $\chi$ can be computed from any convenient triangulation.

## Worked: the tetrahedron and the torus

1. A tetrahedron has $V = 4$, $E = 6$ and $F = 4$, so $\chi = 4 - 6 + 4 = 2$.
2. A triangulated torus has $V = 9$, $E = 27$ and $F = 18$, so $\chi = 9 - 27 + 18 = 0$.
3. A triangulated projective plane has $V = 6$, $E = 15$ and $F = 10$, so $\chi = 1$.

## Why it is a topological invariant

The Euler characteristic is the alternating sum of the Betti numbers, $\chi = b_0 - b_1 + b_2 - \cdots$, and Betti numbers are unchanged by homeomorphism. It therefore detects some differences: a sphere has $\chi = 2$, a torus has $\chi = 0$, and no amount of bending turns one into the other. It is not a complete invariant: the torus and the Klein bottle both have $\chi = 0$ but are not homeomorphic.

## Theorem

**Theorem.** The Euler characteristic $\chi(X) = \sum (-1)^k \mathrm{rank}\, H_k(X;\mathbb{Q})$ is a homotopy invariant. For a fibration $F \to E \to B$ with finite-dimensional rational homology and a connected base, $\chi(E) = \chi(F)\chi(B)$ when the action of $\pi_1(B)$ on $H_*(F;\mathbb{Q})$ is trivial.

## Proof

Homotopy invariance: a homotopy equivalence induces isomorphisms on homology, hence on the rational vector spaces $H_k \otimes \mathbb{Q}$, so the alternating sum of ranks is unchanged.

For the product formula, the Leray-Serre spectral sequence of the fibration has $E^2_{p,q} = H_p(B; H_q(F;\mathbb{Q}))$, which by the trivial action is $H_p(B;\mathbb{Q}) \otimes H_q(F;\mathbb{Q})$, and it converges to $H_*(E;\mathbb{Q})$. In a spectral sequence of vector spaces converging in finite total degree, the alternating sum of the total dimensions is invariant from the $E^2$ page onward, because each differential is a linear map into the next page and cancels dimensions in pairs. The $E^2$ total dimension alternating sum is $\chi(B)\chi(F)$ and the limit is $\chi(E)$.

## Worked example

Compute $\chi$ of the torus $T^2 = S^1 \times S^1$.

**Step 1.** $\chi(S^1) = 1 - 1 = 0$.

**Step 2.** $\chi(T^2) = \chi(S^1) \cdot \chi(S^1)$ by the product formula, so $0 \cdot 0 = 0$.

**Step 3.** Check from cells: $T^2$ has $1$ vertex, $2$ edges, $1$ face, giving $1 - 2 + 1 = 0$.

**Answer.** $\chi(T^2) = 0$, and the same formula gives $\chi(\mathbb{RP}^2) = 1$ and $\chi(S^2) = 2$.

**Check.** The genus formula $\chi = 2 - 2g$ gives $0$ for $g = 1$, agreeing.

### Counterexample

The Euler characteristic does not determine the homotopy type, and multiplicativity needs its hypotheses. The point and the real projective plane both have $\chi = 1$: the point trivially, and $\mathbb{RP}^2$ because $1 - 1 + 1 = 1$ over its cell decomposition. They are not homotopy equivalent, since $\pi_1(\mathbb{RP}^2) = \mathbb{Z}/2$ while a point is simply connected. For multiplicativity, the Klein bottle $K$ fibres over $S^1$ with fibre $S^1$, and here $\chi(K) = 0 = \chi(S^1)\chi(S^1)$ holds only because both factors vanish; the formula fails to give information when the fibre or the base has vanishing Euler characteristic, and it is not a tool for detecting twisting.
