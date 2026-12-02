# Gaussian conditioning

Conditioning a multivariate normal on some coordinates leaves the others normal, with a mean that is linear in the observed values.

## Formula

The conditional mean is the unconditional mean plus the cross-covariance times the inverse covariance of the observed block times the centred observation.

## Variance

The conditional covariance is the Schur complement of the observed block, which does not depend on the observed values.

## Use

The formulas are the basis of the Kalman filter and of Gaussian process regression.

To check your understanding, split the covariance, form the Schur complement and update a state estimate.

Gaussian conditioning is linear updating with a constant variance.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Gaussian conditional formula)

Let \(X=(X_1,X_2)\sim N(\mu,\Sigma)\) with
\[
\mu=\begin{pmatrix}\mu_1\\\mu_2\end{pmatrix},
\qquad
\Sigma=\begin{pmatrix}\Sigma_{11}&\Sigma_{12}\\\Sigma_{21}&\Sigma_{22}\end{pmatrix},
\]
and suppose \(\Sigma_{22}\) is invertible. Then
\[
X_1\mid X_2=x_2\;\sim\;N\!\left(\mu_1+\Sigma_{12}\Sigma_{22}^{-1}(x_2-\mu_2),\;
\Sigma_{11}-\Sigma_{12}\Sigma_{22}^{-1}\Sigma_{21}\right).
\]

## Proof

The joint density is proportional to
\[
\exp\left(-\tfrac12 (x-\mu)^{\mathsf T}\Sigma^{-1}(x-\mu)\right).
\]
Write the block inverse of \(\Sigma\) as
\[
\Sigma^{-1}=
\begin{pmatrix}
A&B\\B^{\mathsf T}&D
\end{pmatrix},
\qquad
A=(\Sigma_{11}-\Sigma_{12}\Sigma_{22}^{-1}\Sigma_{21})^{-1},
\]
and \(B=-A\Sigma_{12}\Sigma_{22}^{-1}\). Expanding the quadratic and collecting
terms in \(x_1\) gives
\[
-\tfrac12(x_1-\mu_1-\Sigma_{12}\Sigma_{22}^{-1}(x_2-\mu_2))^{\mathsf T}
A\,(x_1-\mu_1-\Sigma_{12}\Sigma_{22}^{-1}(x_2-\mu_2))
\]
plus a term that depends on \(x_2\) alone. The conditional density is proportional
to the first factor as a function of \(x_1\), and it is the density of a normal
with covariance \(A^{-1}\) and the stated mean.

## Worked example

Take
\[
\Sigma=\begin{pmatrix}4&2\\2&3\end{pmatrix},
\qquad \mu=0,
\]
and condition on \(X_2=1\). Then
\(\Sigma_{12}\Sigma_{22}^{-1}=2/3\), so the conditional mean is
\((2/3)\cdot1=0.6667\), and the conditional variance is
\[
4-\frac{2\cdot2}{3}=4-\frac43=\frac83=2.6667.
\]

**Answer.** Mean \(0.6667\) and variance \(2.6667\).

**Check.** \(2/3=0.666667\); \(4-1.333333=2.666667\), which is \(8/3\).

### Common mistake

Conditioning a normal does not leave the variance unchanged. Observing
\(X_2\) reduces the uncertainty in \(X_1\) whenever the two are correlated, and the
reduction is exactly \(\Sigma_{12}\Sigma_{22}^{-1}\Sigma_{21}\). The conditional
variance is smaller than \(\Sigma_{11}\) and does not depend on the observed value
\(x_2\); only the mean moves.
