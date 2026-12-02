# The BFGS update

BFGS builds an approximation to the inverse Hessian from observed steps and gradients, so a quasi-Newton method gets curvature information without assembling second derivatives. The update is a rank-two correction that keeps the approximation symmetric and positive definite when the curvature condition holds.

## Updating the inverse Hessian

Let the step be s and the gradient change be y. The update adds two outer products to the current inverse approximation, one along s and one along the product of the approximation with y. The denominators are the inner products of s with y and of y with the approximation applied to y. A positive denominator keeps the result positive definite.

## Testing the secant condition

The updated approximation should map the gradient change to the step, which is the secant equation. Testing it means multiplying the new matrix by y and comparing with s. The condition is what the update is constructed to satisfy, so a failure indicates an arithmetic error rather than a limitation of the method.

## Applying a rank-two update

A rank-two update changes the matrix along two directions rather than one. The BFGS correction is exactly of that form, which is why it can add curvature information without destroying the existing approximation. Applying it to a vector costs a few inner products and vector operations, never a matrix factorization.

BFGS is the practical compromise between gradient descent and Newton. It keeps the cost per iteration low while recovering enough curvature to converge quickly on smooth problems.

## Worked example

Take one BFGS step on \(f(x)=\tfrac12(x_1^2+2x_2^2)\) from \(x_0=(1,1)\) with \(B_0=I\).

**Step 1. Gradient.** \(\nabla f=(x_1,2x_2)=(1,2)\), so \(x_1=(1,1)-(1,2)=(0,-1)\).

**Step 2. Differences.** \(s=x_1-x_0=(-1,-2)\) and \(y=\nabla f(x_1)-\nabla f(x_0)=(0,-2)-(1,2)=(-1,-4)\).

**Step 3. Update.** With \(y^\top s=1+8=9\) and \(s^\top s=5\),
\[
B_1=I+\frac{yy^\top}{9}-\frac{ss^\top}{5}
=\begin{pmatrix}0.911&0.044\\0.044&1.978\end{pmatrix}.
\]

**Answer.** \(B_1\) now approximates the true Hessian \(\mathrm{diag}(1,2)\) far better than \(I\), using only one gradient difference.

**Check.** The secant equation holds: \(B_1s=(-1,-4)=y\).

## Derivation

BFGS chooses the symmetric update that satisfies the secant equation \(Bs=y\) and stays closest to the previous matrix in a weighted Frobenius norm. The rank-two form above is the closed-form solution of that variational problem.

### Common mistake

Applying the update with a near-zero \(y^\top s\). The denominator is the curvature along the step, and when it vanishes or is negative the update is skipped or damped.
