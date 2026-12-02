# Regularised Newton systems

A Newton system with a singular or indefinite Hessian has no useful solution. Adding a multiple of the identity makes it positive definite and bounds the step, which is the principle behind Levenberg-Marquardt.

## The damping

The shifted system solves for a step that trades the Newton direction against a gradient direction. As the damping grows the step shrinks toward the scaled negative gradient.

## The update rule

If the step reduces the model as predicted, the damping is reduced. If it does not, the damping is increased and the step is recomputed, which is a trust-region update expressed as a penalty.

## The Levenberg-Marquardt reading

For a least-squares objective the damped system interpolates between Gauss-Newton and gradient descent. The interpolation is smooth and monotone in the damping parameter.

To check your understanding, shift the Hessian, compare predicted and actual and start from Gauss-Newton.

Regularisation is how a Newton method survives a bad Hessian, and the damping update is the same trade a trust region makes explicitly.

## Worked example

Minimise \(f(x) = \tfrac12 x_1^2 + x_2^3\)? Take instead \(f(x) = \tfrac12 x_1^2 - \tfrac12 x_2^2 + \ldots\): use the simpler case \(H = \begin{pmatrix}0&0\\0&2\end{pmatrix}\), which is singular, at the point \(x = (1,1)\) with gradient \(g = (2, 0)\).

**Step 1.** The Newton system \(H s = -g\) is \(0 \cdot s_1 = -2\), which has no solution.

**Step 2.** Add \(\delta = 1\): \((H + I) s = -g\), so \(s_1 = -2\) and \(2s_2 + s_2 = 0\), giving \(s_2 = 0\).

**Step 3.** The regularised step is \(s = (-2, 0)\), a descent direction because \(g^\top s = -4 < 0\).

**Answer.** With \(\delta = 1\) the step exists and decreases the objective.

**Check.** Along \(s\), \(f(x + \alpha s) = \tfrac12(1 - 2\alpha)^2 + 1\), which decreases for \(\alpha \in (0,1)\) as required.

## Derivation

The regularised Newton step solves \((H + \delta I)s = -g\) instead of \(H s = -g\). For \(\delta\) large enough the matrix is positive definite, so \(s\) is a descent direction: \(g^\top s = -g^\top (H + \delta I)^{-1} g < 0\). The Levenberg-Marquardt method chooses \(\delta\) adaptively, increasing it when a step fails to reduce the objective and decreasing it when a step succeeds, which interpolates between Newton's method and gradient descent. The regularisation also bounds the step length, since \(\|s\| \le \|g\|/\delta\), which is what makes the method reliable far from a solution.

### Common mistake

Shrinking \(\delta\) unconditionally as the iteration proceeds. A step that reduces the objective justifies a smaller \(\delta\), but a failed step must raise it; a monotone schedule ignores the information the trial step provides.
