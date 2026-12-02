# Covariance matrices

A covariance matrix collects the variances on its diagonal and the covariances off it. It is symmetric and positive semidefinite.

## Properties

For any vector \(a\), the variance of \(a^TX\) is \(a^T\Sigma a\), which is non-negative, so \(\Sigma\) is positive semidefinite.

## Decomposition

An eigendecomposition writes the matrix as a rotation, a diagonal scaling and the inverse rotation.

## Rank

The rank equals the dimension of the support of the centred random vector, so a singular matrix signals a linear constraint.

To check your understanding, take a linear combination, diagonalise and count positive eigenvalues.

Covariance matrices encode variances and linear dependence together.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Covariance matrix)

For a random vector \(X\) with mean \(\mu\),
\[
\Sigma=\mathbb{E}[(X-\mu)(X-\mu)^{\mathsf T}]
\]
is symmetric and positive semidefinite: \(a^{\mathsf T}\Sigma a\ge0\) for every
\(a\). It is singular exactly when some non-zero linear combination \(a^{\mathsf T}X\)
is almost surely constant. For a matrix \(A\) and vector \(b\),
\[
\operatorname{Cov}(AX+b)=A\Sigma A^{\mathsf T}.
\]

## Proof

For any \(a\),
\[
a^{\mathsf T}\Sigma a
=\mathbb{E}\left[(a^{\mathsf T}(X-\mu))^2\right]
=\operatorname{Var}(a^{\mathsf T}X)\ge0,
\]
so \(\Sigma\) is positive semidefinite. If \(a^{\mathsf T}\Sigma a=0\), then
\(a^{\mathsf T}(X-\mu)=0\) almost surely, so \(a^{\mathsf T}X=a^{\mathsf T}\mu\) is
constant. Conversely a constant combination gives a zero variance and a singular
matrix. The transformation rule follows from
\[
\mathbb{E}[(AX+b-A\mu-b)(AX+b-A\mu-b)^{\mathsf T}]
=A\,\mathbb{E}[(X-\mu)(X-\mu)^{\mathsf T}]\,A^{\mathsf T}.
\]

## Worked example

Let \(X_1\) have variance 4, let \(X_2\) have variance 9, and let
\(\operatorname{Cov}(X_1,X_2)=3\). Then
\[
\Sigma=\begin{pmatrix}4&3\\3&9\end{pmatrix},
\qquad
\rho=\frac{3}{2\cdot3}=0.5.
\]
The determinant is \(4\cdot9-3\cdot3=27\), and the eigenvalues are
\[
\lambda=\frac{13\pm\sqrt{169-108}}{2}=\frac{13\pm\sqrt{61}}{2},
\]
that is \(10.4051\) and \(2.5949\).

**Answer.** \(\rho=0.5\), \(\det\Sigma=27\), eigenvalues \(10.4051\) and \(2.5949\), both
positive.

**Check.** \(3/(2\cdot3)=0.5\); \(36-9=27\); \(\sqrt{61}=7.81025\), so
\((13+7.81025)/2=10.4051\) and \((13-7.81025)/2=2.5949\).

### Common mistake

A positive covariance does not bound the correlation above by anything other
than 1, and it does not say the variables are independent. Here
\(\operatorname{Cov}=3\) gives \(\rho=0.5\), but the same covariance with different
variances could give a correlation near 1. Independence requires the whole joint law
to factor, not just the covariance to vanish.
