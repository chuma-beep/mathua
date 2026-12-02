# Learning-rate warmup

Adaptive methods build their statistics from the first few gradients, which can be noisy. Warmup starts with a small rate and increases it so those statistics settle before full steps are taken.

## Linear warmup

The rate rises linearly from near zero to its target over a fixed number of steps. The ramp is short relative to training and prevents a large early step from a poorly scaled denominator.

## Why it helps

Early second moments are estimated from few samples and can be far too small, which produces large steps. Warmup keeps the product of rate and step moderate until the estimates improve.

## The cost

Warmup spends steps at a reduced rate. Too long a ramp wastes budget, and too short a ramp does not protect the statistics, so the length is usually a small fraction of the run.

To check your understanding, ramp from zero, settle early statistics and spend reduced steps.

Warmup is a safety measure for adaptive scaling rather than a convergence device, and it is most valuable when the initial gradients are large or sparse.

## Worked example

Warm up a rate from zero over the first thousand steps to \(0.001\).

**Step 1. Linear ramp.** The rate at step \(k\le1000\) is \(0.001k/1000\).

**Step 2. Early steps.** At step \(100\) the rate is \(0.0001\), so the second-moment estimate has time to settle before large steps are taken.

**Step 3. After warmup.** The full rate applies and the usual schedule takes over.

**Answer.** Warmup prevents the large, badly scaled first steps that an adaptive method otherwise takes.

**Check.** Without warmup the first step is bounded by the rate but the second-moment estimate is built from one gradient and can be far off.

## Derivation

The adaptive denominator is a noisy estimate early on, so its relative error is largest at the start. A ramp makes the early steps small in proportion to that error and lets the estimator converge before full-size steps are allowed.

### Common mistake

Warming up for a large fraction of training. The ramp then costs real progress, and a few hundred to a few thousand steps is the usual range.
