# The p-Series

**p-series:** the series of reciprocal powers; it converges exactly when the exponent exceeds one, and it is the reference for the comparison tests.

## The threshold

The p-series has terms equal to the reciprocal of the exponent-th power of the index. It converges exactly when the exponent exceeds one and diverges otherwise, including at the exponent one, where it is the harmonic series and diverges even though its terms tend to zero. The proof uses the integral test, comparing the series with the integral of the reciprocal power, which converges to a finite number only when the exponent exceeds one. The threshold is strict, so the exponent one is the boundary case that diverges.

## Why the boundary differs

At the exponent one the partial sums grow like the logarithm of the number of terms, which is unbounded, so the series diverges slowly. Just above one the partial sums stay bounded, because the integral of a steeper reciprocal power settles at a finite limit. The distinction between these two behaviours is the reason the comparison tests need a reference series and a strict inequality. Terms shrinking to zero is necessary for convergence but nowhere near sufficient.

## Comparison and the tests

The p-series is the yardstick for the comparison tests: a series with smaller positive terms than a convergent p-series converges, and one with larger terms than a divergent p-series diverges. If the terms behave asymptotically like a reciprocal power, the limit comparison test gives the same verdict, with the more slowly decaying power deciding the divergence. Recognising the decay rate of the terms as a power is often the fastest route to a verdict.

## Worked example

The case \(p=2\) converges and \(p=1\) diverges, and the partial sums show the difference. For \(p=2\),
\[
\sum_{n=1}^{10}\frac1{n^2}=1.549768,\qquad \sum_{n=1}^{100}\frac1{n^2}=1.634984,
\]
closing on \(\pi^2/6=1.644934\); the tail after \(N\) terms is below \(1/N\), which is \(0.1\) at \(N=10\). For \(p=1\) the harmonic partial sums are \(H_{10}=2.928968\), \(H_{100}=5.187378\) and \(H_{1000}=7.485471\), growing without bound. The growth is logarithmic: \(H_N\approx\ln N+0.577216\), and at \(N=1000\) that is \(7.485471\). A series whose terms shrink to zero can still diverge.

## Derivation

For \(p>0\) the function \(x^{-p}\) is positive and decreasing on \([1,\infty)\), so the integral test applies:
\[
\int_1^{N+1}x^{-p}\,dx\le\sum_{n=1}^{N}n^{-p}\le1+\int_1^{N}x^{-p}\,dx.
\]
For \(p\ne1\) the integral is \(\left[x^{1-p}/(1-p)\right]_1^N\), which stays bounded as \(N\to\infty\) exactly when \(p>1\). For \(p=1\) it is \(\ln N\), which is unbounded. Hence the series converges for \(p>1\) and diverges for \(0<p\le1\). Cauchy condensation gives the same threshold in one line: the condensed series is \(\sum 2^{k(1-p)}\), a geometric series with ratio \(2^{1-p}\), which converges exactly when \(p>1\). The value at \(p=2\) is Euler's \(\pi^2/6\), and at \(p=4\) it is \(\pi^4/90\); the exact sums require Fourier methods, but convergence needs only the integral comparison.
