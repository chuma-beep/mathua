# Chain complexes

A chain complex is a sequence of abelian groups with boundary maps whose composition is zero. The failure of exactness at each group is measured by homology.

## The boundary condition

The maps satisfy \(d_{k} \circ d_{k+1} = 0\), so every boundary is a cycle. A complex with groups in degrees zero to \(n\) has \(n\) boundary maps.

## Euler characteristic

The alternating sum of the ranks of the chain groups equals the alternating sum of the Betti numbers. This is the Euler-Poincaré identity for a finite complex.

## Cycles and boundaries

The \(k\)-th homology group is the quotient of \(k\)-cycles by \(k\)-boundaries. Its rank is the \(k\)-th Betti number.

To check your understanding, count the boundary maps, alternate the ranks and quotient cycles by boundaries.

A chain complex packages the data that homology measures.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Euler-Poincare for a complex of vector spaces).** Let
`0 -> C_n -> ... -> C_0 -> 0` be a chain complex of finite-dimensional vector
spaces over a field, with homology `H_k = ker d_k / im d_{k+1}`. Then

  `sum_k (-1)^k dim C_k = sum_k (-1)^k dim H_k`.

## Proof

Rank-nullity gives `dim C_k = dim ker d_k + dim im d_k`. Since `im d_{k+1}` sits
inside `ker d_k`, the quotient has dimension
`dim H_k = dim ker d_k - dim im d_{k+1}`. Substitute into the alternating sum:

  `sum (-1)^k dim H_k = sum (-1)^k dim ker d_k - sum (-1)^k dim im d_{k+1}`.

Reindex the second sum by `j = k+1`; it becomes `sum (-1)^{j-1} dim im d_j`, which
is minus `sum (-1)^j dim im d_j`. Adding the two leaves
`sum (-1)^k (dim ker d_k + dim im d_k)`, and rank-nullity returns
`sum (-1)^k dim C_k`. Only exactness of the quotient and rank-nullity are used,
which is why the invariant can be read off any chain complex.

## Worked example

Take `C_2 = R^2`, `C_1 = R^3`, `C_0 = R`, with `d_1(a,b,c) = a+b` and
`d_2(s,t) = (s,-s,t)`.

**Step 1.** Check the complex condition: `d_1 d_2(s,t) = s + (-s) = 0`.

**Step 2.** `im d_2` is the plane `{(s,-s,t)}`, of dimension 2. The kernel of `d_1`
is `{a + b = 0}`, also of dimension 2, spanned by `(1,-1,0)` and `(0,0,1)`; both lie
in `im d_2`, taking `(s,t) = (1,0)` and `(0,1)`. Hence `H_1 = 0`.

**Step 3.** `H_0 = R / im d_1 = 0`, and `H_2 = ker d_2 = 0`, because
`d_2(s,t) = 0` forces `s = 0` and `t = 0`.

**Answer.** All homology vanishes, and `2 - 3 + 1 = 0` on both sides.

**Check.** Append `C_3 = R` with `d_3 = 0`. The cell sum becomes `2-3+1-1 = -1`
and homology gains `H_3 = R`, so the homology sum is `(-1)^3 = -1`. Both sides
still agree.

### Counterexample

The identity counts dimensions, so it cannot see torsion. For
`C_1 = Z --(times 2)--> C_0 = Z` the alternating sum of ranks is `1 - 1 = 0`, and
the free ranks of `H_0 = Z/2` and `H_1 = 0` also sum to `0`, yet `H_0` is not free.
Over `Z` the statement holds only for ranks of free parts, and an alternating sum
of ranks can never be used to conclude that homology vanishes.
