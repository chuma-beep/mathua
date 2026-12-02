# Adam

Adam combines momentum with a per-coordinate second-moment estimate and bias correction.

## The two averages

The first moment averages gradients and the second averages their squares. Both use exponential weights, so recent values dominate.

## Bias correction

Both averages start at zero, which biases them low. Dividing by one minus the decay raised to the step count removes the bias in the first steps.

## The update

The step is the base step times the corrected first moment divided by the square root of the corrected second moment. The ratio is free of the gradient scale.

To check your understanding, update a moment, compute the correction and form the ratio.

Adam is momentum with a normaliser, and the normaliser is what lets one step size work across coordinates.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Run one Adam step with constant gradient \(0.5\), rate \(0.1\), \(\beta_1=0.9\), \(\beta_2=0.999\), starting from zero moments.

**Step 1. Moments.** \(m=0.9(0)+0.1(0.5)=0.05\) and \(v=0.999(0)+0.001(0.25)=0.00025\).

**Step 2. Bias correction.** \(\hat m=0.05/(1-0.9)=0.5\) and \(\hat v=0.00025/(1-0.999)=0.25\).

**Step 3. Step.** \(0.1\cdot0.5/(\sqrt{0.25}+10^{-8})\approx0.1\).

**Answer.** A constant gradient produces a step of about the learning rate, independent of the gradient's size.

**Check.** With a gradient of \(5\), the same computation gives \(\hat m=5\), \(\hat v=25\) and a step of about \(0.1\), so the scale cancels.

## Derivation

The first moment estimates a smoothed gradient and the second estimates its squared scale. Dividing one by the root of the other makes the update scale invariant, and the two bias corrections compensate for both averages starting at zero.

### Common mistake

Omitting the bias correction on the second moment. The denominator then starts far too small and the first steps are enormous.
