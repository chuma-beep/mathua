# The Rayleigh quotient

The Rayleigh quotient is a weighted average of the eigenvalues with weights from the vector components. It is stationary exactly at the eigenvectors.

## Definition

For a symmetric matrix, \(R(x)=x^{T}Ax/x^{T}x\) lies between the smallest and largest eigenvalue. Scaling \(x\) leaves the quotient unchanged.

## Stationarity

A vanishing gradient means \(Ax=R(x)x\), so every stationary point is an eigenvector. The quotient there equals the corresponding eigenvalue.

## Convergence rate

Power iteration converges at a rate set by the ratio of the two largest eigenvalues in modulus. The quotient converges twice as fast as the vector.

To check your understanding, compute the quotient, set the gradient to zero and compare the eigenvalue ratio.

The quotient turns a vector into the eigenvalue it is closest to representing.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Rayleigh quotient is stationary at eigenvectors)

For symmetric $A$ the quotient $\rho(x)=x^{\mathsf T}Ax/x^{\mathsf T}x$ satisfies $\lambda_{\min}\le\rho(x)\le\lambda_{\max}$, equals the corresponding eigenvalue at an eigenvector, and has a stationary point there with error quadratic in the eigenvector error.

## Proof

Expand $x=\sum c_iu_i$ in the orthonormal eigenbasis: $\rho(x)=\sum\lambda_ic_i^2/\sum c_i^2$, a weighted average of the eigenvalues with weights $c_i^2$, so it lies between the extremes. At an eigenvector only one weight is nonzero and the average is that eigenvalue. The gradient of $\rho$ is $2(Ax-\rho x)/x^{\mathsf T}x$, which vanishes exactly at eigenvectors, and the Hessian there is positive definite on the orthogonal complement, giving the quadratic error.

## Worked example

**Step 1.** $A=\begin{pmatrix}2&1\\1&2\end{pmatrix}$ at $x=(1,0)$: $\rho=(2+0+0+0)/1=2$.
**Step 2.** At $x=(1,1)$: $\rho=(2+1+1+2)/2=3$, the largest eigenvalue; at $x=(1,-1)$: $\rho=(2-1-1+2)/2=1$, the smallest.
**Step 3.** Every value lies in $[1,3]$, and the eigenvectors attain the endpoints.

**Answer.** $\rho(1,0)=2$, $\rho(1,1)=3$, $\rho(1,-1)=1$.

**Check.** Moving from $x=(1,0)$ to $x=(1,1)$ the quotient rises from 2 to 3; at $x=(1,0.5)$ it is $3.5/1.25=2.8$.

### Common mistake

using the Rayleigh quotient as an eigenvalue estimate without normalising $x$, which changes the value.
