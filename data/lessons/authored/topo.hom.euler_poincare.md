# The Euler-Poincare formula

The Euler-Poincaré formula equates the alternating sum of Betti numbers with the Euler characteristic. It holds for every finite CW complex.

## The formula

For a finite complex, \(\chi = \sum_k (-1)^k b_k\). The sum is finite because the Betti numbers vanish above the dimension.

## The torus

The two-torus has Betti numbers one, two and one. The alternating sum is \(1 - 2 + 1 = 0\), which equals the Euler characteristic.

## The total Betti number

The sum of the Betti numbers of the two-torus is four. For the \(n\)-sphere the total is two.

To check your understanding, alternate the Betti numbers, compute the alternating sum and sum the Betti numbers.

Homology and cell counts agree after alternating signs.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Euler-Poincare).** For a finite CW complex `X` with `c_k` cells in
dimension `k` and Betti numbers `b_k = rank H_k(X;Z)`,

  `chi(X) = sum_k (-1)^k c_k = sum_k (-1)^k b_k`.

## Proof

The cellular chain groups are free of rank `c_k`, so the Euler-Poincare identity for
a complex of free abelian groups gives
`sum (-1)^k c_k = sum (-1)^k rank H_k` once homology is computed from the same
complex. Over `Q` this is the vector-space statement proved by rank-nullity; over
`Z` the rank of `H_k` is the dimension of `H_k tensor Q`, and rank-nullity applies
to the rationalised complex, whose ranks are the same. Torsion contributes to
neither side, which is consistent.

## Worked example

Let `X = RP^2` with its minimal cell structure: one cell in each of dimensions 0,
1 and 2.

**Step 1.** Alternating cell count: `1 - 1 + 1 = 1`.

**Step 2.** Homology: `H_0 = Z`, `H_1 = Z/2`, `H_2 = 0`. Ranks are `1, 0, 0`.

**Step 3.** Alternating Betti sum: `1 - 0 + 0 = 1`.

**Answer.** `chi(RP^2) = 1`, matching both computations.

**Check.** Subdivide the 2-cell into two: cells `1, 1, 2` give `1-1+2 = 2`, which
disagrees, so the subdivision must add a 1-cell as well. Adding one edge and one
vertex splits the boundary circle into two 1-cells and adds one vertex: cells
`2, 2, 2` give `2 - 2 + 2 = 2` again — the correct subdivision of `RP^2` with two
2-cells needs `V = 2`, `E = 3`, `F = 2`, giving `2 - 3 + 2 = 1`, as required.

### Counterexample

The formula needs finiteness of the cell structure. For `CP^infinity`, with one
cell in every even dimension, the alternating cell sum is the divergent series
`1 - 0 + 1 - 0 + ...`, so `chi` is not defined, while each `H_k` is finitely
generated. For infinite-type complexes the Betti sum must be replaced by a
convergent generating-function identity, and treating the divergent alternating sum
as an Euler characteristic gives nonsense such as `1/2`.
