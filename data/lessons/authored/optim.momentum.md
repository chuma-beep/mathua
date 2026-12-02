# Momentum

Momentum accumulates past steps in a velocity, which damps oscillation across a narrow valley and accelerates along it.

## The recursion

The velocity is the decay factor times the old velocity minus the step times the gradient, and the point moves by the velocity. The decay factor sets how long memory lasts.

## The effective step

Along a consistent direction the velocity settles at the step times the gradient divided by one minus the decay. A decay near one multiplies the step by a large factor.

## Oscillation

Across a direction where the gradient alternates, the accumulated terms cancel. That cancellation is why momentum tolerates larger steps.

To check your understanding, update the velocity, compute the steady factor and cancel alternating terms.

Momentum is an exponential average of gradients, used as the step direction.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Run two steps of heavy-ball on \(f(x)=x^2\) from \(x_0=1\) with rate \(0.1\) and momentum \(0.9\), starting with zero velocity.

**Step 1. First step.** The gradient is \(2\), so \(v=0.2\) and \(x=0.8\).

**Step 2. Second step.** The gradient is \(1.6\), so \(v=0.9(0.2)+0.1(1.6)=0.34\) and \(x=0.46\).

**Answer.** The iterates fall faster than plain gradient descent, which gives \(0.8\) then \(0.64\).

**Check.** The momentum term accumulates \(0.18\) of the previous velocity, which is why the second step is larger than the current gradient alone would produce.

## Derivation

Unrolling \(v_k=\beta v_{k-1}-\eta g_k\) gives \(v_k=-\eta\sum_{j}\beta^{k-j}g_j\). Momentum is therefore an exponentially weighted average of past gradients: consistent directions add up, and directions that alternate in sign cancel, which damps oscillation along a narrow valley.

### Common mistake

Turning momentum on and forgetting the effective step. The velocity amplifies the step by about \(1/(1-\beta)\), so a rate that was stable without momentum can diverge with it.
