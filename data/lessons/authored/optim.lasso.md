# The lasso

The lasso uses an absolute-value penalty instead of a quadratic one. The penalty drives some coefficients exactly to zero.

## The objective

The objective is the squared residual plus a positive multiple of the sum of absolute coefficients. The absolute value is not differentiable at zero, which is where sparsity comes from.

## Sparsity

The solution sets coefficients to zero when the data does not justify them. The number of nonzero coefficients is not fixed in advance, so the method selects variables.

## A closed form

In one dimension the solution is a soft threshold of the unpenalised estimate. Values inside the threshold become zero.

To check your understanding, evaluate the penalty, count nonzeros and apply a soft threshold.

The lasso is least squares with a penalty that can afford to discard variables.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Solve \(\min\tfrac12(\theta-3)^2+|\theta|\).

**Step 1. Try a positive solution.** For \(\theta>0\) the derivative is \(\theta-3+1\), which vanishes at \(\theta=2\).

**Step 2. Check the sign.** The solution is positive, consistent with the assumption.

**Step 3. Compare with a small value.** For \(y=0.5\) the same computation gives \(\theta=0.5-1=-0.5\), which contradicts the positive assumption; the correct answer is \(\theta=0\).

**Answer.** The lasso solution is the soft threshold \(\mathrm{soft}(y,\lambda)\): \(2\) for \(y=3\) and \(0\) for \(y=0.5\).

**Check.** At \(\theta=2\) the objective is \(0.5+2=2.5\), and at \(\theta=3\) it is \(3\), so the thresholded point is indeed lower.

## Derivation

The subgradient condition is \(\theta-y+\lambda\,\mathrm{sign}(\theta)=0\) for nonzero \(\theta\), and \(|\theta-y|\le\lambda\) at zero. Solving gives \(\theta=\mathrm{sign}(y)\max(|y|-\lambda,0)\), which explains both the shrink and the exact zero.

### Common mistake

Rounding a small coefficient to zero by hand after a ridge fit. The lasso produces exact zeros by construction, and post-hoc rounding changes the solution to a different problem.
