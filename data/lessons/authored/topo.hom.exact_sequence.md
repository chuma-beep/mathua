# Long exact sequences

An exact sequence has the image of each map equal to the kernel of the next. Long exact sequences are the main computational tool that relates the homology of a space to that of a pair.

## Rank additivity

For a short exact sequence \(0 \to A \to B \to C \to 0\) of finite-rank groups, \(\operatorname{rank} B = \operatorname{rank} A + \operatorname{rank} C\). The middle rank is the sum of the outer two.

## Recovering a rank

Given two ranks in a short exact sequence, the third follows by subtraction. A sequence with middle rank seven and right rank three has left rank four.

## Length

A long exact sequence with groups in degrees zero through \(n\) has \(n+1\) groups. The number of maps between them is \(n\).

To check your understanding, add the outer ranks, subtract the known rank and count the groups.

Exactness turns ranks into arithmetic.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (dimension count for a long exact sequence).** If

  `0 -> V_n -> V_{n-1} -> ... -> V_0 -> 0`

is exact and every `V_i` is finite dimensional, then `sum_i (-1)^i dim V_i = 0`.

## Proof

Write `f_i : V_i -> V_{i-1}`, with `V_{-1} = 0`. Exactness says
`ker f_i = im f_{i+1}`, so rank-nullity gives
`dim V_i = dim im f_{i+1} + dim im f_i`. Summing with alternating signs,

  `sum (-1)^i dim V_i = sum (-1)^i dim im f_{i+1} + sum (-1)^i dim im f_i`,

and the two series are the same one with the index shifted, hence opposite in sign
and cancelling term by term. The boundary terms vanish because `im f_{n+1} = 0`
and `f_0 = 0`. This is the telescoping behind every "solve for the missing rank"
calculation with a long exact sequence.

## Worked example

Let `X` be the Mobius band and `A` its boundary circle. The sequence of the pair is

  `0 -> H_2(X,A) -> H_1(A) -> H_1(X) -> H_1(X,A) -> H_0(A) -> H_0(X) -> 0`,

with `H_1(A) = Z`, `H_1(X) = Z` and `H_0(A) = H_0(X) = Z`.

**Step 1.** The map `H_1(A) -> H_1(X)` is multiplication by 2, because the boundary
circle wraps twice around the core circle.

**Step 2.** Multiplication by 2 on `Z` is injective, so `H_2(X,A) = 0` and its
cokernel is `Z/2`, which is `H_1(X,A)`.

**Step 3.** The last map `Z -> Z` is an isomorphism, so the sequence ends exactly
as the theorem requires.

**Answer.** `H_2(X,A) = 0` and `H_1(X,A) = Z/2`.

**Check.** Over `Q` the dimensions read `0 + 1 - 1 + 0 - 1 + 1 = 0`, as required.
The `Z/2` is invisible to that count, which is why a rank check can never replace
the integral computation.

### Counterexample

Exactness is not preserved by an arbitrary functor. Apply `(-) tensor Z/2` to
`0 -> Z --(times 2)--> Z -> Z/2 -> 0`. The result is
`0 -> Z/2 --(times 2, i.e. zero)--> Z/2 -> Z/2 -> 0`, which is not exact at the
left: the image of the first map is not its kernel. The repair is the Tor term, and
the failure is precisely the statement that `Z/2` is not flat.
