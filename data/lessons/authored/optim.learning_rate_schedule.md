# Step-size schedules

A step-size schedule fixes the step as a function of the iteration, by division, by a staircase or by a smooth curve.

## Polynomial decay

The step is the initial step divided by one plus the iteration raised to an exponent. The exponent sets how fast the step falls, and an exponent of one is the common default.

## Staircase decay

The step is multiplied by a factor at fixed milestones. Between milestones the step is constant, which makes the schedule easy to reason about.

## Warmup

A short increasing phase avoids large early steps when the estimates are poor. Warmup is common in large models and rare in small convex problems.

To check your understanding, evaluate a polynomial step, apply a milestone factor and ramp the step.

The schedule is part of the algorithm: the same update with different steps is a different method.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compare a constant step with \(\eta_k=0.1/(1+k/10)\) on a noisy quadratic.

**Step 1. Constant step.** The iterates settle in a ball of radius proportional to \(0.1\sigma^2/(2\mu)\).

**Step 2. Decaying step at \(k=10\).** The step is \(0.05\), halving the noise floor but doubling the time constant.

**Step 3. Decaying step at \(k=90\).** The step is \(0.01\), so the floor falls by a factor of ten and convergence slows proportionally.

**Answer.** The schedule trades convergence speed for a lower final error, and the trade is set by the decay rate.

**Check.** The condition \(\sum\eta_k=\infty\) must hold, and the plain \(1/k\) schedule satisfies both this and \(\sum\eta_k^2<\infty\).

## Theorem

Robbins-Monro conditions: convergence with probability one holds when the steps are positive, sum to infinity and have finite sum of squares. A constant step violates the second condition, which is why it converges only to a neighbourhood.

### Common mistake

Decaying the step before the iterate is close. A decay that starts too early leaves the model in the transient, so the final error reflects slow progress rather than noise.
