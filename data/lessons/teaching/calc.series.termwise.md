# Termwise Differentiation and Integration

Inside the interval of convergence, a power series can be differentiated and integrated one term at a time. The new series keeps the same radius of convergence.

## Differentiating a power series

If \(f(x)=\sum a_n x^n\), then \(f'(x)=\sum n a_n x^{n-1}\) inside the interval of convergence. The constant term disappears, and the coefficient of \(x^{n-1}\) becomes \(n a_n\).

For \(f(x)=1+x+2x^2+3x^3\), the derivative is \(1+4x+9x^2\). The coefficient of \(x^2\) in the derivative is 9, which is three times the coefficient of \(x^3\) in the original series.

## Integrating a power series

Termwise integration gives \(\int f(x)\,dx=C+\sum a_n x^{n+1}/(n+1)\). The coefficient of \(x^{n+1}\) is \(a_n/(n+1)\). The constant of integration is chosen by the initial condition.

For \(f(x)=1+2x+3x^2\), the antiderivative with value zero at the origin is \(x+x^2+x^3\). The coefficient of \(x^3\) is one, which is the original coefficient 3 divided by 3.

## When termwise operations are valid

Termwise differentiation and integration are valid inside the interval of convergence because the series converges uniformly on every closed subinterval there. The radius of convergence does not change under either operation.

Endpoints require separate checking. A series may converge at an endpoint while its derivative diverges there, or the integrated series may converge at a point where the original did not. Always test endpoints with the original and the new series.

## Worked example

Start with \(1/(1-x)=\sum_{n\ge 0}x^n\) and integrate from zero:
\[
-\ln(1-x)=\sum_{n\ge 0}\frac{x^{n+1}}{n+1}=x+\frac{x^2}{2}+\frac{x^3}{3}+\cdots
\]
At \(x=1/2\) the right side is \(0.5+0.125+0.041667+\cdots=\ln2=0.693147\). Differentiate that result and multiply by \(-1\):
\[
\frac{1}{1-x}=\sum_{n\ge 0}x^n,
\]
which returns the series started from. Differentiation and integration are inverse operations on the series, term by term, and each keeps the radius at one. A termwise question usually asks for one coefficient: the coefficient of \(x^5\) in the integral is the coefficient of \(x^4\) in the original divided by five.

## Derivation

Let \(f(x)=\sum a_nx^n\) have radius \(R\) and let \(|x|<r<R\). The series converges uniformly on \([-r,r]\). Uniform convergence justifies both operations on that interval. For differentiation, the partial sums \(f_N\) satisfy \(f_N'\to\sum na_nx^{n-1}\) uniformly on \([-r,r]\) by the Weierstrass test applied to \(\sum n|a_n|r^{n-1}\), which converges because \(n r^{n-1}\) grows slower than any geometric factor. A standard theorem then gives \(f'=\lim f_N'\), so
\[
f'(x)=\sum_{n\ge1}na_nx^{n-1}.
\]
For integration, uniform convergence and continuity give
\[
\int_0^xf(t)\,dt=\lim_{N\to\infty}\int_0^xf_N(t)\,dt
=\sum_{n\ge0}\frac{a_n}{n+1}x^{n+1}.
\]
Both new series have the same radius as the original, because the factors \(n\) and \(1/(n+1)\) have \(n\)th roots tending to one. The operations hold on the open interval of convergence, and the endpoints must be checked separately because uniform convergence can fail there.
