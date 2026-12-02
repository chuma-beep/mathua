# Homology of spheres

The homology of the \(n\)-sphere is concentrated in degrees zero and \(n\). Every intermediate group vanishes, which makes spheres the simplest nontrivial examples.

## The two generators

The \(n\)-sphere has \(H_0 \cong \mathbb{Z}\) and \(H_n \cong \mathbb{Z}\), with all other reduced groups zero. The total Betti number is two.

## Vanishing degrees

Between degrees zero and \(n\) the homology vanishes. For the \(n\)-sphere there are \(n - 1\) such intermediate degrees.

## Euler characteristic

The Euler characteristic of \(S^n\) is \(1 + (-1)^n\). It is two for even spheres and zero for odd spheres.

To check your understanding, count the nonzero groups, count the interior degrees and evaluate one plus the sign.

A sphere has homology only at its two ends.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** For `n >= 1`, `H_0(S^n) = Z`, `H_n(S^n) = Z`, and `H_k(S^n) = 0` for
all other `k`. For `n = 0`, `H_0(S^0) = Z + Z`.

## Proof

Induct on `n`, using Mayer-Vietoris on the cover of `S^n` by two open sets that are
each homeomorphic to `R^n` and whose intersection is homotopy equivalent to
`S^{n-1}`. Both open sets are contractible, so their reduced homology vanishes, and
the Mayer-Vietoris sequence collapses to
`H_k(S^n) = H_{k-1}(S^{n-1})` for `k >= 2`, together with the statements in degrees
0 and 1, which follow from connectedness and from the same sequence at `k = 1`. The
base case `n = 1` is the cover of the circle by two arcs with intersection two
points, giving `H_1(S^1) = Z`.

## Worked example

Compute `H_*(S^2)` from the two-hemisphere cover.

**Step 1.** `U` and `V` are open discs around the poles, each contractible, with
`U cap V` an open annulus homotopy equivalent to `S^1`.

**Step 2.** The reduced Mayer-Vietoris sequence gives
`0 -> H_2(S^2) -> H_1(S^1) -> 0`, because both `H_1(U)` and `H_1(V)` vanish.

**Step 3.** `H_1(S^1) = Z`, so `H_2(S^2) = Z`, and `H_1(S^2) = 0` because the
sequence continues `H_1(S^1) -> H_1(S^2) -> 0` and the map is zero by the
vanishing of the adjacent terms.

**Answer.** `H_*(S^2) = (Z, 0, Z)`, with `chi = 2`.

**Check.** The minimal CW structure has one 0-cell and one 2-cell, so the cell
count gives `1 - 0 + 1 = 2`, agreeing with the Betti sum.

### Counterexample

Homology does not determine a space up to homotopy: `CP^2` also has
`H_2 = Z` and `H_0 = Z`, but `H_4(CP^2) = Z` while `H_4(S^2) = 0`. Even with equal
homology in all degrees the conclusion fails: `S^2 vee S^2 vee S^2` has
`H_2 = Z^3`, so it differs, but the lens spaces `L(7,1)` and `L(7,2)` share all
homology groups and are not homotopy equivalent. Homology is a coarse invariant;
the fundamental group and the ring structure of cohomology are needed to tell such
spaces apart.
