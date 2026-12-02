# The genus formula

The genus is recovered from the Euler characteristic by a linear formula. With boundary circles present, the formula carries one extra term.

## Closed orientable surfaces

For a closed orientable surface, \(g = (2 - \chi)/2\). The numerator is always even because the Euler characteristic of an orientable surface is even.

## With boundary

For a connected orientable surface with \(b\) boundary circles, \(g = (2 - b - \chi)/2\). A pair of pants has \(\chi = -1\) and \(b = 3\), so the genus is zero.

## Nonorientable surfaces

For a closed nonorientable surface, the crosscap number is \(k = 2 - \chi\). The Klein bottle has \(\chi = 0\) and crosscap number two.

To check your understanding, subtract from two, include the boundary count and subtract from two.

One formula inverts the classification.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (classification of surfaces).** Every closed connected surface is homeomorphic to exactly one of: the sphere $S^2$; the connected sum of $g \geq 1$ tori; or the connected sum of $k \geq 1$ projective planes.

## Proof

Triangulate the surface, which is possible by Radó's theorem. If a triangulation contains an edge whose two adjacent faces form a disc, remove that disc, lowering the count of faces; repeating reduces the complex to one in which every edge is essential, an irreducible triangulation. A combinatorial surgery then shows that any irreducible triangulation of a surface is one of the standard models: the sphere, a $4g$-gon with opposite edges identified in pairs, or a $2k$-gon with all edges identified in the projective way.

The two invariants that separate the models are orientability and the Euler characteristic. For the orientable models $g = (2 - \chi)/2$; for the nonorientable ones $k = 2 - \chi$. So the pair (orientability, $\chi$) determines the homeomorphism type, and no two models share both.

## Worked example

Identify the surface with $\chi = -1$ that is nonorientable.

**Step 1.** Closed nonorientable surface: $\chi = 2 - k$.

**Step 2.** Solve $2 - k = -1$, so $k = 3$.

**Step 3.** Confirm by the connected-sum formula: $\mathbb{T}^2 \# \mathbb{RP}^2$ has $\chi = 0 + 1 - 2 = -1$ and is nonorientable, so it is $3\mathbb{RP}^2$.

**Answer.** The surface is the connected sum of three projective planes.

**Check.** $3\mathbb{RP}^2$ also equals the Klein bottle with one crosscap added, and its abelianised fundamental group is $\mathbb{Z}^2 \oplus \mathbb{Z}/2$, consistent with the connected-sum presentation.

### Counterexample

The Euler characteristic alone does not determine the surface: $\chi = -2$ is realised by the orientable genus-2 surface and by $4\mathbb{RP}^2$. Both are closed, connected and have the same Euler characteristic, and they are not homeomorphic because one is orientable and the other is not. Any classification claim resting on $\chi$ alone is therefore false.
