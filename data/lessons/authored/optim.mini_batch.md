# Mini-batch gradients

A mini-batch average reduces gradient variance by the batch size while multiplying the cost by the same factor.

## The average

The batch gradient is the mean of the per-sample gradients. Its expectation is unchanged and its variance falls as one over the batch size.

## The cost

One batch step costs the batch size times one sample step. The trade is variance against arithmetic, and the best batch size depends on the hardware.

## Choosing a batch

Beyond a point, doubling the batch no longer halves the wall-clock time because the computation stops being the bottleneck. That point is the practical limit.

To check your understanding, average two gradients, count the arithmetic and measure the speedup.

A mini-batch is variance reduction paid for with arithmetic.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compare a single-sample step with a four-sample mini-batch at the same point.

**Step 1. Single sample.** A gradient of \(6\) produces a step of \(0.6\) at rate \(0.1\).

**Step 2. Four-sample batch.** Sample gradients \(2, 10, 4, 8\) average to \(6\), so the mean step is unchanged at \(0.6\).

**Step 3. Compare variability.** The sample standard deviation is about \(3.4\), so the batch average has standard deviation about \(1.7\), halving the noise.

**Answer.** The batch keeps the same expected direction and halves the standard deviation for four times the per-step cost.

**Check.** With gradients \(0,0,12,12\) the average is still \(6\) but the single-sample steps swing between \(0\) and \(1.2\), which is the variance the batch removes.

## Derivation

For independent samples the average of \(b\) gradients has variance \(\sigma^2/b\). The signal is fixed, so the signal-to-noise ratio grows like \(\sqrt b\), which is why doubling the batch buys only a factor \(\sqrt2\) in noise and why very large batches stop helping.

### Common mistake

Assuming a larger batch always speeds training. Beyond a point the per-sample gradient information saturates and the extra cost buys almost no variance reduction.
