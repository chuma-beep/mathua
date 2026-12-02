# Learning-rate decay

A constant step settles at a noise floor. Decaying the step over time lowers that floor at the cost of slower progress later in training.

## Step decay

The rate is multiplied by a factor at fixed milestones. It is simple to schedule and easy to reason about, but the drops are abrupt and the milestones are chosen in advance.

## Polynomial decay

The rate follows a power law in the step count, often with an exponent between one half and one. It gives a smooth curve and matches the rates used in convergence proofs.

## Exponential decay

The rate falls by a constant factor each epoch. It reaches a target accuracy quickly and then stalls, which is why it is often paired with a floor or a warm restart.

To check your understanding, pick milestones, choose an exponent and decay each epoch.

The schedule encodes a belief about how the noise and the curvature change as the iterate approaches the solution, and the proof and the practice should agree on that belief.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compare a constant rate \(0.1\) and a decay \(0.1/\sqrt{1+k}\) on a noisy quadratic.

**Step 1. Constant.** The error settles in a ball of radius proportional to \(0.1\).

**Step 2. Decay at \(k=100\).** The rate is \(0.1/10=0.01\), so the ball is ten times smaller.

**Step 3. Decay at \(k=10^4\).** The rate is \(0.001\), and the approach is slower but the floor is lower still.

**Answer.** The decay trades speed for final accuracy, and the square-root form is a common compromise.

**Check.** The conditions hold: the sum of \(1/\sqrt{k}\) diverges and the sum of \(1/k\) converges, so convergence is guaranteed but slow.

## Theorem

A rate decaying as \(k^{-\alpha}\) with \(\alpha\in(0,1]\) satisfies the Robbins-Monro conditions. The resulting error is \(O(k^{-\alpha})\) in the strongly convex case, and the constant depends on the variance.

### Common mistake

Decaying to a rate so small that progress stops. A decay with a floor, or a cosine schedule, is used when the budget is finite and a target accuracy is known.
