# End behavior

End behavior describes what a function does as its input grows without bound in either direction. For polynomials the leading term decides it.

## Leading term

The term of highest degree dominates for large inputs, so the sign and degree of that term fix both ends of the graph.

## Even and odd degree

An even-degree leading term sends both ends the same way. An odd-degree term sends them in opposite directions.

## Rational functions

A rational function follows the ratio of its leading terms, which produces a horizontal asymptote, a slant asymptote or unbounded growth.

To check your understanding, identify the highest degree, check the parity and compare degrees.

Write end behavior as a limit statement, because the graph never reaches the end.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (end behaviour of rational functions)

For $f(x) = \frac{p(x)}{q(x)}$ with degrees $m$ and $n$ and leading coefficients $a$ and $b$: if $m<n$ the limit at infinity is $0$; if $m=n$ it is $\frac{a}{b}$; if $m>n$ the function grows without bound, and the polynomial quotient gives an asymptote when $m = n+1$.

## Proof

Divide numerator and denominator by $x^{n}$, the higher power appearing in the denominator. Each term becomes a constant over a positive power of $x$ except the leading terms, and every such term tends to zero as $|x|$ grows. What survives is $\frac{a x^{m-n}}{b}$, which gives the three cases: a vanishing power, a constant, or growth. Polynomial long division rewrites $f$ as that surviving polynomial plus a remainder whose degree is below $n$, so the graph approaches the polynomial at infinity.

## Worked example

Describe the end behaviour of $f(x) = \frac{3x^2-5}{2x^2+x}$.

**Step 1.** Both degrees are $2$, so divide by $x^2$: $\frac{3 - 5/x^2}{2 + 1/x}$.

**Step 2.** As $|x|$ grows, the small terms vanish and the ratio tends to $\frac{3}{2}$.

**Answer.** Horizontal asymptote $y = \frac{3}{2}$ at both ends.

**Check.** At $x=100$ the value is $\frac{29995}{20100} \approx 1.4923$, close to $1.5$ and approaching from below, as the negative constant in the numerator predicts.

### Common mistake

Comparing degrees but not leading coefficients, and reporting an asymptote of $1$ because the degrees match. The ratio of leading coefficients is what survives.
