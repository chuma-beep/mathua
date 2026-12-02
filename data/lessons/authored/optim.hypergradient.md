# Hyperparameter gradients

A hypergradient differentiates a validation loss with respect to a regularisation strength or another hyperparameter. The derivative exists even though the hyperparameter never appears in the inner gradient directly.

## The stationarity route

At the inner optimum the gradient of the training loss vanishes. Differentiating that identity with respect to the hyperparameter gives a linear system for the derivative of the weights, and the chain rule then gives the hypergradient.

## The cost

The linear system is the Hessian of the training loss, so one hypergradient needs one Hessian-vector product solve. Conjugate gradient handles the solve without forming the Hessian.

## Why it beats grid search

A hypergradient gives a direction, so the search follows the validation surface instead of sampling it. That matters when each inner training run is expensive and the hyperparameter count is large.

To check your understanding, differentiate the stationarity identity, form a Hessian-vector product and follow the validation surface.

Hypergradients replace a grid over expensive retrainings with a derivative that reuses the inner solution.

## Worked example

Inner problem: \(w(\lambda) = \arg\min_w\ \tfrac12(w-1)^2 + \lambda w^2\). Outer objective: \(F(\lambda) = \tfrac12(w(\lambda) - 2)^2\). Evaluate the hypergradient at \(\lambda = 1\).

**Step 1.** Inner stationarity: \((w - 1) + 2\lambda w = 0\), so \(w = \dfrac{1}{1 + 2\lambda}\).

**Step 2.** At \(\lambda = 1\), \(w = 1/3\).

**Step 3.** Differentiate: \(\dfrac{dw}{d\lambda} = -\dfrac{2}{(1+2\lambda)^2} = -\dfrac{2}{9}\).

**Step 4.** Outer gradient: \(\dfrac{dF}{d\lambda} = (w - 2)\dfrac{dw}{d\lambda} = \left(-\tfrac53\right)\left(-\tfrac29\right) = \dfrac{10}{27} \approx 0.370\).

**Answer.** The hypergradient is \(0.370 > 0\), so decreasing \(\lambda\) lowers the validation loss.

**Check.** At \(\lambda = 0.5\), \(w = 0.5\) and \(F = \tfrac12(1.5)^2 = 1.125\), against \(F = \tfrac12(1.667)^2 = 1.389\) at \(\lambda = 1\), so the decrease is confirmed.

## Derivation

The hypergradient differentiates the outer objective through the inner solution. With the inner first-order condition \(\nabla_w f(w,\lambda) = 0\), the implicit function theorem gives
\[
\frac{dw}{d\lambda} = -\left(\nabla^2_{ww} f\right)^{-1}\nabla^2_{w\lambda} f ,
\]
so
\[
\frac{dF}{d\lambda} = \nabla_\lambda F - \left(\nabla^2_{w\lambda} f\right)^\top \left(\nabla^2_{ww} f\right)^{-1}\nabla_w F .
\]
The cost is one linear solve with the inner Hessian, or one Hessian-vector product when the inverse is applied implicitly. This is the same structure as implicit differentiation of a layer, with the hyperparameter playing the role of the input.

### Common mistake

Ignoring the term \(\partial w/\partial\lambda\) and using only the explicit derivative. That is correct only when the inner problem is constrained so that \(w\) cannot move, which is never the case for an unconstrained inner objective.
