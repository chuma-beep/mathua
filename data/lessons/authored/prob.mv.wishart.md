# The Wishart distribution

The Wishart distribution is the law of a sum of outer products of independent Gaussian vectors. It generalises the chi-squared distribution to matrices.

## Definition

For \(n\) independent centred Gaussian vectors with covariance \(\Sigma\), the sum of their outer products is Wishart with \(n\) degrees of freedom.

## Mean

The expectation is \(n\Sigma\), so the normalised matrix is an unbiased estimator of the covariance.

## Special case

In one dimension the Wishart law reduces to a scaled chi-squared law.

To check your understanding, draw Gaussian vectors, multiply the covariance and take one dimension.

The Wishart is the sample covariance matrix's law.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (mean and covariance of the Wishart matrix)

Let \(X_1,\dots,X_n\) be independent \(N_p(0,\Sigma)\) vectors and
\[
W=\sum_{a=1}^{n}X_aX_a^{T}.
\]
Then \(E[W]=n\Sigma\), and for the entries \(w_{ij}\),
\[
\operatorname{Cov}(w_{ij},w_{kl})=n\left(\sigma_{ik}\sigma_{jl}+\sigma_{il}\sigma_{jk}\right).
\]

## Proof

Linearity of expectation and \(E[X_aX_a^{T}]=\Sigma\) give \(E[W]=n\Sigma\).

For the covariance, write \(w_{ij}=\sum_{a=1}^{n}X_{ai}X_{aj}\). Vectors with different indices \(a\) are independent and the summands have mean \(\sigma_{ij}\), so only the terms with \(a=b\) survive:
\[
\operatorname{Cov}(w_{ij},w_{kl})
=\sum_{a=1}^{n}\operatorname{Cov}(X_{ai}X_{aj},X_{ak}X_{al}).
\]
For a centred Gaussian vector, Isserlis' theorem expands the fourth moment as
\[
E[X_iX_jX_kX_l]=\sigma_{ij}\sigma_{kl}+\sigma_{ik}\sigma_{jl}+\sigma_{il}\sigma_{jk}.
\]
Subtracting \(E[X_iX_j]E[X_kX_l]=\sigma_{ij}\sigma_{kl}\) leaves \(\sigma_{ik}\sigma_{jl}+\sigma_{il}\sigma_{jk}\), and the sum over \(a\) multiplies by \(n\).

## Worked example

Take \(n=10\) and
\[
\Sigma=\begin{pmatrix}2&0.5\\0.5&1\end{pmatrix}.
\]
Compute \(E[W]\), \(\operatorname{Var}(w_{11})\), \(\operatorname{Var}(w_{12})\) and \(\operatorname{Cov}(w_{11},w_{12})\).

The mean is
\[
E[W]=10\begin{pmatrix}2&0.5\\0.5&1\end{pmatrix}
=\begin{pmatrix}20&5\\5&10\end{pmatrix}.
\]
For the variances use the entry formula with the index pattern that matches each case:
\[
\operatorname{Var}(w_{11})=n(\sigma_{11}\sigma_{11}+\sigma_{11}\sigma_{11})=2n\sigma_{11}^{2}=2(10)(4)=80,
\]
\[
\operatorname{Var}(w_{12})=n(\sigma_{11}\sigma_{22}+\sigma_{12}\sigma_{12})=10(2+0.25)=22.5.
\]
For the cross term, \(\sigma_{11}\sigma_{12}+\sigma_{11}\sigma_{12}=2\sigma_{11}\sigma_{12}\), so
\[
\operatorname{Cov}(w_{11},w_{12})=10(2)(2)(0.5)=20.
\]

**Answer.** \(E[W]=\begin{pmatrix}20&5\\5&10\end{pmatrix}\), \(\operatorname{Var}(w_{11})=80\), \(\operatorname{Var}(w_{12})=22.5\) and \(\operatorname{Cov}(w_{11},w_{12})=20\).

**Check.** The symmetric entry obeys \(\operatorname{Var}(w_{21})=\operatorname{Var}(w_{12})=22.5\). The cross covariance is positive, as it must be: \(w_{11}\) and \(w_{12}\) both grow when the first coordinate grows. The special case \(n=1\) gives \(E[W]=\Sigma\) and \(\operatorname{Var}(w_{11})=2\sigma_{11}^{2}\), the variance of \(\sigma_{11}\) times a chi-square variable with one degree of freedom.

### Common mistake

The entries of \(W\) are not independent scaled chi-square variables. That description holds only when \(\Sigma\) is diagonal, where the off-diagonal entries are centred but still correlated with the diagonal. Here \(\operatorname{Cov}(w_{11},w_{12})=20\neq0\).
