# Integrating power series

A power series may be integrated term by term inside its interval of convergence. The resulting series has the same radius of convergence, and its coefficients are the old coefficients divided by the new exponent.

## Term-by-term integration

If \(f(x)=\sum a_n x^n\) on an interval around zero, then
\[
\int_0^x f(t)\,dt=\sum_{n=0}^{\infty}\frac{a_n}{n+1}x^{n+1}.
\]
The coefficient of \(x^{n+1}\) is \(a_n/(n+1)\). An integration question therefore reduces to dividing one coefficient by one integer.

The constant of integration is fixed by the lower limit. Starting at zero removes the constant and keeps the answer a power series.

## The logarithmic series

The geometric series is
\[
\sum_{n=0}^{\infty}x^n=\frac{1}{1-x}.
\]
Integrating from zero gives
\[
\sum_{n=0}^{\infty}\frac{x^{n+1}}{n+1}=-\ln(1-x).
\]
The coefficient of \(x^m\) is \(1/m\) for every \(m\ge1\). This identity is the source of many logarithm series and of the alternating harmonic sum at \(x=-1\).

The radius of convergence is still 1. At the endpoint \(x=1\) the series diverges, while at \(x=-1\) it converges to \(\ln2\).

## The inverse hyperbolic series

Integrating the even geometric series gives another useful family. Starting from
\[
\sum_{n=0}^{\infty}x^{2n}=\frac{1}{1-x^2},
\]
term-by-term integration produces
\[
\sum_{n=0}^{\infty}\frac{x^{2n+1}}{2n+1}=\operatorname{artanh}x.
\]
The coefficient of \(x^{2k+1}\) is \(1/(2k+1)\). Only odd powers appear, and each coefficient is the reciprocal of the exponent.

## Worked example

Integrate the geometric series term by term:
\[
\int_0^x\frac{dt}{1-t}=\sum_{n\ge 0}\int_0^xt^n\,dt=\sum_{n\ge 0}\frac{x^{n+1}}{n+1}.
\]
The left side is \(-\ln(1-x)\), so
\[
-\ln(1-x)=x+\frac{x^2}{2}+\frac{x^3}{3}+\cdots
\]
for \(|x|<1\). At \(x=1/2\) the series is \(0.5+0.125+0.041667+0.015625+0.00625+\cdots\), whose first four terms total \(0.682292\) and whose limit is \(\ln 2=0.693147\). Integrating added one power to every term and divided each coefficient by the new exponent; it did not change the radius, which is still one.

## Derivation

Let \(f(t)=\sum a_nt^n\) converge for \(|t|<R\) and fix \(x\) with \(|x|<R\). Choose \(r\) with \(|x|<r<R\). The series converges uniformly on \(|t|\le r\), so the partial sums \(f_N(t)=\sum_{n\le N}a_nt^n\) converge uniformly to \(f\) there. Uniform convergence on a compact interval permits interchange of limit and integral:
\[
\int_0^xf(t)\,dt=\lim_{N\to\infty}\int_0^xf_N(t)\,dt
=\lim_{N\to\infty}\sum_{n\le N}\frac{a_n}{n+1}x^{n+1}
=\sum_{n\ge 0}\frac{a_n}{n+1}x^{n+1}.
\]
The radius of the integrated series is unchanged, because
\[
\limsup_{n\to\infty}\left|\frac{a_n}{n+1}\right|^{1/n}
=\limsup_{n\to\infty}|a_n|^{1/n}
\]
using \((n+1)^{-1/n}\to 1\). Differentiating the result recovers \(f\) by the fundamental theorem of calculus, since the integrated series is differentiable inside the radius and its derivative is the original series. Endpoint behaviour can change in either direction, because the factor \(n+1\) may turn a conditionally convergent endpoint into an absolutely convergent one.
