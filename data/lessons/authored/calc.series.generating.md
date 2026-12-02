# Ordinary generating functions as series

## From sequence to series

A generating function packs a sequence into a power series: \(G(x) = \sum a_n x^n\). For \(a_n = n\) the series is \(x + 2x^2 + 3x^3 + \cdots\), which sums to \(x/(1-x)^2\) inside the unit interval. At \(x = 0.1\) the first three terms give 0.12 against the closed value 0.1235.

## Extracting a coefficient

The coefficient is recovered by differentiation: \(a_n = G^{(n)}(0)/n!\). For \(G(x) = 1/(1-2x) = \sum 2^n x^n\) the coefficient of \(x^3\) is 8. Three derivatives at zero give \(48/6 = 8\). Division in closed form is often the shorter route when the pattern is visible.

## The geometric generating function

The geometric generating function is the base case: \(\sum x^n = 1/(1-x)\) has every coefficient equal to 1. At \(x = 1/2\) the series totals 2. Differentiating and multiplying by \(x\) gives \(x/(1-x)^2 = \sum n x^n\), which at \(x = 1/2\) also totals 2, so \(\sum n/2^n = 2\).

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

The Fibonacci sequence \(F_0=0\), \(F_1=1\), \(F_{n}=F_{n-1}+F_{n-2}\) has generating function
\[
G(x)=\sum_{n\ge 0}F_nx^n=\frac{x}{1-x-x^2}.
\]
Expanding the right side by the recurrence for the coefficients gives \(x+x^2+2x^3+3x^4+5x^5+\cdots\), which matches the sequence. The coefficient of \(x^{10}\) is \(F_{10}=55\). Extracting it by differentiation would need ten derivatives; expanding the rational function or using \(F_n=(\varphi^n-\psi^n)/\sqrt5\) is shorter. The radius of convergence is the distance from zero to the nearest root of \(1-x-x^2\), namely \(1/\varphi=0.618034\).

## Derivation

Multiply the recurrence by \(x^n\) and sum from \(n\ge 2\):
\[
\sum_{n\ge 2}F_nx^n=\sum_{n\ge 2}F_{n-1}x^n+\sum_{n\ge 2}F_{n-2}x^n.
\]
In terms of \(G\),
\[
G-F_0-F_1x=x(G-F_0)+x^2G.
\]
With \(F_0=0\) and \(F_1=1\),
\[
G(1-x-x^2)=x,\qquad G=\frac{x}{1-x-x^2}.
\]
More generally, every linear recurrence with constant coefficients produces a rational generating function whose denominator is the characteristic polynomial read backwards. The coefficient extraction \(a_n=G^{(n)}(0)/n!\) is Taylor's theorem, and partial fractions turn the rational function into a sum of geometric series, one per root of the denominator. The radius is the modulus of the nearest singularity, which is the smallest root of the denominator.
