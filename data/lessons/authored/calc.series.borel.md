# Borel summability

Borel summability assigns a value to some divergent series through an integral transform. It is useful when a power series has zero radius of convergence.

## Borel transform

The Borel transform replaces the coefficient a_n by a_n divided by n factorial. The new series often has a positive radius. Its integral then defines the Borel sum.

## Summability

A series is Borel summable when the Borel transform can be integrated along a suitable ray. The result agrees with the ordinary sum when the original series converges. The method is a generalized summation.

## Coefficients

The coefficients of a Borel-summable series can grow factorially. The factorial growth is exactly what the transform removes. The transformed series is better behaved.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Worked example

The series \(\sum_{n\ge 0}(-1)^nn!\) diverges, since its terms grow. Its Borel transform is
\[
\sum_{n\ge 0}\frac{(-1)^nn!}{n!}z^n=\sum_{n\ge 0}(-z)^n=\frac{1}{1+z},
\]
which converges for \(|z|<1\). The Borel sum is the Laplace integral
\[
\int_0^\infty e^{-t}\frac{1}{1+t}\,dt=e\,E_1(1)=0.5963473623,
\]
and this is the value assigned to the divergent series. At \(x=1/2\), the same construction gives
\[
\int_0^\infty\frac{e^{-t}}{1+t/2}\,dt=2e^2E_1(2)=0.722657,
\]
which also equals the ordinary sum when the ordinary sum converges, as it does for \(|x|\) small.

## Derivation

Let \(B(z)=\sum_{n\ge 0}a_nz^n/n!\). If \(|a_n|\le C^nn!\) then \(|a_n/n!|\le C^n\) and \(B\) converges for \(|z|<1/C\). The Laplace integral along the positive ray is
\[
A(x)=\int_0^\infty e^{-t}B(xt)\,dt.
\]
Interchanging sum and integral requires absolute convergence. For \(0<x<1/C\),
\[
\int_0^\infty e^{-t}\sum_{n\ge 0}\frac{|a_n|x^nt^n}{n!}\,dt
=\sum_{n\ge 0}\frac{|a_n|x^n}{n!}\int_0^\infty e^{-t}t^n\,dt
=\sum_{n\ge 0}|a_n|x^n<\infty,
\]
using \(\int_0^\infty e^{-t}t^n\,dt=n!\). Tonelli's theorem then justifies
\[
A(x)=\sum_{n\ge 0}\frac{a_nx^n}{n!}\,n!=\sum_{n\ge 0}a_nx^n.
\]
So the Borel sum agrees with the ordinary sum wherever the ordinary series converges. When the ordinary series has zero radius, the transform can still converge and the integral can still define a value; the definition is extended by deforming the ray away from singularities of \(B\). The method adds a value to a divergent series rather than proving the series converges.
