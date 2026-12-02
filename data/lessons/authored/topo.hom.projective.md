# Homology of projective spaces

Real projective space has two-torsion in every positive degree below its dimension. Its integral homology is therefore not free, unlike that of a sphere.

## Euler characteristic

The Euler characteristic of \(\mathbb{RP}^n\) is one for even \(n\) and zero for odd \(n\). The alternating sum of the cell counts cancels in pairs.

## The first homology

For \(n \ge 2\), \(H_1(\mathbb{RP}^n; \mathbb{Z}) \cong \mathbb{Z}/2\), of order two. The torsion reflects the antipodal quotient of the sphere.

## Modulo two coefficients

With \(\mathbb{Z}/2\) coefficients every degree from zero to \(n\) contributes one dimension. The total Betti number is then \(n + 1\).

To check your understanding, check the parity of the dimension, read the torsion order and count the degrees.

Projective spaces trade free homology for torsion.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (homology of real projective space).** For `n >= 1`:
`H_0(RP^n;Z) = Z`; for `0 < k < n`, `H_k = Z/2` when `k` is odd and `0` when `k` is
even; and `H_n(RP^n;Z) = Z` when `n` is odd, `0` when `n` is even. With `Z/2`
coefficients, `H_k(RP^n;Z/2) = Z/2` for every `0 <= k <= n`.

## Proof

Use the standard cell structure with one cell in each dimension `0..n`. The
cellular boundary `d_k : Z -> Z` on the `k`-cell is multiplication by
`1 + (-1)^k`: the attaching map of the `k`-cell is the antipodal two-to-one map on
`S^{k-1}`, whose degree is `1 + (-1)^k`. Hence `d_k` is zero for odd `k` and
multiplication by 2 for even `k > 0`. Reading the chain complex
`... --(x2)--> Z --0--> Z --(x2)--> Z --0--> Z` gives the stated homology; over
`Z/2` every multiplication by 2 becomes zero, so all the groups survive.

## Worked example

Take `n = 2`: cells `e^0, e^1, e^2`, with `d_1 = 0` and `d_2` multiplication by 2.

**Step 1.** `H_0 = Z / im d_1 = Z`.

**Step 2.** `H_1 = ker d_1 / im d_2 = Z / 2Z = Z/2`.

**Step 3.** `H_2 = ker d_2 = 0`, since multiplication by 2 is injective.

**Answer.** `H_*(RP^2;Z) = (Z, Z/2, 0)` and `chi = 1`.

**Check.** Over `Z/2`, `d_2` is the zero map, so `H_2 = Z/2` and
`H_1 = Z/2`; the total is `(Z/2)^3`, matching the statement that every degree from
0 to `n` contributes.

### Counterexample

Coefficients are not a detail. `H_*(RP^2; Z)` and `H_*(RP^2; Z/2)` differ in
degrees 1 and 2, so a computation done with field coefficients and quoted as an
integral answer is simply wrong, and any argument using "dimension over `Z/2`" to
conclude something about `Z` homology must be checked against the boundary maps.
The same trap appears for `RP^3`: over `Z` the top group is `Z`, over `Z/2` it is
`Z/2`, and only the integral statement detects orientability.
