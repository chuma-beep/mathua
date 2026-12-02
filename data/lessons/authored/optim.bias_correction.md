# Bias correction in adaptive methods

Adaptive averages start at zero and are therefore biased towards zero early in training. Bias correction divides by one minus the decay raised to the step count.

## The size of the bias

After k steps a decayed average has weight one minus the decay to the k on the current sample. The missing weight is the bias, and it is largest in the first few steps.

## The correction

Dividing by one minus the decay to the k restores the scale of an average over the samples seen. Both the first and second moments are corrected in the same way.

## The effect on steps

Without correction the first steps are too small and the denominator is too small. Correcting both moments makes the early steps well scaled, which matters most when training is short.

To check your understanding, compute the missing weight, divide by one minus decay to k and avoid tiny early steps.

Bias correction is a small factor with a large effect on the first hundred steps, which is exactly where a badly scaled update can waste a run.

## Worked example

Compute the first Adam step on gradient \(1\) without and with bias correction.

**Step 1. Second moment.** \(v=0.001(1)=0.001\), so the root is \(0.0316\).

**Step 2. Without correction.** The step is \(0.1\cdot0.1/0.0316\approx0.316\), over three times the rate.

**Step 3. With correction.** \(\hat v=0.001/(1-0.999)=1\), so the step is \(0.1\cdot1/1=0.1\), exactly the rate.

**Answer.** Correction removes the start-up bias and makes the first step the size the learning rate promises.

**Check.** After many steps the correction factor tends to one and the two versions coincide.

## Derivation

An exponential average starting at zero equals \((1-\beta)\sum\beta^{k-1}g_k\), whose expectation is \((1-\beta^k)\) times the true moment. Dividing by that factor removes the bias, and the factor is known because it depends only on the decay and the step count.

### Common mistake

Applying the correction to a warm-started moment. The factor assumes a zero start, so a loaded state should not be re-corrected.
