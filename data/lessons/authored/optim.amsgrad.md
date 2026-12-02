# AMSGrad and long-term memory

Adam's second moment is a decaying average, so a single small gradient can shrink the denominator and produce a large step. AMSGrad keeps the maximum of the second moment instead.

## The maximum

The denominator uses the largest decayed second moment seen so far. It therefore never decreases, which prevents the step from growing after a quiet period.

## The consequence

Steps become non-increasing for a fixed gradient magnitude. Convergence analyses that fail for Adam in some settings hold for the maximum form, at the cost of a slower response to genuinely easier regions.

## When it matters

The difference is largest in adversarial or sparse settings where the gradient scale changes sharply. In smooth, well-scaled problems the two methods behave almost identically.

To check your understanding, keep the largest second moment, make steps non-increasing and expect sparse settings.

AMSGrad is a reminder that a decaying average can hide the largest scale a coordinate has seen, and that the choice of memory shape is part of the method.

## Worked example

Compare Adam and AMSGrad on a gradient sequence that spikes once and then vanishes.

**Step 1. Spike.** A gradient of \(10\) makes the second moment large, and Adam's step on that gradient is bounded near the rate.

**Step 2. After the spike.** The gradients fall to \(0.01\) and the second moment decays quickly, so Adam's step on the tiny gradient becomes large again.

**Step 3. AMSGrad.** The second moment keeps its maximum, \(100\), so the step stays small and the parameters stop moving.

**Answer.** AMSGrad is more conservative and does not regain a large step after a spike.

**Check.** On a stationary gradient the two methods agree, because the maximum equals the current average.

## Theorem

The maximum of past second moments is monotone, which gives AMSGrad a non-increasing effective rate and restores the convergence proof for Adam under mild conditions. The cost is a slower response when the true gradient scale really does fall.

### Common mistake

Believing AMSGrad always trains better. It fixes a worst-case behaviour and can slow a genuine change of regime.
