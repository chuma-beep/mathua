# The Binomial Series

**Binomial series:** the expansion of one plus the variable raised to a power, whose coefficient of the k-th power is the generalised binomial coefficient.

## The generalised coefficients

The binomial series expands one plus the variable raised to a real exponent as a power series whose coefficient of the k-th power is the product of the exponent and all integers below it down to the exponent minus k plus one, divided by k factorial. For a nonnegative integer exponent the product hits zero after finitely many factors, so the series is the ordinary binomial expansion and terminates. For other exponents the series continues forever and must be justified by convergence. The coefficients are read off one at a time by the same pattern.

## Convergence and the radius

The binomial series converges for inputs strictly inside the unit interval, by the ratio test applied to its coefficients, and the radius is one whatever the exponent. At the two endpoints the behaviour depends on the exponent: it converges for an exponent above minus one, and diverges otherwise. This is the same radius as the geometric series because the coefficients grow like a fixed power of the index. Inside the radius the series is equal to the power of one plus the variable, which is the identity that makes the expansion useful.

## Where it is used

The binomial series gives the expansions of square roots and other fractional powers, such as the square root of one plus the variable near zero, which is used to expand relativistic corrections and small-parameter physical formulas. The coefficients can also be read as ordinary binomial coefficients with a real top, using factorials replaced by the gamma function. The first few terms are the ones usually quoted, and the remainder is bounded by the next term when the series alternates.

## Worked example

Expand \((1+x)^{1/2}\). The coefficients are \(1\), \(1/2\), \((1/2)(-1/2)/2=-1/8\), \((1/2)(-1/2)(-3/2)/6=1/16\), and \((1/2)(-1/2)(-3/2)(-5/2)/24=-5/128\). At \(x=0.1\) the first five terms give
\[
1+0.05-0.00125+0.0000625-0.000003906=1.048808594.
\]
The true value is \(\sqrt{1.1}=1.048808848\), so five terms are correct to seven places. The coefficients shrink like \(k^{-3/2}\), which is why convergence is fast at a small input.

## Derivation

Assume \((1+x)^\alpha=\sum_{k\ge 0}c_kx^k\) converges near zero. Differentiate term by term and multiply by \(1+x\):
\[
(1+x)f'(x)=\alpha f(x).
\]
The coefficient of \(x^k\) on the left is \((k+1)c_{k+1}+kc_k\), and on the right it is \(\alpha c_k\), so
\[
(k+1)c_{k+1}=(\alpha-k)c_k,\qquad c_{k+1}=\frac{\alpha-k}{k+1}c_k.
\]
With \(c_0=1\) this gives
\[
c_k=\frac{\alpha(\alpha-1)\cdots(\alpha-k+1)}{k!},
\]
the generalised binomial coefficient. For the radius, the ratio of consecutive coefficients has size
\[
\left|\frac{c_{k+1}}{c_k}\right|=\frac{|\alpha-k|}{k+1}\to 1,
\]
so the series converges for \(|x|<1\) and diverges for \(|x|>1\), whatever the exponent. When \(\alpha\) is a nonnegative integer a factor \(\alpha-k\) vanishes, the series terminates and the radius statement is vacuous because the polynomial converges everywhere. The identity holds inside the radius because the coefficients satisfy the same first-order equation as \((1+x)^\alpha\) and both sides equal one at \(x=0\).
