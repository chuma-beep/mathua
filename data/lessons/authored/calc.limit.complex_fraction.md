# Limits of complex fractions

A complex fraction has fractions inside a fraction. Combining them into a single quotient usually reveals a cancelling factor.

## Combining the fractions

Write the numerator as one fraction with a common denominator. Then divide by the outer factor by multiplying by its reciprocal.

The common denominator is the product of the small denominators. Keep track of signs when subtracting.

A complex fraction is not a new operation, only a quotient written in a compressed form.

## Cancelling the zero

After combining, a factor equal to the variable difference appears in both numerator and denominator. Cancel it before substituting.

The cancelled factor is zero at the limit point, which is why direct substitution failed.

Cancellation is valid near the limit point, not necessarily at the point itself.

## The limiting value

For \((1/x-1/a)/(x-a)\), the limit is \(-1/a^2\). The sign comes from the subtraction order.

A quick check with a numerical value of \(a\) catches a sign error. The magnitude scales like \(1/a^2\).

As \(a\) grows, the limit gets closer to zero. The formula shows that trend directly.

## Theorem (Rational functions at a cancelled zero)

Let \(P\) and \(Q\) be polynomials with \(Q(a) \neq 0\) away from \(a\). If \(P(a) = Q(a) = 0\), then both are divisible by \(x - a\): \(P = (x-a)P_{1}\) and \(Q = (x-a)Q_{1}\). On a punctured neighbourhood of \(a\),
\[
\frac{P(x)}{Q(x)} = \frac{P_{1}(x)}{Q_{1}(x)},
\]
and the limit as \(x \to a\) is \(P_{1}(a)/Q_{1}(a)\), provided \(Q_{1}(a) \neq 0\). If \(Q_{1}(a) = 0\) as well, cancel another factor.

## Proof

Polynomial division by \(x - a\) is exact when \(a\) is a root, by the factor theorem. The two rational expressions agree at every \(x \neq a\), so they have the same limit at \(a\) by the definition of a limit, which ignores the value at the point. The reduced quotient is a rational function whose denominator does not vanish at \(a\), hence it is continuous there by the algebra of limits, and its limit is the value \(P_{1}(a)/Q_{1}(a)\).

## Worked example

Evaluate
\[
\lim_{x \to 2}\left(\frac{1}{x - 2} - \frac{4}{x^{2} - 4}\right).
\]
Put the difference over the common denominator \((x-2)(x+2)\):
\[
\frac{x + 2 - 4}{(x-2)(x+2)} = \frac{x - 2}{(x-2)(x+2)} = \frac{1}{x+2}
\]
for \(x \neq 2\). The reduced expression is continuous at \(2\), so the limit is \(1/(2+2) = 1/4\).

**Answer.** \(1/4\).

**Check.** At \(x = 2.01\) the original difference is \(100 - 4/(0.0401) = 100 - 99.7506 = 0.2494\), close to \(0.25\).

### Common mistake

Do not cancel terms of a sum. In \((x + 2 - 4)/((x-2)(x+2))\) the \(x-2\) in the numerator cancels the factor \(x-2\) in the denominator only after the numerator is fully factored. Cancelling the \(2\) with the \(x+2\) is invalid.
