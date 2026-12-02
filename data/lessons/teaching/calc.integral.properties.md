# Properties of definite integrals

This lesson develops properties of definite integrals through three connected ideas. Work through the sections in order and check each example before moving on.

## Linearity of the integral

The definite integral is linear in the integrand and in constant multipliers. If the integral of f is known, then the integral of c f is c times that value. If two integrals over the same interval are known, their sum is the integral of the sum.

Write the rule as an equation and name each symbol. The limits of integration must stay the same when the rule is applied. Changing an interval changes the value and is a separate rule.

A common error is to apply linearity to a product. The integral of a product is not the product of the integrals. Linearity covers sums and constant multiples only.

## Splitting an interval

The interval additivity rule splits a definite integral at an interior point. The integral from a to c equals the integral from a to b plus the integral from b to c, provided all three integrals exist.

The rule works in either direction because reversing the limits changes the sign. A missing piece can therefore be recovered by subtraction when the whole and one part are known.

Draw the interval and mark the split point before substituting numbers. Keeping the pieces in order prevents a sign error, which is the most common mistake in this topic.

## Symmetry shortcuts

An even function satisfies f of negative x equals f of x. Its graph is a mirror image across the vertical axis. Integrating an even function over a symmetric interval doubles the integral over the right half.

An odd function satisfies f of negative x equals negative f of x. Its graph has half-turn symmetry about the origin. Integrating an odd function over a symmetric interval gives zero whenever the integral exists.

Identify the symmetry before computing an antiderivative. A shortcut saves work and also confirms that a long calculation has the correct sign.

## Theorem (The algebra of definite integrals)

For integrable \(f,g\) on \([a,b]\) and constants \(\alpha,\beta\):
\[
\int_a^b(\alpha f+\beta g)=\alpha\int_a^b f+\beta\int_a^b g, \qquad
\int_a^b f=\int_a^c f+\int_c^b f,
\]
\[
\int_a^a f=0, \qquad \int_b^a f=-\int_a^b f, \qquad f\le g \implies \int_a^b f\le\int_a^b g.
\]
The first two identities hold for any \(c\), including one outside \([a,b]\), once the oriented convention is used.

## Proof

Each identity is the corresponding identity for Riemann sums, passed to the limit. Linearity follows from \(\sum(\alpha f+\beta g)\Delta x=\alpha\sum f\Delta x+\beta\sum g\Delta x\). Additivity follows by taking partitions that include \(c\) and splitting the sum. The oriented conventions are definitions chosen so that additivity holds without case distinctions, and monotonicity follows because a nonnegative function has nonnegative sums.

## Worked example

Evaluate \(\int_0^1 (3x^2-2x+1)\,dx\). By linearity,
\[
3\int_0^1 x^2\,dx - 2\int_0^1 x\,dx + \int_0^1 1\,dx = 3\cdot\frac13 - 2\cdot\frac12 + 1 = 1.
\]
The antiderivative \(x^3-x^2+x\) gives the same value \(1\) at \(x=1\).

**Answer.** \(1\).

**Check.** At \(x=1\), \(x^3-x^2+x=1\); at \(x=0\) it is \(0\).

### Common mistake

The integral of a product is not the product of the integrals: \(\int_0^1 x\cdot x\,dx=1/3\), while \(\left(\int_0^1 x\,dx\right)^2=1/4\). Reversing the limits changes the sign, so \(\int_1^0 f=-\int_0^1 f\) rather than the same value.
