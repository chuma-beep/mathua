# Variance reduction

Variance-reduced methods keep a snapshot gradient and correct it with a cheap per-sample gradient. The correction removes most of the noise.

## The estimator

The corrected gradient is the snapshot plus the difference between the current and snapshot per-sample gradients. Its expectation is the full gradient at the current point.

## The cost

One expensive snapshot pass is amortised over many cheap steps. The variance falls as the snapshot ages.

## A simple form

One common method recomputes the snapshot every epoch. The step can then be constant, which removes the shrinking-step requirement.

To check your understanding, form the corrected gradient, amortise a snapshot and use a constant step.

Variance reduction makes constant-step stochastic methods behave like full-gradient descent near the solution.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Apply the SVRG estimator to \(f_i(w)=\tfrac12(w-x_i)^2\) with \(x=(1,5)\) at \(w=2\), snapshot \(\tilde w=1\).

**Step 1. Snapshot gradient.** \(\nabla f(1)=\tfrac12(0)+\tfrac12(2(1-5))=-4\).

**Step 2. Pick sample 1.** Its gradient at \(w=2\) is \(2\), and at \(\tilde w=1\) it is \(0\).

**Step 3. Correct.** The estimator is \(2-0+(-4)=-2\).

**Step 4. Compare.** The true gradient at \(w=2\) is \(\tfrac12(2)+\tfrac12(2(-3))=-2\).

**Answer.** The estimator matched the full gradient exactly at this point, because the correction removes the snapshot bias.

**Check.** At \(w=\tilde w\) every correction cancels and the estimator reduces to the snapshot gradient, so the variance vanishes at the snapshot, which is the property plain SGD lacks.

## Theorem

The SVRG estimator is unbiased for the full gradient at any \(w\) and its variance vanishes as \(w\to\tilde w\). With a snapshot every epoch and step \(O(1/L)\), the method converges linearly for strongly convex objectives at the cost of a few gradient evaluations per step.

### Common mistake

Refreshing the snapshot every step. That turns the method into ordinary stochastic gradient descent and loses the variance reduction entirely.
