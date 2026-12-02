# Connected sums of surfaces

The connected sum removes a disc from each surface and glues the two boundary circles. The operation is commutative, associative, and additive on genus.

## The Euler characteristic

For closed surfaces \(M_1\) and \(M_2\), \(\chi(M_1 \# M_2) = \chi(M_1) + \chi(M_2) - 2\). Two discs are removed and one annulus is inserted, which accounts for the subtraction of two.

## Genus adds

The connected sum of orientable surfaces of genera \(g_1\) and \(g_2\) has genus \(g_1 + g_2\). The neck identifies one boundary circle from each handle body, and the two handles become independent.

## Nonorientable sums

The connected sum of \(k\) projective planes has nonorientable genus \(k\). The sum of a torus and a projective plane is the nonorientable surface with crosscap number three.

To check your understanding, subtract two from the sum, add the two genera and add crosscap numbers.

The connected sum is the addition of the surface monoid.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** For closed surfaces $M$ and $N$, the connected sum satisfies
\[
\chi(M \# N) = \chi(M) + \chi(N) - 2,
\]
and $M \# N$ is orientable if and only if both $M$ and $N$ are orientable.

## Proof

Remove an open disc from each surface. Removing an open disc lowers the Euler characteristic by exactly one, because the disc is an open cell of Euler characteristic $1$: $\chi(M \setminus D^2) = \chi(M) - 1$.

Now glue the two punctured surfaces along their boundary circles. Apply the inclusion–exclusion formula for Euler characteristics of a union $A \cup B$ with $A \cap B$ a nice subspace:
\[
\chi(A \cup B) = \chi(A) + \chi(B) - \chi(A \cap B).
\]
Here $A \cap B = S^1$ and $\chi(S^1) = 0$, so
\[
\chi(M \# N) = (\chi(M) - 1) + (\chi(N) - 1) - 0 = \chi(M) + \chi(N) - 2.
\]

Orientability: a connected sum is orientable exactly when each punctured piece is orientable, since the gluing circle can be oriented consistently if and only if both sides carry compatible orientations. A nonorientable summand contains a Möbius band away from the disc, and that band survives the sum.

## Worked example

Compute $\chi(\mathbb{T}^2 \# \mathbb{T}^2)$.

**Step 1.** $\chi(\mathbb{T}^2) = 0$, from $V - E + F = 9 - 27 + 18$ on the 7-vertex triangulation, or from $2 - 2g$ with $g = 1$.

**Step 2.** Apply the formula: $0 + 0 - 2 = -2$.

**Step 3.** Compare with the genus formula for the orientable surface of genus 2: $2 - 2 \cdot 2 = -2$.

**Answer.** The sum is the genus-2 orientable surface with $\chi = -2$.

**Check.** $\mathbb{RP}^2 \# \mathbb{RP}^2$ should be the Klein bottle: $1 + 1 - 2 = 0$ and $2 - k$ with $k = 2$ gives $0$, matching the Klein bottle.

### Counterexample

Connected sum does not preserve orientability when one factor is nonorientable: $\mathbb{T}^2 \# \mathbb{RP}^2$ has $\chi = 0 + 1 - 2 = -1$ and is nonorientable, equal to $3\mathbb{RP}^2$. It cannot be a torus with a small defect removed, because the Möbius band inside the projective-plane summand survives every homeomorphism.
