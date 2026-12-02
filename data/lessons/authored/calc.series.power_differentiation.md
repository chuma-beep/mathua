# Differentiating power series

A power series may be differentiated term by term inside its interval of convergence. Differentiation multiplies each coefficient by its exponent and lowers the exponent by one.

## Term-by-term differentiation

If \(f(x)=\sum a_n x^n\), then
\[
f'(x)=\sum_{n=1}^{\infty}n a_n x^{n-1}.
\]
The coefficient of \(x^{n-1}\) is \(n a_n\). The radius of convergence does not change, although the behaviour at the endpoints may.

A differentiation question usually asks for one coefficient. Read the exponent, multiply by the matching coefficient and stop.

## The geometric series

Differentiating the geometric series gives
\[
\frac{1}{(1-x)^2}=\sum_{n=1}^{\infty}n x^{n-1}.
\]
The coefficient of \(x^k\) is \(k+1\). The coefficients grow linearly, which is why the radius of convergence is still 1 and why the series diverges at both endpoints.

A second differentiation produces the coefficients \(n(n-1)\) and the series for \(2/(1-x)^3\). Each differentiation raises the polynomial degree of the coefficient.

## The even series

The even geometric series is
\[
\sum_{n=0}^{\infty}x^{2n}=\frac{1}{1-x^2}.
\]
Differentiating gives
\[
\sum_{n=1}^{\infty}2n x^{2n-1}=\frac{2x}{(1-x^2)^2}.
\]
Only odd powers appear. The coefficient of \(x^{2k-1}\) is \(2k\), so the coefficients are the positive even numbers in order.

The missing even powers are not an accident. The original series had only even powers, and differentiation lowers every exponent by one.

## Worked example

Differentiate \(\sum_{n\ge 0}x^n=1/(1-x)\) inside the unit interval:
\[
\sum_{n\ge 1}nx^{n-1}=\frac{1}{(1-x)^2}.
\]
At \(x=1/2\) the left side is \(\sum n/2^{n-1}=1+1+0.75+0.5+0.3125+\cdots=4\), and the right side is \(1/(1/2)^2=4\). Multiplying by \(x\) gives \(\sum nx^n=x/(1-x)^2\), which at \(x=1/2\) is \(2\). The radius is still one: the differentiated series diverges at \(x=1\), and at \(x=-1\) the original series diverges too, so the endpoint behaviour has not improved. Differentiating \(x/(1-x)^2\) again produces \(\sum n^2x^{n-1}\), still with radius one.

## Derivation

Let \(f(x)=\sum a_nx^n\) have radius \(R>0\). For any \(r<R\), the series converges uniformly on \(|x|\le r\) by the Weierstrass test, since \(|a_nx^n|\le|a_n|r^n\) and \(\sum|a_n|r^n\) converges. Term-by-term differentiation is justified on \(|x|<R\) by the theorem that a uniformly convergent series of differentiable functions with uniformly convergent derivatives may be differentiated term by term. The derivative series is
\[
g(x)=\sum_{n\ge 1}na_nx^{n-1}.
\]
Its radius is the same, because
\[
\limsup_{n\to\infty}|na_n|^{1/n}=\limsup_{n\to\infty}|a_n|^{1/n},
\]
using \(n^{1/n}\to 1\). Hence \(g\) converges exactly on the same open interval, and \(f'=g\) there. The endpoint behaviour can change, because the factor \(n\) may destroy conditional convergence at an endpoint while the radius stays fixed. Repeating the argument differentiates any number of times inside the radius, and integrating term by term is justified by the same uniform convergence.
