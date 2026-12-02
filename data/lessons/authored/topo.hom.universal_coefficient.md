# The universal coefficient theorem

The universal coefficient theorem relates cohomology to homology with a tensor term and an Ext term. The Ext term records torsion and vanishes when the homology is free.

## The circle

The first cohomology of the circle is \(\mathbb{Z}\), of rank one. The homology is free, so the Ext term vanishes.

## The Ext term

For free homology groups the Ext term is zero. Cohomology then has the same rank as homology in each degree.

## Projective space

The first integral cohomology of the projective plane is \(\mathbb{Z}/2\), of order two. The torsion comes from the Ext term applied to the two-torsion in homology.

To check your understanding, read the rank, decide whether homology is free and read the torsion order.

Cohomology equals homology up to a torsion correction.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (universal coefficient theorem for cohomology).** For a space `X` and
each `n` there is a split short exact sequence

  `0 -> Ext(H_{n-1}(X), Z) -> H^n(X;Z) -> Hom(H_n(X), Z) -> 0`.

## Proof

Take the free chain complex `C_*` of `X` and the short exact sequence of
coefficient complexes induced by `0 -> Z -> Q -> Q/Z -> 0`, or, more directly,
write `Z_n` for cycles and note `0 -> Z_n -> C_n -> B_{n-1} -> 0` with `B_{n-1}`
free. Applying `Hom(-, Z)` gives
`0 -> Hom(B_{n-1},Z) -> C^n -> Hom(Z_n,Z) -> Ext(B_{n-1},Z) -> 0`; the first term is
free, so the Ext of the free module vanishes and the sequence reduces to the
displayed one after identifying cocycles modulo coboundaries. Splitting comes from
`Hom(H_n,Z)` being free, since it is a subgroup of a product of copies of `Z`.

## Worked example

Let `X = RP^2`, with `H_0 = Z`, `H_1 = Z/2`, `H_2 = 0`.

**Step 1.** `H^1`: the sequence is
`0 -> Ext(H_0,Z) -> H^1 -> Hom(H_1,Z) -> 0`. `H_0 = Z` is free, so the Ext term is
0; `Hom(Z/2, Z) = 0`. Hence `H^1(RP^2) = 0`.

**Step 2.** `H^2`: `0 -> Ext(H_1,Z) -> H^2 -> Hom(H_2,Z) -> 0` becomes
`0 -> Ext(Z/2,Z) -> H^2 -> 0`, and `Ext(Z/2,Z) = Z/2` from the resolution
`0 -> Z --(times 2)--> Z -> Z/2 -> 0`.

**Answer.** `H^0 = Z`, `H^1 = 0`, `H^2 = Z/2`.

**Check.** `H_1 = Z/2` produces no `H^1` because `Hom` of a torsion group into `Z`
vanishes; the torsion reappears one degree higher, in `H^2`, through Ext. For the
torus, where all homology is free, `H^n = Hom(H_n,Z)` gives `(Z, Z^2, Z)`.

### Counterexample

The theorem does **not** say `H^n = Hom(H_n, Z)`: that identity fails exactly when
there is torsion, as `RP^2` shows at degree 2. It also fails to be natural in the
splitting: the sequence splits because `Hom(H_n,Z)` is free, but no splitting can
be chosen compatibly with all maps, so `H^n` is not a functor isomorphic to
`Hom(H_n,Z) + Ext(H_{n-1},Z)` in a natural way. Treating the splitting as canonical
produces wrong answers for induced maps.
