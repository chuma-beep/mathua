# The Condition Number

**Condition number:** For an invertible matrix, the condition number is $\kappa(A) = \sigma_{\max}/\sigma_{\min}$, the ratio of the largest singular value to the smallest. It measures how much the matrix can stretch one direction relative to another.

## How much a matrix can stretch

Singular values are the lengths of the semi-axes of the image of the unit ball. A condition number near 1 means the matrix distorts all directions about equally; a large condition number means some directions are stretched far more than others, so the matrix is close to singular.

## Worked: condition numbers from singular values

1. Singular values 10 and 2 give $\kappa = 10/2 = 5$.
2. Singular values 5 and 0.5 give $\kappa = 5/0.5 = 10$.
3. Equal singular values 9 and 9 give $\kappa = 1$, the best possible conditioning.

## Why conditioning matters

Solving $Ax = b$ can amplify errors by roughly the condition number: a relative error in $b$ may produce a relative error up to $\kappa$ times as large in $x$. A large condition number means digits are lost, so the answer is sensitive to rounding and measurement noise. This is why the SVD is used to diagnose a nearly singular system before solving it.

## Theorem (the condition number bounds the error)

For invertible $A$ with condition number $\kappa(A)=\|A\|\,\|A^{-1}\|$, a perturbation of the data satisfies
$$\frac{\|\delta x\|}{\|x\|}\le\kappa(A)\frac{\|\delta b\|}{\|b\|}.$$
The bound is attained for suitable perturbations.

## Proof

From $Ax=b$ and $A(x+\delta x)=b+\delta b$ we get $\delta x=A^{-1}\delta b$, so $\|\delta x\|\le\|A^{-1}\|\|\delta b\|$. Also $\|b\|=\|Ax\|\le\|A\|\|x\|$, that is $1/\|x\|\le\|A\|/\|b\|$. Multiplying the two inequalities gives the stated bound. Tightness comes from choosing $\delta b$ along the direction maximising $\|A^{-1}\delta b\|$ and $b$ along the direction minimising $\|Ab\|$.

## Worked example

Take $A=\operatorname{diag}(1,0.001)$ and $b=(1,0)$.

**Step 1.** $\|A\|=1$ and $\|A^{-1}\|=\max(1,1000)=1000$, so $\kappa(A)=1000$.

**Step 2.** The exact solution is $x=(1,0)$. Perturb the data by $\delta b=(0,10^{-4})$, a relative change of $\|\delta b\|/\|b\|=10^{-4}$.

**Step 3.** Then $\delta x=A^{-1}\delta b=(0,0.1)$, a relative change $\|\delta x\|/\|x\|=0.1$.

**Answer.** The amplification here is $0.1/10^{-4}=1000=\kappa(A)$: the bound is attained.

**Check.** $A(x+\delta x)=(1,\,0.001\cdot0.1)=(1,10^{-4})=b+\delta b$, so the perturbed solution is exact for the perturbed data.

### Common mistake

Thinking a large condition number makes an answer wrong. It bounds how much an input error can be amplified; exact data with an ill-conditioned matrix still gives an exact answer, and a well-conditioned matrix with bad data still gives a wrong one.
