# Stepping through an interval

## How many steps fit

A numerical method steps across an interval in fixed increments, so the number of steps is the width of the interval divided by the step size. The count is arithmetic and needs no knowledge of the equation.

The step size is usually chosen to divide the interval, which makes the count whole and the last step land exactly on the far end.

## Why the step size divides the interval

A step size that does not divide the interval leaves a partial step, and the method then either overshoots or stops short. Choosing the step to suit the interval avoids the question entirely.

That is why numerical work starts by fixing the interval and then choosing a step size from a list of divisors.

## The cost of a smaller step

Halving the step size doubles the number of steps, and each step costs an evaluation of the equation. So the accuracy of the estimate is bought at a cost that grows in proportion to the number of steps, and the method's error shrinks in proportion to the step for Euler's method.

That trade is why a method with a smaller error per step is worth the extra arithmetic, and why the count matters before the estimate does.

## Theorem (step-size control law)

If a method of order $p$ produces a local error estimate satisfying $\mathrm{err}=Ch^{p+1}$, then to hit a tolerance $\mathrm{tol}$ the step should be updated as
$$h_{\text{new}}=h\Bigl(\frac{\mathrm{tol}}{\mathrm{err}}\Bigr)^{1/(p+1)},$$
with safety factors and limits to avoid oscillation.

## Proof

The model $\mathrm{err}=Ch^{p+1}$ is exact in the asymptotic regime. Requiring $C h_{\text{new}}^{p+1}=\mathrm{tol}$ and dividing by $\mathrm{err}=Ch^{p+1}$ gives $(h_{\text{new}}/h)^{p+1}=\mathrm{tol}/\mathrm{err}$, and taking the $(p+1)$-th root yields the law. The exponent is $p+1$ rather than $p$ because the estimate is a local, per-step quantity.

## Worked example

Take $p=4$, $h=0.1$, $\mathrm{err}=10\,\mathrm{tol}$.

**Step 1.** $\mathrm{tol}/\mathrm{err}=0.1$.

**Step 2.** $0.1^{1/5}=10^{-0.2}=0.631$.

**Step 3.** So $h_{\text{new}}=0.0631$, and with a safety factor of $0.9$ about $0.057$.

**Answer.** The step shrinks to roughly $0.057$ to bring the error within tolerance.

**Check.** At the new step the predicted error is $10\,\mathrm{tol}\cdot(0.631)^{5}=10\cdot0.1=1.0\,\mathrm{tol}$, as designed.

### Common mistake

Using the exponent $1/p$. With $p=4$ that gives $0.316$ instead of $0.631$, cutting the step three times harder than necessary and wasting work.
