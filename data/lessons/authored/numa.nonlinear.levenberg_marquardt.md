# Levenberg-Marquardt

Levenberg-Marquardt interpolates between Gauss-Newton and gradient descent by adding a damping term to the normal equations. It is a standard solver for nonlinear least squares.

## The system

Solve \((J^{T}J+\lambda I)s=-J^{T}r\). As \(\lambda\to 0\) the step approaches Gauss-Newton; as \(\lambda\to\infty\) it approaches a short gradient step.

## Damping update

A successful step reduces lambda, usually by a factor of ten; a failed step increases it by the same factor. The damping adapts to the local linearity.

## Cost

Each trial step needs a linear solve with the same matrix plus a diagonal shift. Factorising the normal matrix once per damping value is the dominant cost.

To check your understanding, add the damping term, reduce after success and factor once per lambda.

The damping parameter is a dial between speed and safety.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Levenberg-Marquardt interpolates between Gauss-Newton and gradient descent)

For nonlinear least squares with residual $r(x)$ and Jacobian $J$, the step solves
$$(J^{\mathsf T}J+\lambda I)p=-J^{\mathsf T}r;$$
as $\lambda\to0$ it becomes the Gauss-Newton step, and as $\lambda\to\infty$ it approaches a short step along $-J^{\mathsf T}r$, the steepest-descent direction.

## Proof

The normal equations of the linearised problem are $J^{\mathsf T}Jp=-J^{\mathsf T}r$; adding $\lambda I$ bounds the smallest eigenvalue below by $\lambda$, so the system is always solvable and the step length is controlled. Multiplying the augmented system by $(J^{\mathsf T}J+\lambda I)^{-1}$ and letting $\lambda$ grow shows $p\approx-J^{\mathsf T}r/\lambda$, parallel to the negative gradient. The damping thus trades step quality for robustness.

## Worked example

**Step 1.** $r(x)=x-1$ (one residual), $J=1$, at $x=0$: $J^{\mathsf T}J=1$, $J^{\mathsf T}r=-1$.
**Step 2.** With $\lambda=0$: $p=1$, the exact Gauss-Newton step.
**Step 3.** With $\lambda=3$: $p=1/4=0.25$.

**Answer.** $p=1$ undamped, $p=0.25$ with $\lambda=3$.

**Check.** The damped step is a quarter of the full one, so the algorithm approaches the solution more slowly but never overshoots on this linear residual.

### Common mistake

decreasing $\lambda$ after a rejected step; the standard rule is to increase damping when the residual fails to decrease.
