# Gradient penalties

A gradient penalty adds the norm of a gradient to the objective. The penalty discourages a steep or unstable response and can enforce a constraint on the derivative without a hard projection.

## The two uses

In generative models the penalty keeps the discriminator smooth so its gradient carries signal. In constrained optimisation the penalty is a soft way to enforce a Lipschitz condition on a learned map.

## The discretisation

The gradient norm is evaluated at sampled points, often interpolated between real and generated data. The penalty is therefore a Monte Carlo estimate and has its own variance.

## The weight

The penalty weight trades constraint satisfaction against the original objective. Too small a weight leaves the constraint violated, and too large a weight flattens the model.

To check your understanding, smooth a discriminator, sample points and trade constraint against objective.

A gradient penalty is a soft Lipschitz constraint, and its weight is the only lever between fidelity and smoothness.

## Worked example

A critic \(D(x) = 2x\) on a one-dimensional input, gradient penalty coefficient \(\lambda = 10\), evaluated at the interpolate \(\hat x = 0.5\).

**Step 1.** The gradient is \(D'(\hat x) = 2\) everywhere.

**Step 2.** The penalty term is \(\lambda (D'(\hat x) - 1)^2 = 10\,(2-1)^2 = 10\).

**Step 3.** A critic with slope \(1\) would incur zero penalty, and one with slope \(0.5\) would incur \(10 \cdot 0.25 = 2.5\).

**Answer.** The penalty is \(10\), pushing the critic's slope toward \(1\).

**Check.** Adding the penalty to a critic loss \(L\) gives \(L + 10\); the gradient of the penalty with respect to the critic's linear coefficient \(c\) is \(20(c-1)\), which vanishes at \(c = 1\).

## Derivation

The Wasserstein GAN objective is a supremum over \(1\)-Lipschitz critics, and enforcing the Lipschitz constraint by weight clipping distorts the critic. The gradient penalty replaces the constraint with a soft one: penalise the deviation of the gradient norm from one at points interpolated between real and generated samples,
\[
\lambda\, \mathbb{E}_{\hat x}\left[(\|\nabla_{\hat x} D(\hat x)\|_2 - 1)^2\right].
\]
Because the constraint only needs to bind where the critic is steepest, sampling along the interpolation paths targets the relevant region. The penalty is differentiable and needs one extra backward pass through the critic's gradient, which is why it is more expensive than clipping but far more stable.

### Common mistake

Applying the penalty at the real and generated samples only. The interpolates are where the critic transitions between them, and a critic that satisfies the constraint at the endpoints can still have a large gradient between them.
