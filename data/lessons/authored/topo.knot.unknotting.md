# Unknotting numbers

The unknotting number is the minimum number of crossing changes needed to turn a knot into the unknot. It measures how far a knot is from being trivial.

## The trefoil

The trefoil has unknotting number one. Changing either crossing of its standard diagram produces the unknot.

## The figure-eight

The figure-eight knot also has unknotting number one. One crossing change is enough, although the knot is amphichiral.

## Connected sums

Unknotting numbers are subadditive: \(u(K_1 \# K_2) \le u(K_1) + u(K_2)\). The sum of two trefoils has unknotting number at most two.

To check your understanding, change one crossing, recall its unknotting number and add the two numbers.

The unknotting number counts crossing changes rather than crossings.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** For knots $K_1, K_2$, the unknotting number satisfies
$$u(K_1 \# K_2) \le u(K_1) + u(K_2).$$

## Proof

Let $D_1$ and $D_2$ be diagrams of $K_1$ and $K_2$ in which $u(K_1)$ and $u(K_2)$ crossing changes
produce unknot diagrams. Form the connected sum diagram $D_1 \# D_2$ by cutting one arc of each
outside the changed crossings and joining the four ends in the usual way.

A crossing change is a local modification: it replaces a small disc around one crossing by the
other resolution. The discs used in $D_1$ and $D_2$ survive the sum unchanged, because the sum only
alters arcs far from those discs. Performing the $u(K_1)$ changes in the $D_1$ part and the $u(K_2)$
changes in the $D_2$ part therefore turns $D_1 \# D_2$ into $U \# U$, and the connected sum of two
unknots is the unknot.

Hence $u(K_1 \# K_2) \le u(K_1) + u(K_2)$. $\blacksquare$

## Worked example

Prove $u(\text{trefoil}) = 1$.

**Step 1.** The trefoil is the closure of the $3$-braid $\sigma_1^3$: three crossings, all of the
same sign.

**Step 2.** Change one of those crossings. In braid language that replaces one $\sigma_1$ by
$\sigma_1^{-1}$, so the braid becomes $\sigma_1^{2}\sigma_1^{-1} = \sigma_1$.

**Step 3.** The closure of $\sigma_1$ is a single crossing between two strands, which is a
Reidemeister I kink, hence the unknot.

**Step 4.** So one change suffices. Zero changes cannot suffice, because the trefoil is not the
unknot.

**Answer.** $u(\text{trefoil}) = 1$.

**Check.** Consistency with the crossing number: $u \le c/2$ would give $1 \le 1.5$, and with
$c = 3$ the bound $u \le (c-1)/2 = 1$ is attained.

### Counterexample

The inequality in the theorem is genuinely one-sided. Whether $u$ is additive under connected sum
is a famous open problem: it is not known whether $u(K_1 \# K_2) = u(K_1) + u(K_2)$ for all knots.
So no argument may upgrade $\le$ to $=$; for the trefoil sum one only knows $u(T \# T) \le 2$ and,
by other means, $u(T \# T) \ge 2$ is not available from this theorem alone.
