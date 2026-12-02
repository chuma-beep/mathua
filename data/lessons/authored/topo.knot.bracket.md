# The Kauffman bracket

The Kauffman bracket is computed by smoothing every crossing in two ways. A diagram with \(n\) crossings has \(2^n\) states, and the bracket is the weighted sum over all of them.

## States

Each crossing offers two smoothings, so a diagram with \(n\) crossings has \(2^n\) states. The trefoil has eight states.

## The loop count

Each state produces some number of disjoint loops. The bracket weights a state by \(A\) raised to the difference of the two smoothing counts and by the loop count.

## The unknot

The bracket of the unknot is one by convention. The Jones polynomial then follows after the writhe correction.

To check your understanding, raise two to the crossings, count the loops and read the normalisation.

The bracket is a state sum over smoothings.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** The Kauffman bracket $\langle D\rangle$ is unchanged by Reidemeister moves II and III,
and changes under Reidemeister I by a factor $-A^{\pm 3}$. Consequently
$$f_D(A) = (-A^3)^{-w(D)}\langle D\rangle$$
is invariant under all three Reidemeister moves and hence is a knot invariant.

## Proof

*RII.* Sliding one strand over another adds two crossings of opposite type. Applying the skein
axiom $\langle \text{crossing}\rangle = A\langle \text{$A$-smoothing}\rangle + A^{-1}\langle \text{$B$-smoothing}\rangle$
twice, the two terms that leave the diagram unchanged pair off, and the remaining terms combine to
$\delta = -A^2 - A^{-2}$ times the original; the two crossings cancel exactly.

*RIII.* The triangle move permutes three crossings without changing any smoothing type, so the
bracket, which depends only on the crossing and smoothing data, is unchanged.

*RI.* A positive kink contributes
$\langle \text{kink}\rangle = A\langle \text{two circles}\rangle + A^{-1}\langle \text{one circle}\rangle = A\delta + A^{-1} = -A^3$, using
$\delta = -A^2 - A^{-2}$. A negative kink gives $-A^{-3}$. The writhe changes by $\pm 1$ at the same
time, so the product $(-A^3)^{-w}\langle D\rangle$ is unchanged. $\blacksquare$

## Worked example

Test the normalisation on the unknot drawn with one positive kink.

**Step 1.** The diagram $D$ has one crossing and $w(D) = +1$.

**Step 2.** The bracket of a positive kink is $\langle D\rangle = -A^3$, from the calculation in the
proof.

**Step 3.** Compute $f_D = (-A^3)^{-1}(-A^3) = 1$.

**Step 4.** Compare with the crossing-free unknot: $\langle U\rangle = 1$, $w = 0$, so $f_U = 1$.

**Answer.** Both diagrams give $f = 1$, as invariance requires.

**Check.** Repeat with a negative kink: $\langle D\rangle = -A^{-3}$, $w = -1$, and
$f = (-A^3)^{1}(-A^{-3}) = 1$ again.

### Counterexample

The bracket itself is not an invariant. The unknot with no crossings has $\langle U\rangle = 1$,
while the unknot with one positive kink has $\langle D\rangle = -A^3$; the same knot, two different
bracket values. Only after multiplying by $(-A^3)^{-w}$ do the values agree, which is exactly why
the writhe must be tracked.
