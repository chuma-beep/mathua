# Sharpness-aware minimization

Sharpness-aware minimisation looks for a point whose loss stays low in a small neighbourhood, not just at the point itself. The objective is a maximum over a perturbation, so the method is a minimax problem with an inner ascent step.

## The inner ascent

The method computes the gradient, moves to the point that maximises the loss within a ball, and evaluates the gradient there. The perturbation size is the radius of the ball and is usually small.

## The outer step

The update uses the gradient at the perturbed point with a normal step size. The perturbed point is discarded, so the method pays one extra gradient per step.

## Why sharpness matters

A flat minimum tolerates a shift between training and deployment distributions. Empirical results show better generalisation, though part of the effect may come from the implicit regularisation of the perturbed step.

To check your understanding, compute the gradient, use the perturbed gradient and prefer a flat minimum.

Sharpness-aware minimisation is a minimax method whose adversary is a small ball around the parameters.

## Worked example

Minimise \(L(\theta) = \theta^2\) with sharpness-aware minimisation, perturbation radius \(\rho = 0.1\) and learning rate \(\eta = 0.1\), starting at \(\theta = 1\).

**Step 1.** The gradient is \(L'(\theta) = 2\theta = 2\), with norm \(2\).

**Step 2.** The ascent step is \(\varepsilon = \rho \dfrac{g}{\|g\|} = 0.1\), so the perturbed point is \(\theta + \varepsilon = 1.1\).

**Step 3.** The gradient at the perturbed point is \(2.2\).

**Step 4.** The update is \(\theta \leftarrow 1 - 0.1 \times 2.2 = 0.78\), compared with \(0.8\) for plain gradient descent.

**Answer.** SAM takes a slightly larger step because it evaluates the gradient where the loss is worse.

**Check.** The loss at \(0.78\) is \(0.608\), below the \(0.64\) reached by plain descent at \(0.8\).

## Derivation

SAM minimises the perturbed loss
\[
\min_\theta\ \max_{\|\varepsilon\| \le \rho} L(\theta + \varepsilon) .
\]
The inner maximisation is approximated by one ascent step from \(\theta\), and the outer gradient is evaluated at the perturbed point. The method therefore seeks parameters whose entire neighbourhood has low loss, not just the point itself, which correlates with flatter minima and better generalisation. The inner step costs one extra forward and backward pass, and the radius \(\rho\) controls how much flatness matters relative to the loss value.

### Common mistake

Applying the perturbation to the parameters permanently. The ascent step is a probe: the update is computed at the perturbed point but applied to the original parameters.
