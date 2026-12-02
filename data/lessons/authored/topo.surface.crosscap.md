# The crosscap number

The crosscap number is the number of projective planes in a connected sum decomposition of a nonorientable surface. It plays the role that genus plays in the orientable classification.

## Euler characteristic

A closed nonorientable surface with crosscap number \(k\) has \(\chi = 2 - k\). The sphere has crosscap number zero, the projective plane one and the Klein bottle two.

## Recovering the number

Given the Euler characteristic, \(k = 2 - \chi\). A nonorientable surface with \(\chi = -2\) is the connected sum of four projective planes.

## Sums and boundaries

Crosscap numbers add under connected sum. A boundary circle lowers the Euler characteristic by one without changing the crosscap number.

To check your understanding, subtract the crosscap number from two, solve for the crosscap number and add crosscap numbers.

The crosscap number and the Euler characteristic determine each other for closed nonorientable surfaces.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** Attaching a crosscap to a surface is the same operation as connected sum with $\mathbb{RP}^2$. It lowers the Euler characteristic by one and makes the result nonorientable. Every closed nonorientable surface is a connected sum of $k \geq 1$ projective planes, with
\[
\chi = 2 - k.
\]

## Proof

A crosscap is a Möbius band glued to the surface along its single boundary circle, after an open disc has been removed from the surface. The Möbius band is homeomorphic to $\mathbb{RP}^2$ minus an open disc: cutting $\mathbb{RP}^2$ along a projective line leaves a disc, and the neighbourhood of that line is a Möbius band. Since $\chi(\text{Möbius band}) = 0$ and gluing along a circle contributes no Euler characteristic, the crosscap attachment changes $\chi$ by $-1$:
\[
\chi(M \text{ with a crosscap}) = (\chi(M) - 1) + 0 - 0 = \chi(M) - 1.
\]
That is exactly the connected-sum formula with $\chi(\mathbb{RP}^2) = 1$.

Nonorientability is inherited from the Möbius band, whose core circle has a nontrivial orientation double cover.

## Worked example

Build the Klein bottle as a sphere with two crosscaps.

**Step 1.** Start with $\chi(S^2) = 2$.

**Step 2.** Attach one crosscap: $\chi = 1$, giving $\mathbb{RP}^2$.

**Step 3.** Attach a second: $\chi = 0$, giving the Klein bottle.

**Answer.** The Klein bottle has crosscap number $k = 2$ and $\chi = 2 - 2 = 0$.

**Check.** The square model with opposite edges glued one way and one reversed has $V = 1$, $E = 2$, $F = 1$, hence $\chi = 0$, agreeing with the crosscap count.

### Counterexample

A crosscap cannot be realised as a subsurface of $\mathbb{R}^3$: the Möbius band embeds in $\mathbb{R}^3$, but adding the disc that closes it into $\mathbb{RP}^2$ forces a self-intersection. Whitney's embedding theorem puts every closed surface in $\mathbb{R}^4$, and Boy's surface is the standard immersion in $\mathbb{R}^3$ with a triple point, which is an immersion and not an embedding.
