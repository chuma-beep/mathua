# The Kunneth formula

The Künneth formula computes the homology of a product from the homology of the factors. Over a field the answer is a direct sum of tensor products indexed by degree.

## Products of spheres

The homology of \(S^m \times S^n\) has one generator in degrees zero, \(m\), \(n\) and \(m+n\), with repeats when \(m = n\). The total Betti sum is four for \(m \ne n\).

## Tori

The \(k\)-th Betti number of the \(n\)-torus is \(\binom{n}{k}\). For \(n = 2\) the numbers are one, two and one.

## Total Betti number

Summing the binomial coefficients gives \(2^n\) for the \(n\)-torus. The total Betti number therefore doubles with each added circle.

To check your understanding, list the degrees, read the binomial coefficient and sum the binomial coefficients.

Künneth converts products of spaces into sums of tensor products.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Kunneth over a field).** For spaces whose homology is of finite type and
a field `k`,

  `H_n(X x Y; k) = sum_{i+j=n} H_i(X;k) tensor H_j(Y;k)`.

Over `Z` there is instead the short exact sequence

  `0 -> sum_{i+j=n} H_i tensor H_j -> H_n -> sum_{i+j=n-1} Tor(H_i, H_j) -> 0`,

and the sequence splits, though not naturally.

## Proof

For CW complexes the cellular chain complex of the product satisfies
`C_*(X x Y) = C_*(X) tensor C_*(Y)`, because a product of cells is a cell and
boundaries satisfy the Leibniz rule with the usual sign. The algebraic Kunneth
theorem for complexes of free modules then gives exactly the two statements, the
Tor terms coming from the failure of `tensor` to be exact. Over a field every
module is free and Tor vanishes, which is why the first display is clean.

## Worked example

Take `X = Y = S^1`, so `H_0 = Z`, `H_1 = Z`, and the rest is zero.

**Step 1.** Compute the tensor contributions by total degree:
degree 0: `H_0 tensor H_0 = Z`; degree 1: `H_1 tensor H_0 + H_0 tensor H_1 = Z + Z`;
degree 2: `H_1 tensor H_1 = Z`; all other degrees 0.

**Step 2.** Homology of the torus is therefore `(1, 2, 1)`, and the Euler
characteristic is `1 - 2 + 1 = 0`.

**Step 3.** Check against the cell count: the product of the two one-circle
structures has `1`, `2` and `1` cells in dimensions `0, 1, 2`.

**Answer.** `H_*(T^2) = (Z, Z^2, Z)`.

**Check.** Kunneth is multiplicative on the Euler characteristic for finite-type
spaces, and both sides give `0` here. For `S^2 x S^2` the same recipe gives
`(1, 0, 2, 0, 1)` and `chi = 4 = 2 x 2`.

### Counterexample

Over `Z` the tensor-only formula is false: `H_2(RP^2 x RP^2)` is not
`H_1 tensor H_1` alone. The exact sequence reads
`0 -> Z/2 -> H_2 -> Tor(Z/2, Z/2) -> 0`, so `H_2 = (Z/2)^2`, twice what the naive
product predicts. The extra `Z/2` is the Tor term, and it appears in the same
degree as the tensor term because the torsion lives in degree 1 on both factors.
