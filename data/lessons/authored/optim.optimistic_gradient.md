# Optimistic gradient

Optimistic gradient predicts the next gradient and uses the prediction in the current step. It keeps the last gradient, adds it with a negative sign to the current one and thus approximates the extragradient correction with one evaluation per step.

## The extrapolation

The update direction is twice the current gradient minus the previous gradient. When the gradient changes slowly the extrapolation is close to the trial-point gradient, and the two-step recurrence damps oscillation.

## Convergence conditions

The method converges for monotone operators under a step bound, like extragradient, and it keeps a single gradient in memory. The guarantee is asymptotic for the last iterate and in the average for general monotone problems.

## Where it is used

Generative adversarial training and primal-dual imaging are the common settings, because both are saddle problems with cheap gradients and a strong oscillation.

To check your understanding, double the current gradient, assume monotonicity and name adversarial training.

Optimistic gradient is the cheap relative of extragradient: one gradient per step, one extra vector in memory and the same rotational damping.

## Worked example

Same bilinear problem \(\min_x \max_y xy\) with \(\eta = 0.5\), from \((1,1)\), using the optimistic update \(z^{k+1} = z^k - \eta F(z^{k-1})\) with the previous gradient.

**Step 1.** Take the initial gradient \(F(z^0) = (1, -1)\) as the "previous" one.

**Step 2.** Update: \(z^1 = (1,1) - 0.5(1,-1) = (0.5, 1.5)\).

**Step 3.** Now \(F(z^1) = (1.5, -0.5)\), so \(z^2 = (0.5,1.5) - 0.5(1.5,-0.5) = (-0.25, 1.75)\).

**Step 4.** Next, \(F(z^2) = (1.75, 0.25)\), giving \(z^3 = (-0.25,1.75) - 0.5(1.75,0.25) = (-1.125, 1.625)\).

**Answer.** The step uses one operator evaluation per iteration and the extrapolated point is never formed. The orbit still converges for a monotone operator with a suitable step, though more slowly than extragradient here.

**Check.** For a quadratic with a constant operator, optimistic gradient and extragradient coincide up to a shift; the difference appears when the operator varies, and then the single evaluation saves half the work per step.

## Derivation

The optimistic method substitutes the last observed gradient for the current one:
\[
z^{k+1} = z^k - \eta F(z^{k-1}),
\]
which can be written as a two-step recursion or as a single step on an augmented state \((z^k, z^{k-1})\). It is the discrete analogue of the continuous-time dynamics \(\dot z = -F(z) + \eta \dot F(z)\), whose extra term damps rotation. For a monotone Lipschitz \(F\) the method converges for \(\eta\) below a constant times \(1/L\), and the last-iterate convergence rate for bilinear problems is \(O(1/k)\), matching extragradient at half the operator cost per step.

### Common mistake

Reusing a stale gradient indefinitely to save evaluations. The convergence proof requires the gradient to be one step old; an older one changes the recursion and the damping argument no longer applies.
