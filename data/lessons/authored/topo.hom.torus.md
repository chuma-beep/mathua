# Homology of tori

The \(n\)-torus is a product of circles, so its Betti numbers are binomial coefficients. Its homology is free in every degree.

## Betti numbers

The \(k\)-th Betti number of the \(n\)-torus is \(\binom{n}{k}\). For \(n = 3\) the numbers are one, three, three and one.

## Total Betti number

The sum of the Betti numbers is \(2^n\). The four-torus has total Betti number sixteen.

## The first Betti number

The first Betti number of the \(n\)-torus is \(n\). That is the rank of the abelianized fundamental group.

To check your understanding, read the binomial coefficient, raise two to the dimension and read the dimension.

The torus turns homology into binomial coefficients.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** For the `n`-torus `T^n = (S^1)^n`,
`H_k(T^n;Z) = Z` raised to the binomial coefficient `C(n,k)`, and `H_k = 0` above
degree `n`. In particular `chi(T^n) = 0` for `n >= 1`.

## Proof

Induct on `n` with the Kunneth formula, or compute cellularly: the product cell
structure has exactly `C(n,k)` cells in dimension `k`, since a `k`-cell is a choice
of `k` of the `n` circle factors, and every boundary map in that cell structure is
zero because each circle's cellular chain complex has zero differentials. Hence
`H_k` is free of rank `C(n,k)`. The Euler characteristic follows from
`sum (-1)^k C(n,k) = (1-1)^n = 0`.

## Worked example

Take `n = 3`.

**Step 1.** Count cells: `C(3,0) = 1`, `C(3,1) = 3`, `C(3,2) = 3`, `C(3,3) = 1`.

**Step 2.** Homology is `(Z, Z^3, Z^3, Z)`, since all differentials vanish.

**Step 3.** Euler characteristic: `1 - 3 + 3 - 1 = 0`.

**Answer.** `H_*(T^3) = (Z, Z^3, Z^3, Z)`.

**Check.** Via Kunneth with `T^2` and `S^1`: `(1,2,1)` convolved with `(1,1)` gives
`(1,3,3,1)`, the same answer. Total Betti number is `8 = 2^3`, as expected for a
product of three circles.

### Counterexample

`H_1` free of rank 2 does not characterise the torus. The Klein bottle has
`H_1 = Z + Z/2`, which has rank 1, and the once-punctured torus has
`H_1 = Z + Z` with rank 2 and `H_2 = 0`, so no closed surface. For a closed
orientable surface of genus `g`, `H_1` has rank `2g`, and the torus is the case
`g = 1`; concluding "rank 2, therefore torus" ignores both torsion and the top
homology group, and fails for the Klein bottle and for punctured surfaces alike.
