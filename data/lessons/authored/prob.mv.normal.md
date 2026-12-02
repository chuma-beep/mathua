# The multivariate normal

The multivariate normal is determined by a mean vector and a positive semidefinite covariance matrix. Every linear combination of its coordinates is normal.

## Density

When the covariance is invertible, the density is proportional to the exponential of minus half the squared Mahalanobis distance.

## Linear maps

An affine map sends a multivariate normal to another multivariate normal with transformed mean and covariance.

## Independence

Jointly normal coordinates are independent exactly when their covariance is zero, a property that fails for general distributions.

To check your understanding, invert the covariance, transform the mean and check the covariance.

The multivariate normal is closed under affine maps and conditioning.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (affine maps and independence)

Let \(X\sim N_d(\mu,\Sigma)\) with \(\Sigma\) positive semidefinite. For a matrix \(A\) of size \(m\times d\) and a vector \(b\in\mathbb{R}^m\),
\[
AX+b \sim N_m(A\mu+b,\;A\Sigma A^{T}).
\]
If \(\Sigma\) is block diagonal then the corresponding blocks of \(X\) are independent.

## Proof

The characteristic function of \(X\) is
\[
\varphi_X(t)=\exp\left(i t^{T}\mu-\tfrac12 t^{T}\Sigma t\right).
\]
For \(Y=AX+b\),
\[
\varphi_Y(u)=e^{i u^{T}b}\,\varphi_X(A^{T}u)
=\exp\left(i u^{T}(A\mu+b)-\tfrac12 u^{T}A\Sigma A^{T}u\right),
\]
which is the characteristic function of \(N_m(A\mu+b,A\Sigma A^{T})\). That proves the affine formula.

Suppose \(\Sigma=\operatorname{diag}(\Sigma_1,\Sigma_2)\) and split \(t=(t_1,t_2)\) to match. The exponent becomes
\[
i t_1^{T}\mu_1-\tfrac12 t_1^{T}\Sigma_1 t_1
+i t_2^{T}\mu_2-\tfrac12 t_2^{T}\Sigma_2 t_2,
\]
so \(\varphi_X(t)=\varphi_{X_1}(t_1)\varphi_{X_2}(t_2)\). A characteristic function that factorizes into the product of its marginal characteristic functions means the blocks are independent.

## Worked example

Let \(X\sim N_3(0,\Sigma)\) with
\[
\Sigma=\begin{pmatrix}2&1&0\\1&2&0\\0&0&3\end{pmatrix},
\]
and set \(Y=X_1+X_2\). Find the law of \(Y\) and decide whether \(Y\) and \(X_3\) are independent.

Write \(Y=a^{T}X\) with \(a=(1,1,0)^{T}\). The affine rule gives mean \(0\) and variance
\[
a^{T}\Sigma a = 2+2+2(1)=6.
\]
The covariance with \(X_3\) is
\[
\operatorname{Cov}(Y,X_3)=a^{T}\Sigma e_3 = 0.
\]
The vector \((Y,X_3)\) is jointly normal because it is a linear image of \(X\).

**Answer.** \(Y\sim N(0,6)\), and \(Y\) is independent of \(X_3\sim N(0,3)\) because their covariance is zero and they are jointly normal.

**Check.** The variances add with the covariance twice: \(2+2+2\cdot1=6\). The third column of \(\Sigma\) is zero in its first two entries, so the covariance with \(X_3\) is zero. The \(2\times2\) block \(\begin{pmatrix}2&1\\1&2\end{pmatrix}\) has eigenvalues \(3\) and \(1\), both positive, so it is a valid covariance matrix.

### Common mistake

Zero covariance implies independence only for a jointly normal pair. If \(Z\) is standard normal and \(W=Z^{2}\), then \(\operatorname{Cov}(Z,W)=E[Z^{3}]=0\), yet \(W\) is a function of \(Z\) and the pair is dependent. The multivariate normal is the special structure that makes the implication valid.
