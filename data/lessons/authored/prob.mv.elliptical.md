# Elliptical distributions

Elliptical distributions have level sets that are ellipses centred at a common point. They share the linear structure of the multivariate normal without requiring Gaussian tails.

## Representation

A random vector is elliptical when it equals a location plus a random scale times a fixed matrix applied to a uniform direction on the sphere.

## Covariance

When the scale has finite second moment, the covariance is a multiple of the matrix defining the ellipses.

## Examples

The multivariate normal, Student t and Cauchy families are elliptical, with different tail behaviour.

To check your understanding, pick a random direction, compute the scale moment and name a Gaussian case.

Elliptical families keep the geometry and change the tails.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Affine maps of elliptical vectors)

A random vector \(X\) is elliptical when
\[
X\;\overset{d}{=}\;\mu+R\,A\,Z,
\]
where \(Z\) is uniform on the unit sphere in \(\mathbb R^k\), \(A\) is a
\(d\times k\) matrix, \(R\ge0\) is independent of \(Z\), and \(\mu\in\mathbb R^d\).
Its covariance is proportional to \(\Sigma=AA^{\mathsf T}\), and for any matrix
\(B\) and vector \(c\),
\[
BX+c\;\overset{d}{=}\;(B\mu+c)+R\,(BA)\,Z,
\]
so \(BX+c\) is elliptical with location \(B\mu+c\) and shape \(B\Sigma B^{\mathsf T}\).

## Proof

The representation writes \(X-\mu=R\,AZ\). Apply \(B\):
\[
B(X-\mu)=R\,(BA)Z.
\]
The random variable \(Z\) is still uniform on the sphere, \(R\) is still independent
of it, and the matrix \(BA\) plays the role of \(A\). Hence \(BX+c\) has the
elliptical representation with location \(B\mu+c\). Its covariance is
\[
\mathbb{E}[R^2]\,(BA)\,\mathbb{E}[ZZ^{\mathsf T}]\,(BA)^{\mathsf T}
=\frac{\mathbb{E}[R^2]}{k}\,BAA^{\mathsf T}B^{\mathsf T},
\]
which is proportional to \(B\Sigma B^{\mathsf T}\) with
\(\Sigma=AA^{\mathsf T}\).

## Worked example

Take a bivariate elliptical vector with
\[
\Sigma=\begin{pmatrix}1&0.6\\0.6&1\end{pmatrix},
\qquad \mu=0,
\]
and set \(Y=X_1+X_2\). Then \(Y\) is elliptical (in one dimension, any symmetric
law scaled by a positive constant), with
\[
\operatorname{Var}(Y)=\operatorname{Var}(X_1)+\operatorname{Var}(X_2)
+2\operatorname{Cov}(X_1,X_2)=1+1+2(0.6)=3.2.

**Answer.** \(Y\) has mean 0 and variance \(3.2\).

**Check.** \(1+1+1.2=3.2\), which is also
\((1,1)\Sigma(1,1)^{\mathsf T}=1+0.6+0.6+1=3.2\).

### Common mistake

Elliptical does not mean Gaussian. The family keeps the linear and affine
closure of the normal law but allows heavy tails through the radial variable \(R\).
A multivariate \(t\) distribution is elliptical and has polynomial tails, so
assuming normal marginals from an elliptical shape understates tail risk.
