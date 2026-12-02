# Raabe's test

Raabe's test measures how far the ratio of consecutive terms sits from 1. It is sharper than the ratio test when the ratio tends to 1, which is exactly the case the ratio test cannot decide.

## The Raabe limit

For a series of positive terms define
\[
L=\lim_{n\to\infty} n\left(1-\frac{a_{n+1}}{a_n}\right).
\]
If \(L>1\) the series converges. If \(L<1\) it diverges. If \(L=1\) the test gives no information.

The expression inside the limit compares the ratio with 1 at the scale \(1/n\). A ratio that behaves as \(1-c/n\) produces the limit \(c\). The sign convention matters: a positive limit above 1 means the terms shrink slightly faster than the harmonic terms.

## Power-law terms

For \(a_n=1/n^p\),
\[
\frac{a_{n+1}}{a_n}=\left(\frac{n}{n+1}\right)^p=\left(1+\frac1n\right)^{-p}.
\]
The binomial expansion gives \(1-p/n+O(1/n^2)\). Multiplying the difference from 1 by \(n\) leaves \(p\), so \(L=p\) and the test recovers the p-series rule.

The same calculation works when the numerator is a constant multiple. A constant factor cancels in the ratio and does not change \(L\).

## Shifted power terms

A shift in the denominator changes the limit by the size of the shift. For \(a_n=1/(n^p(n+1))\),
\[
\frac{a_{n+1}}{a_n}=\left(1+\frac1n\right)^p\frac{n+1}{n+2}.
\]
The first factor contributes \(p/n\) to the expansion and the second contributes \(1/n\). Hence \(L=p+1\).

For a numerator that grows like \((n+1)^q\), the numerator contributes \(q/n\) with the opposite sign, so \(L=p-q\). The test therefore reads the difference between the growth rates of the numerator and the denominator.

## Worked example

Take \(a_n=1/n^2\). Then
\[
\frac{a_{n+1}}{a_n}=\frac{n^2}{(n+1)^2},\qquad
n\left(1-\frac{a_{n+1}}{a_n}\right)
=n\cdot\frac{(n+1)^2-n^2}{(n+1)^2}
=\frac{2n^2+n}{(n+1)^2}\to2.
\]
The Raabe limit is \(2>1\), so the series converges, in agreement with the p-series test. For \(a_n=1/n\) the same computation gives
\[
n\left(1-\frac{n}{n+1}\right)=\frac{n}{n+1}\to1,
\]
and the test is silent at exactly the harmonic series, which diverges. The limit is the exponent of the comparison power in disguise.

## Derivation

Suppose
\[
\frac{a_{n+1}}{a_n}=1-\frac{L}{n}+O\left(\frac1{n^2}\right).
\]
For the comparison sequence \(n^{-L}\),
\[
\frac{(n+1)^{-L}}{n^{-L}}=\left(1+\frac1n\right)^{-L}
=1-\frac{L}{n}+O\left(\frac1{n^2}\right).
\]
The two ratios differ by \(O(1/n^2)\), which is summable, so the infinite product of ratios converges to a positive finite limit and \(a_n\sim Cn^{-L}\). Therefore \(\sum a_n\) converges exactly when \(\sum n^{-L}\) does, that is when \(L>1\). At \(L=1\) the comparison is the harmonic series and the test cannot decide: \(1/(n\ln n)\) has Raabe limit one and diverges, while \(1/(n(\ln n)^2)\) also has limit one and converges. Bertrand's test resolves that boundary by reading the next, logarithmic correction, which is why Raabe is not the end of the chain.
