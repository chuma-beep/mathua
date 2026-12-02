# The Huber loss

The Huber loss is quadratic near zero and linear in the tails. It keeps the smoothness of least squares while bounding the influence of an outlier.

## Quadratic near zero

Inside the threshold the loss is half the squared residual. Small errors are treated exactly as least squares treats them.

## Linear in the tail

Outside the threshold the loss grows linearly and its derivative is constant. One large residual can no longer dominate the gradient.

## The transition point

The threshold is where the two pieces meet with the same value and the same slope. Differentiability at that point is what makes the loss easy to optimise.

To check your understanding, compute the residual, check the residual size and set the threshold.

The loss is convex and twice differentiable except at the threshold, where the second derivative jumps. The jump is harmless for gradient methods.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

The Huber loss with threshold \(\delta = 1\) on residuals \(r = 0.5\) and \(r = 2\).

**Step 1.** For \(|r| \le \delta\) the loss is quadratic: \(H(0.5) = \tfrac12 (0.5)^2 = 0.125\).

**Step 2.** For \(|r| > \delta\) the loss is linear with a quadratic cap: \(H(2) = \delta(|r| - \tfrac{\delta}{2}) = 1 \cdot (2 - 0.5) = 1.5\).

**Step 3.** The squared loss would give \(2\) at \(r = 2\), so Huber pays \(0.5\) less, while both agree at \(r = 0.5\).

**Step 4.** The derivative at \(r = 2\) is \(\delta = 1\), not \(2\) as the squared loss would give: one outlier contributes a bounded gradient.

**Answer.** \(H(0.5) = 0.125\), \(H(2) = 1.5\), with the transition at \(|r| = 1\).

**Check.** Both pieces and their derivatives agree at \(r = 1\): the quadratic gives \(0.5\) and slope \(1\), the linear piece gives \(1(1 - 0.5) = 0.5\) and slope \(1\).

## Derivation

The Huber loss is the infimal convolution of the squared loss with the \(1\)-norm ball of radius \(\delta\):
\[
H_\delta(r) = \min_{|s| \le \delta}\ \tfrac12 (r - s)^2 + \delta|s| .
\]
The inner minimisation clips the residual: for \(|r| \le \delta\) it takes \(s = 0\), for \(|r| > \delta\) it takes \(s = r - \delta\,\operatorname{sign}(r)\), which reproduces the two pieces. It is convex, continuously differentiable, and its derivative \(\operatorname{clip}(r, -\delta, \delta)\) is bounded by \(\delta\). Bounded gradient influence is what makes it robust: an outlier cannot dominate the fit, but small residuals are still fitted quadratically, so the estimator keeps the efficiency of least squares on clean data.

### Common mistake

Treating Huber as a hard cap on the loss. The loss keeps growing linearly without bound; what is capped is the derivative, which is the quantity that actually controls how much one observation can move the parameters.
