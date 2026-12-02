# Dirichlet series

A Dirichlet series is a sum of coefficients divided by powers of n. Its convergence is controlled by an abscissa rather than a radius.

## Coefficients and exponents

A Dirichlet series has the form sum a_n over n to the s. The coefficients a_n and the complex exponent s both matter. A constant coefficient gives the Riemann zeta series.

## The abscissa of convergence

The set of s where the series converges is a half-plane. Its boundary is the abscissa of convergence. The series may converge conditionally on the boundary itself.

## Values at a point

Substitute a real or complex s to obtain a numerical series. Convergence at that point follows from the abscissa. The value is the sum of the resulting numerical series.

Practice connects the three sections: state the relation, carry out the computation and interpret the result. A second method is a useful check when one is available.

A complete answer states the governing relation, substitutes the given values and reports the result with the correct sign and units.

## Worked example

The Riemann zeta series \(\sum n^{-s}\) has coefficients \(a_n=1\) and abscissa of convergence \(1\): it converges for \(\operatorname{Re}s>1\) and diverges at \(s=1\). Changing the coefficients moves the abscissa. Take \(a_n=(-1)^{n-1}\), the eta series. At \(s=1/2\) the terms are \((-1)^{n-1}n^{-1/2}\), whose sizes decrease to zero, so the alternating test gives convergence. At \(s=0\) the terms are \((-1)^{n-1}\), which do not tend to zero, so the series diverges. Hence the abscissa is \(0\), one unit left of the zeta abscissa, even though both series have coefficients of size one. The coefficients, not their size alone, set the half-plane.

## Derivation

Suppose \(\sum a_nn^{-s_0}\) converges and let \(A_N=\sum_{n\le N}a_nn^{-s_0}\), so \(|A_N|\le M\). For \(s\) with \(\sigma=\operatorname{Re}s>\sigma_0=\operatorname{Re}s_0\), write \(n^{-s}=n^{-s_0}n^{-(s-s_0)}\) and apply Abel summation:
\[
\sum_{n=1}^{N}a_nn^{-s}=A_NN^{-(s-s_0)}+\sum_{n=1}^{N-1}A_n\left(n^{-(s-s_0)}-(n+1)^{-(s-s_0)}\right).
\]
The first term tends to zero because \(N^{-\sigma+\sigma_0}\to 0\). The sum converges absolutely, since the differences are bounded by \(C n^{-\sigma+\sigma_0-1}\) and \(A_n\) is bounded. Therefore convergence at \(s_0\) forces convergence at every \(s\) with larger real part, so the convergence set is a half-plane. Its boundary \(\sigma_c=\inf\{\sigma:\text{convergence}\}\) is the abscissa of convergence. The same argument applied to \(|a_n|\) defines the abscissa of absolute convergence \(\sigma_a\ge\sigma_c\). Between the two abscissas the series converges conditionally, as eta does at \(s=1/2\). The series converges uniformly on compact subsets of the half-plane \(\sigma>\sigma_c\), because the bound above depends only on \(\sigma\) and the distance from the boundary.
