# The SAG estimator

SAG keeps the same table as SAGA but uses the table average as the direction, with one entry refreshed per step. It is the older and simpler member of the family.

## The averaging rule

Each step samples an index, replaces the stored gradient at that index, and uses the mean of the table as the direction. The mean changes by one term per step, so it is maintained with a running sum.

## Bias at the start

The table begins empty or at zero, so early averages are biased towards the initial values. A common remedy is a short full-gradient phase, after which the table holds real gradients for every sample.

## Convergence behaviour

The method converges for a decreasing step size under smoothness and strong convexity. With a constant step it reaches a neighbourhood whose radius depends on the step and the gradient spread.

To check your understanding, refresh one entry, expect a biased table and decrease the step.

SAG shows the central idea of the family: remember past sample gradients, reuse them, and let the average carry the signal while the noise averages out.

## Worked example

Use SAG on two samples with \(g_i(w)=w-x_i\), \(x=(1,5)\), table at \(w_0=3\).

**Step 1. Table.** The stored gradients are \(2\) and \(-2\), with average \(0\).

**Step 2. Sample 1 at \(w=2\).** The new gradient is \(1\), replacing \(2\), so the average becomes \(-0.5\).

**Step 3. Step.** With rate \(0.5\) the update is \(w=2+0.25=2.25\).

**Answer.** SAG uses the table average as the direction, so the variance falls as the table becomes accurate.

**Check.** At a point where all samples have the same gradient the table average equals the true gradient, so SAG and gradient descent coincide.

## Theorem

SAG converges for strongly convex objectives with a constant step, with a rate that is linear but with a worse constant than SAGA because its estimator is biased for a finite table. Storage is one gradient per sample.

### Common mistake

Comparing SAG and SAGA by their names. SAGA corrects the bias with the sampled index's fresh gradient; SAG does not, and the difference shows in the constants.
