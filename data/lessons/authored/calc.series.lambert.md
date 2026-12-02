# Lambert series

A Lambert series sums a_n x to the n divided by one minus x to the n. Expanding the geometric factor turns it into a divisor series.

## The Lambert-series form

The n-th denominator expands as a geometric series in x to the n. Collecting powers of x gives a coefficient that sums a_d over the divisors d of n. The transformation is exact inside the radius.

## Divisor coefficients

For a_n equal to one, the coefficient of x to the n is the number of divisors of n. For a_n equal to n, the coefficient is the sum of the divisors. These arithmetic functions are the reason Lambert series are useful.

## Evaluating at zero

At x equal to zero every term with n greater than one vanishes. The value is a_1. This is the constant term of the series.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Worked example

Take \(a_n=1\). Then
\[
\sum_{n\ge 1}\frac{x^n}{1-x^n}=\sum_{n\ge 1}\sum_{m\ge 1}x^{nm}=\sum_{k\ge 1}d(k)x^k,
\]
where \(d(k)\) is the number of divisors of \(k\). The first coefficients are \(x+2x^2+2x^3+3x^4+2x^5+4x^6+\cdots\), matching \(d(1)=1\), \(d(2)=2\), \(d(3)=2\), \(d(4)=3\), \(d(5)=2\), \(d(6)=4\). At \(x=1/2\) the closed form gives
\[
\sum_{n\ge 1}\frac{1}{2^n-1}=1+\frac13+\frac17+\frac1{15}+\cdots=1.606695,
\]
while the divisor series gives \(0.5+0.5+0.25+0.1875+0.0625+0.0625+\cdots\), the same value. Taking \(a_n=n\) replaces \(d(k)\) by \(\sigma(k)\), the sum of the divisors of \(k\), so the coefficient of \(x^6\) becomes \(1+2+3+6=12\).

## Derivation

Expand each geometric factor for \(|x|<1\):
\[
\frac{a_nx^n}{1-x^n}=a_nx^n\sum_{m\ge 0}x^{nm}=\sum_{m\ge 1}a_nx^{nm}.
\]
Summing over \(n\) and collecting the coefficient of \(x^k\) counts every pair \((n,m)\) with \(nm=k\), so
\[
\sum_{n\ge 1}\frac{a_nx^n}{1-x^n}=\sum_{k\ge 1}\left(\sum_{d\mid k}a_d\right)x^k.
\]
The inner sum runs over the divisors of \(k\). All rearrangements are valid inside \(|x|<1\) because the double series converges absolutely there:
\[
\sum_{n,m\ge 1}|a_n||x|^{nm}\le\sum_{n\ge 1}|a_n|\frac{|x|^n}{1-|x|^n}<\infty
\]
when \(a_n\) grows at most polynomially and \(|x|<1\). With \(a_n=1\) the coefficient is \(d(k)\), and with \(a_n=n\) it is \(\sigma(k)\). The identity is the bridge between Lambert series and divisor sums, and it is the reason divisor problems are often stated as coefficient problems for a Lambert series.
