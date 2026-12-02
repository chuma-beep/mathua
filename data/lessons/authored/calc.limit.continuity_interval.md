# Intervals of continuity

Most familiar functions are continuous wherever they are defined. Finding the intervals of continuity therefore starts with finding the domain, then checking whether the domain breaks into separate pieces.

## Denominators exclude points

A rational function is continuous wherever its denominator is nonzero. Set the denominator equal to zero and solve. Each solution is a point removed from the domain, and the function is continuous on the intervals between them.

For \(1/(x-3)\), the only gap is \(x=3\). The function is continuous on \((-\infty,3)\) and on \((3,\infty)\), but not across the gap. The point itself is not in the domain, so continuity there is not a question.

## Domains with endpoints

A square root requires a nonnegative radicand. The solution of the inequality is a closed interval, and the function is continuous on that interval from its left endpoint onward. The endpoint belongs to the domain even though the derivative may fail there.

A logarithm requires a positive argument, which gives an open interval. The endpoint is excluded, so the interval of continuity is open at that end. Reading the domain carefully prevents adding or dropping an endpoint.

## Several gaps at once

A denominator with several factors removes several points. The domain splits into more intervals, and the function is continuous on each one separately. A repeated factor removes the point once; it does not create a second gap.

A function built from several pieces can also have a gap at a boundary where the pieces disagree. In that case the domain may be connected while the graph is not. Continuity is about the values, not only about where the formula is defined.

## Theorem (Continuity on an interval)

Polynomials are continuous on \(\mathbb{R}\). A rational function is continuous at every point where its denominator is nonzero, hence on each interval of its domain. Sums, products, quotients and compositions of continuous functions are continuous wherever they are defined. On a closed interval \([a,b]\), continuity means continuity at every interior point together with one-sided continuity at \(a\) from the right and at \(b\) from the left.

## Proof

The algebra of limits gives continuity of sums, products and quotients at a point where the limit exists and the denominator is nonzero. A polynomial is a finite sum of monomials, and each monomial is continuous by induction on the power using the product rule, so polynomials are continuous everywhere. A rational function is a quotient of polynomials, so it is continuous wherever its denominator does not vanish. On a closed interval the two-sided limit is replaced by the appropriate one-sided limit at each endpoint, which is exactly the definition of one-sided continuity.

## Worked example

Find the intervals of continuity of
\[
f(x) = \frac{1}{x^{2} - 4}.
\]
The denominator vanishes at \(x = 2\) and \(x = -2\), so the domain is \((-\infty,-2) \cup (-2,2) \cup (2,\infty)\). On each of these open intervals the denominator is nonzero and both numerator and denominator are polynomials, so \(f\) is continuous there. The function is not defined at \(\pm 2\), so those points are excluded rather than classified as discontinuities of \(f\).

**Answer.** Continuous on \((-\infty,-2)\), on \((-2,2)\) and on \((2,\infty)\).

**Check.** At \(x = 1.9\) the value is \(1/(3.61 - 4) = -2.564\ldots\) and at \(x = 2.1\) it is \(1/(4.41 - 4) = 2.439\ldots\), a sign change across the excluded point but no value at \(2\).

### Common mistake

A point outside the domain is not a discontinuity of the function. Writing that \(1/x\) is discontinuous at \(0\) confuses an undefined point with a failure of continuity. Also, on \([0,1]\) the square root \(\sqrt{x}\) is continuous, but only from the right at \(0\); demanding a two-sided limit there would wrongly exclude it.
