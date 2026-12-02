# Influence functions

An influence function estimates how a fitted model would change if one training point were reweighted. It uses the inverse Hessian of the empirical loss to turn a small data perturbation into a parameter perturbation.

## The estimate

The change in parameters is approximately the negative inverse Hessian applied to the gradient of the perturbed point. The Hessian is evaluated at the fitted parameters and the gradient at the point being removed.

## The linear solve

The inverse Hessian is never formed. A conjugate gradient solve computes the product needed for one influence value, and the same factorisation serves many points.

## The caveats

The estimate assumes the loss is twice differentiable and the perturbation is small. It is unreliable for nonconvex models, for points that change the active set and for heavily regularised fits.

To check your understanding, perturb one point, use conjugate gradient and require differentiability.

An influence function is a first-order answer to a counterfactual question about the training set, and its reliability is bounded by the local quadratic model.

## Worked example

Fit \(\theta\) by minimising \(\sum_i (\theta - a_i)^2\) over two points \(a = (1,3)\), then measure the influence of upweighting a new point \(z = 5\) by \(\varepsilon\).

**Step 1.** The fitted value is the mean, \(\theta = 2\). The Hessian of the total loss is \(2n = 4\).

**Step 2.** The gradient of the new point's loss at \(\theta = 2\) is \(2(2 - 5) = -6\).

**Step 3.** The influence is \(-H^{-1} \cdot (-6) = \dfrac{6}{4} = 1.5\): adding the point moves the estimate by \(1.5\varepsilon\).

**Step 4.** The exact refit is \(\theta(\varepsilon) = \dfrac{1 + 3 + 5\varepsilon}{2 + \varepsilon}\), whose derivative at zero is \(\dfrac{5 \cdot 2 - 4}{4} = 1.5\).

**Answer.** The influence is \(1.5\), matching the exact derivative.

**Check.** With \(\varepsilon = 0.1\), the exact estimate is \(\dfrac{4.5}{2.1} \approx 2.143\), a change of \(0.143\), and \(1.5 \times 0.1 = 0.15\) is a close approximation.

## Derivation

Let \(\theta^\star\) minimise the empirical loss and consider adding weight \(\varepsilon\) to one example. The perturbed optimum satisfies \(\nabla L(\theta_\varepsilon) + \varepsilon \nabla \ell(z,\theta_\varepsilon) = 0\). Differentiating with respect to \(\varepsilon\) at zero gives
\[
\frac{d\theta}{d\varepsilon} = -H^{-1}\nabla \ell(z,\theta^\star),
\]
with \(H = \nabla^2 L(\theta^\star)\). This influence function measures how much one observation moves the fit, and it is the basis of leave-one-out approximations, data attribution and robustness checks. When \(H\) is singular, as in an over-parameterised model, the inverse is replaced by a pseudo-inverse and the interpretation becomes weaker.

### Common mistake

Using the gradient instead of the inverse-Hessian-scaled gradient. A point with a large gradient may have little influence if the loss is very curved in that direction; the curvature is what converts a gradient into a parameter change.
