# Orthogonal Polynomials

**Orthogonal polynomials:** a sequence of polynomials whose inner products with one another vanish, which makes the least-squares system diagonal and the coefficients independent.

## Why orthogonality helps

If the basis functions are orthogonal, every off-diagonal inner product in the normal equations is zero, so the matrix is diagonal and each coefficient can be computed on its own. Building the fit then becomes a list of independent quotients rather than a coupled system. The inner product is an integral with a weight for continuous data and a sum for discrete data.

## Worked: a coefficient

With an orthogonal basis, the coefficient of each basis function is the inner product of the data with that function divided by the squared norm of the function. There is no coupling to the other coefficients, so each can be found immediately. This is the same formula as the projection of a vector onto an orthogonal basis.

## The classical families

Legendre polynomials are orthogonal with respect to the constant weight on the interval from minus one to one, and Chebyshev polynomials with respect to the reciprocal square-root weight. Using the plain powers of x instead is a poor choice, because they are highly correlated and the normal equations become ill conditioned. Orthogonal families are the stable bases for polynomial fitting.

## Theorem (orthogonal polynomials give a diagonal system)

For a discrete inner product $\langle g,h\rangle=\sum_iw_ig(x_i)h(x_i)$, orthogonal polynomials $\phi_0,\dots,\phi_n$ satisfy $\langle\phi_j,\phi_k\rangle=0$ for $j\neq k$, so the least-squares coefficients are simply $c_j=\langle\phi_j,y\rangle/\langle\phi_j,\phi_j\rangle$.

## Proof

Expanding the residual in the orthogonal basis, $\|y-\sum c_j\phi_j\|^2=\|y\|^2-2\sum c_j\langle\phi_j,y\rangle+\sum c_j^2\|\phi_j\|^2$, a sum of independent quadratics in the $c_j$. Minimising each term separately gives the stated coefficient, and the cross terms are absent precisely because of orthogonality.

## Worked example

**Step 1.** Fit a line by orthogonal polynomials to $(-1,1),(0,0),(1,1)$.
**Step 2.** With $\phi_0=1$ and $\phi_1=x$: $\langle\phi_0,\phi_0\rangle=3$ and $\langle\phi_0,y\rangle=2$, so $c_0=2/3$; $\langle\phi_1,\phi_1\rangle=2$ and $\langle\phi_1,y\rangle=-1+0+1=0$, so $c_1=0$.
**Step 3.** The fit is the constant $2/3$, which is what an even data set demands.

**Answer.** $p(x)=2/3$.

**Check.** The residual vector $(1/3,-2/3,1/3)$ sums to zero and its dot product with $(-1,0,1)$ is also zero, so it is orthogonal to both basis vectors.

### Common mistake

assuming orthogonal polynomials are the monomials; the Gram-Schmidt step is what makes the system diagonal.
