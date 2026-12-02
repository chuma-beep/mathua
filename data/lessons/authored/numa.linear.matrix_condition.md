# The condition number of a matrix

The condition number measures how strongly a linear system can amplify relative error. A large condition number means an ill-conditioned problem.

## Singular values

For the 2-norm, the condition number is the largest singular value divided by the smallest. It is at least 1.

A singular matrix has a zero singular value, so its condition number is infinite.

The condition number is a property of the matrix, not of the algorithm used to solve the system.

## The diagonal case

For a diagonal matrix, the singular values are the absolute values of the diagonal entries. The condition number is the largest magnitude divided by the smallest.

Scaling a row changes the matrix but not the underlying difficulty in a simple way. The condition number captures that difficulty.

A diagonal matrix with entries of very different sizes is ill-conditioned.

## Digits of accuracy

A condition number of \(10^k\) can cost about \(k\) decimal digits of accuracy. This is a rule of thumb, not a guarantee.

Ill-conditioning is a property of the problem. A stable algorithm cannot remove it, though it can avoid adding to it.

A backward-stable algorithm solves a nearby problem exactly, which is the best guarantee available in floating point.

## Theorem (the condition number amplifies data errors)

For nonsingular $A$ with $\kappa(A)=\|A\|\|A^{-1}\|$, the relative error in the solution of $Ax=b$ satisfies
$$\frac{\|\delta x\|}{\|x\|}\le\kappa(A)\frac{\|\delta b\|}{\|b\|},$$
and the bound is attained for suitable data.

## Proof

From $A\delta x=\delta b$ we get $\|\delta x\|\le\|A^{-1}\|\|\delta b\|$, while $\|b\|=\|Ax\|\le\|A\|\|x\|$. Multiplying the first inequality by $\|A\|/\|b\|$ and using the second gives the bound. Sharpness comes from choosing $b$ along the left singular vector of the smallest singular value and $\delta b$ along that of the largest.

## Worked example

**Step 1.** $A=\mathrm{diag}(1,10^{-3})$, $b=(1,0)$.
**Step 2.** $\|A\|=1$, $\|A^{-1}\|=10^{3}$, so $\kappa=10^{3}$.
**Step 3.** Perturb $\delta b=(0,10^{-4})$: relative $10^{-4}$; then $\delta x=(0,0.1)$, relative $0.1$.

**Answer.** amplification $1000=\kappa(A)$.

**Check.** $A(x+\delta x)=(1,10^{-4})=b+\delta b$, so the perturbed solution is exact for the perturbed data.

### Common mistake

concluding that a large $\kappa$ makes an answer wrong; it bounds amplification, so exact data still gives an exact answer.
