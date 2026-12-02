# The SAGA estimator

SVRG needs a full pass to refresh. SAGA stores one gradient per sample and refreshes a single entry at a time, so it never needs a full gradient after the start.

## The gradient table

The method keeps a table with one stored gradient per sample. A step draws a sample, reads its stored gradient, and replaces that entry with the freshly computed gradient. The estimator combines the new gradient, the old entry and the table average.

## The update

The corrected direction is the new sample gradient minus the old stored entry plus the running table average. The average is updated incrementally, so the cost of a step does not grow with the sample count.

## Memory and bias

The table costs one gradient vector per sample, which is the price of avoiding full passes. The estimator is unbiased at every step, and the stored entries converge to the local gradients as the iterate settles.

To check your understanding, store one gradient per sample, subtract the old entry and cost one vector per sample.

SAGA trades memory proportional to the sample count for a step cost that stays constant, which suits problems where a full gradient is the expensive operation.

## Worked example

Run SAGA on two samples with \(g_i(w)=w-x_i\), \(x=(1,5)\), table initialised at \(w_0=3\).

**Step 1. Table.** Both stored gradients are \(3-1=2\) and \(3-5=-2\).

**Step 2. Sample 1 at \(w=4\).** The new gradient is \(3\); the estimator is \(3-2+\tfrac12(2-2)=1\). The table now holds \(3\) and \(-2\).

**Step 3. Sample 2 at \(w=3\).** The new gradient is \(-2\); the estimator is \(-2-(-2)+\tfrac12(3-2)=0.5\).

**Answer.** The estimator uses one fresh gradient, one stale value and the table average, so no full pass is needed.

**Check.** When a sample repeats, its correction cancels and the estimator uses only the table average, which is the SVRG behaviour without an epoch.

## Theorem

SAGA converges linearly for strongly convex objectives with a step \(O(1/(L+\mu n))\), at the cost of one gradient per step plus memory linear in the number of samples. The stored table is a variance-reduction device, not a cache of the objective.

### Common mistake

Letting the table drift without updates. Every sampled index must overwrite its entry, or the estimator is biased by stale gradients.
