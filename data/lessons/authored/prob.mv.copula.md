# Copulas

A copula separates the dependence structure of a random vector from its marginal distributions.

## Sklar's theorem

Every joint distribution can be written as a copula evaluated at the marginal distribution functions.

## Gaussian copula

The Gaussian copula applies the normal joint distribution to transformed uniforms, giving a dependence model with arbitrary margins.

## Invariance

Copulas are invariant under strictly increasing transformations of each coordinate, so they capture rank dependence only.

To check your understanding, apply the marginal CDFs, transform to uniforms and transform one coordinate.

A copula is dependence without margins.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Sklar's theorem)

Let \(F\) be a joint distribution function with marginals \(F_1,\dots,F_d\).
Then there is a copula \(C:[0,1]^d\to[0,1]\) with
\[
F(x_1,\dots,x_d)=C(F_1(x_1),\dots,F_d(x_d)).
\]
If the marginals are continuous, \(C\) is unique and is given by
\[
C(u_1,\dots,u_d)=F(F_1^{-1}(u_1),\dots,F_d^{-1}(u_d)).
\]

## Proof

Define \(U_i=F_i(X_i)\). When \(F_i\) is continuous, \(U_i\) is uniform on
\([0,1]\), because \(\Pr(U_i\le u)=\Pr(X_i\le F_i^{-1}(u))=u\). Then
\[
\Pr(U_1\le u_1,\dots,U_d\le u_d)
=\Pr(X_1\le F_1^{-1}(u_1),\dots,X_d\le F_d^{-1}(u_d)),
\]
which is the joint distribution evaluated at the quantiles. That function of
\((u_1,\dots,u_d)\) is a copula by construction, and it reproduces \(F\) through
the substitution \(u_i=F_i(x_i)\). Uniqueness follows because the quantile
transform is a bijection on the support when the marginals are continuous, so any
two copulas that reproduce \(F\) agree on the whole unit cube.

## Worked example

Take the Gaussian copula with correlation \(\rho=0.5\), and evaluate
\(C(0.5,0.5)\). Since \(\Phi^{-1}(0.5)=0\),
\[
C(0.5,0.5)=\Phi_{0.5}(0,0),
\]
the bivariate normal probability of the lower-left quadrant. For a standard
bivariate normal with correlation \(\rho\),
\[
\Phi_\rho(0,0)=\frac14+\frac{\arcsin\rho}{2\pi}.
\]
With \(\rho=0.5\), \(\arcsin(0.5)=\pi/6\), so
\[
C(0.5,0.5)=\frac14+\frac{\pi/6}{2\pi}=\frac14+\frac1{12}=\frac13.
\]

**Answer.** \(C(0.5,0.5)=1/3\approx0.3333\).

**Check.** \(\arcsin(0.5)=\pi/6\); dividing by \(2\pi\) gives \(1/12\), and
\(1/4+1/12=1/3\).

### Common mistake

A copula does not determine the marginal distributions. It describes how the
marginals are coupled, and the same copula can be paired with different marginals to
produce different joint laws. The copula is invariant under strictly increasing
transformations of each coordinate, which is exactly why it isolates dependence
from the margins.
