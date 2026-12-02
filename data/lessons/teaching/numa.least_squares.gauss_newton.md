# The Gauss-Newton Method

## Nonlinear Least Squares

Nonlinear least squares minimizes a sum of squared residuals that depend nonlinearly on the parameters. The Gauss-Newton method linearizes the residuals at the current estimate.

The linearization turns each iteration into a linear least-squares problem for the parameter step. The step is then added to the current estimate and the process repeats.

The method works best when the residuals are small at the solution. In that case the neglected second-order terms are unimportant and convergence is fast.

## The Normal Equations

The step solves the normal equations involving the Jacobian of the residuals. The matrix of the system is the transpose of the Jacobian times the Jacobian.

That matrix is square with one row and one column per parameter. It is symmetric and positive semidefinite, and it is positive definite when the Jacobian has full column rank.

The right-hand side is the Jacobian transpose applied to the current residual. Solving the system gives the parameter change that best reduces the linearized residual.

## Convergence

For a linear model the Jacobian is constant, so the first step solves the problem exactly. For a nonlinear model several iterations are normally required.

A line search or trust region is often added because a full step can increase the residual. The damped version is known as Levenberg-Marquardt.

The method can stall when the Jacobian loses rank or when the model is badly scaled. Column scaling and a rank-revealing solver make it more robust in practice.

## Theorem (Gauss-Newton solves the linearised least-squares problem)

For residual vector $r(x)$ and Jacobian $J$, the Gauss-Newton step solves $J^{\mathsf T}Jp=-J^{\mathsf T}r$; near a zero-residual solution it converges quadratically, and otherwise linearly with a rate depending on the residual size.

## Proof

Linearise $r(x+p)\approx r+Jp$ and minimise $\|r+Jp\|^2$ over $p$, which is the linear least-squares problem whose normal equations are the stated system. The neglected term is $O(\|p\|^2)$ in the residual, so the step error is second order when $r$ is small at the solution; when the residual does not vanish the curvature term biases the step and the convergence is only linear.

## Worked example

**Step 1.** Fit $f(t)=at$ to $(1,1),(2,2.1),(3,2.9)$.
**Step 2.** $J=(1,2,3)^{\mathsf T}$, so $J^{\mathsf T}J=14$ and $J^{\mathsf T}r$ with $r=(a-1,2a-2.1,3a-2.9)$ at $a=0$ is $-(1+4.2+8.7)=-13.9$.
**Step 3.** The step is $p=13.9/14=0.99286$.

**Answer.** $a=0.99286$ in one step, because the model is linear in the parameter.

**Check.** $\sum t_iy_i=1+4.2+8.7=13.9$ and $\sum t_i^2=14$, matching the closed-form least-squares slope.

### Common mistake

applying Gauss-Newton to a problem with a large residual and expecting quadratic convergence; the method then converges linearly at best.
