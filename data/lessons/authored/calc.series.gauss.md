# Gauss's test

Gauss's test reads the coefficient of \(1/n\) in the ratio of consecutive terms. It is a systematic way to handle terms built from gamma functions and rational factors.

## The Gauss expansion

Suppose the terms are positive and the ratio has the form
\[
\frac{a_n}{a_{n+1}}=1+\frac{h}{n}+\frac{B(n)}{n^r},
\]
where \(r>1\) and \(B(n)\) stays bounded. If \(h>1\) the series converges. If \(h\le1\) it diverges. The remainder is small enough that the single number \(h\) decides the question.

The test is a refined ratio test. A ratio that tends to 1 too slowly for the ratio test is still described by the size of its first correction.

## Gamma ratios

For \(a_n=\Gamma(n+\alpha)/\Gamma(n+\beta)\),
\[
\frac{a_n}{a_{n+1}}=\frac{n+\beta}{n+\alpha}=1+\frac{\beta-\alpha}{n+\alpha}.
\]
Expanding the denominator gives \(1+(\beta-\alpha)/n+O(1/n^2)\). Hence \(h=\beta-\alpha\).

The gamma functions need not be evaluated. Only their shift parameters matter, and the difference of those parameters is the coefficient the test asks for.

## Rational terms

A rational expression with denominator degree larger than numerator degree also fits the expansion. For
\[
a_n=\frac{n+\alpha}{(n+1)^d},
\]
the numerator contributes \(-1/n\) to the logarithm of the ratio and the denominator contributes \(d/n\). The coefficient of \(1/n\) is therefore \(d-1\).

This family shows why the test is stated with a general remainder. The remainder is smaller than \(1/n\), so it cannot change \(h\) even when the rational expression has several factors.

## Worked example

Take \(a_n=\binom{2n}{n}/4^n\), the central binomial coefficient over \(4^n\). Its ratio is
\[
\frac{a_n}{a_{n+1}}
=\frac{(2n)!}{(n!)^24^n}\cdot\frac{((n+1)!)^24^{n+1}}{(2n+2)!}
=\frac{4(n+1)^2}{(2n+2)(2n+1)}
=\frac{2(n+1)}{2n+1}
=1+\frac{1}{2n}+O\left(\frac1{n^2}\right).
\]
The Gauss expansion has \(h=1/2\), which is at most one, so the series diverges. This matches the size \(a_n\sim 1/\sqrt{\pi n}\), whose series diverges like \(\sum n^{-1/2}\). Had the coefficient been \(h=3/2\), the same test would give convergence.

## Derivation

Suppose
\[
\frac{a_n}{a_{n+1}}=1+\frac{h}{n}+\frac{B(n)}{n^r},
\]
with \(r>1\) and \(B(n)\) bounded. Compare \(a_n\) with \(n^{-h}\). The ratio for the comparison sequence is
\[
\frac{n^{-h}}{(n+1)^{-h}}=\left(1+\frac1n\right)^h
=1+\frac{h}{n}+\frac{h(h-1)}{2n^2}+O\left(\frac1{n^3}\right).
\]
The difference between the two ratios is \(O(n^{-\min(2,r)})\), which is summable, so the infinite product
\[
a_nn^{h}=a_1\prod_{k=1}^{n-1}\frac{a_{k+1}(k+1)^{h}}{a_k k^{h}}
\]
converges to a positive finite limit \(C\). Hence \(a_n\sim Cn^{-h}\), and \(\sum a_n\) converges exactly when \(\sum n^{-h}\) does, that is when \(h>1\). The case \(h=1\) is the boundary where the test is silent, and the case \(h<1\) diverges. The same computation with \(h=1\) and a bounded correction is Raabe's test, so Gauss's test sits one logarithmic step beyond Raabe.
