# The Normal Equations

**Normal equations:** the linear system obtained by setting the derivatives of the least-squares sum to zero, which has one equation for each unknown coefficient.

## Setting the derivatives to zero

Minimising a smooth function of several unknowns means setting every partial derivative to zero. For a linear fit those equations are linear in the coefficients, so they form a square system called the normal equations. Their solution is the least-squares fit, and the matrix of the system is built from the inner products of the basis functions.

## Worked: the intercept

Once the slope is known, the intercept is whatever makes the line pass through the centre of mass of the data. With the points one, four and four over x values nought, one and two, the slope is one and a half, the mean of y is three and the mean of x is one, so the intercept is three minus one and a half, which is 1.5. The line always passes through the centroid.

## The conditioning warning

The normal equations square the condition number of the design matrix, so with nearly dependent columns the system becomes hard to solve accurately. This is why a QR factorization is often preferred even though the normal equations are simpler. The equations are still the right way to describe the fit; they are just a poor way to compute it.

## Theorem (normal equations square the condition number)

The least-squares solution via $A^{\mathsf T}Ac=A^{\mathsf T}y$ satisfies $\kappa(A^{\mathsf T}A)=\kappa(A)^2$, so forming the normal equations doubles the conditioning exponent; the QR route $A=QR$, $Rc=Q^{\mathsf T}y$ avoids this.

## Proof

For the 2-norm the singular values of $A^{\mathsf T}A$ are $\sigma_i^2$, so the ratio of largest to smallest is $\kappa^2$. Rounding in forming $A^{\mathsf T}A$ is amplified by the same factor, which is why a matrix with $\kappa=10^8$ loses all accuracy in the normal equations while remaining solvable by QR, whose condition number is $\kappa$.

## Worked example

**Step 1.** $A$ with singular values $1$ and $10^{-4}$, so $\kappa=10^{4}$.
**Step 2.** $A^{\mathsf T}A$ has singular values $1$ and $10^{-8}$, so $\kappa=10^{8}$.
**Step 3.** In double precision the small eigenvalue of $A^{\mathsf T}A$ is below the rounding level of the large one, so it is lost entirely.

**Answer.** $\kappa(A^{\mathsf T}A)=10^{8}$ against $\kappa(A)=10^{4}$.

**Check.** The computed normal matrix is positive semidefinite numerically, with the small eigenvalue reported as 0 or negative.

### Common mistake

using the normal equations because they are shorter to write, then blaming the data for the lost digits.
