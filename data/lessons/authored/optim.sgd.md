# Stochastic gradient steps

Stochastic gradient descent replaces the full gradient with an unbiased estimate from one sample or a small batch. The step is noisy but cheap.

## The update

The new point is the old point minus the step times the sampled gradient. The sampled gradient has the true gradient as its expectation, so the noise averages out along the trajectory.

## Step sizes

A fixed step converges to a neighbourhood whose radius scales with the step and the noise. A diminishing step shrinks that radius toward zero.

## What is guaranteed

With a diminishing step and bounded variance the average iterate approaches a stationary point. Convexity strengthens the rate but is not needed for stationarity.

To check your understanding, apply one sampled step, evaluate a schedule and state the stationarity target.

Stochastic descent buys cheap steps with noise, and the step schedule decides how much noise remains.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(f(w)=\tfrac12(w-3)^2\) with stochastic gradients from samples \(x\in\{2,5\}\), step \(0.1\), starting at \(w=0\).

**Step 1. First sample \(x=2\).** The sample gradient is \(w-x=-2\), so \(w=0-0.1(-2)=0.2\).

**Step 2. Second sample \(x=5\).** The gradient is \(0.2-5=-4.8\), so \(w=0.2+0.48=0.68\).

**Step 3. Compare with the full gradient.** The true gradient at \(w=0\) is \(-3\), which would give \(w=0.3\). The stochastic steps are noisy and unbiased, not wrong.

**Answer.** The iterates wander around \(3\) rather than settling exactly on it.

**Check.** Averaging the two sample gradients gives \((-2-4.8)/2=-3.4\), close to the full gradient \(2(0.2-3)=-5.6\) only in expectation, which is the point.

## Theorem

Stochastic gradients are unbiased when the samples are uniform. With step \(\eta_k\) and bounded variance, iterates converge when \(\sum\eta_k=\infty\) and \(\sum\eta_k^2<\infty\), and the expected squared distance to the optimum is \(O(1/\sqrt{k})\) with a \(1/\sqrt{k}\) step.

### Common mistake

Using a constant step and expecting the iterate to converge to a point. A constant step leaves a noise floor of size proportional to the step and the variance, and only an averaged or decaying step removes it.
