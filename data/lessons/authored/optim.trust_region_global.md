# Global convergence of trust region

A trust-region method is globally convergent because every accepted step lowers the objective or leaves the radius shrinking.

## The ratio test

The ratio compares the actual decrease with the decrease predicted by the model. A ratio near one accepts the step and a ratio near zero rejects it.

## The radius

An accepted step can grow the radius and a rejected step shrinks it. The radius therefore tracks the region where the model is trustworthy.

## Global convergence

If the gradient did not vanish the model would predict a decrease and a small enough radius would realise it. That contradiction forces the gradient to zero in the limit.

To check your understanding, compute the ratio, shrink the radius and argue by contradiction.

Trust region is a local model with a leash, and the leash is what makes it globally safe.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Trace the global decrease argument on the quadratic \(f(x)=(x-1)^2\) with radius \(0.5\) from \(x=0\).

**Step 1. Model.** \(m(p)=1-2p+p^2\) with the step \(p=0.5\).

**Step 2. Ratio.** Actual decrease \(f(0)-f(0.5)=1-0.25=0.75\), predicted \(m(0)-m(0.5)=1-0.25=0.75\), so \(\rho=1\).

**Step 3. Consequence.** The step is accepted and the radius grows, and the decrease is exactly as predicted each time.

**Answer.** The iterate reaches \(x=1\) and the decrease sums to the initial objective gap, so progress cannot stall.

**Check.** At the optimum the gradient is zero and the model predicts no decrease, so the method stops with the same argument.

## Theorem

When a step is accepted, the actual decrease is at least a fixed fraction of the predicted decrease, and the predicted decrease is at least a fixed fraction of \(\|g\|\min(\Delta,\|g\|/\|H\|)\). Summing over iterations bounds the total steps and forces \(\|g\|\to0\).

### Common mistake

Believing global convergence means convergence to the global optimum. It means convergence to a stationary point from any start, which is a different claim.
