# Smoothing a dual problem

A dual problem is often nonsmooth because a maximum over discrete alternatives creates a kink. Adding a strongly convex term smooths it into a differentiable problem.

## Why the dual is rough

The dual is a minimum over multipliers of a maximum over primal variables. Swapping the order leaves a maximum of linear functions, which has kinks.

## The smoothing term

A small strongly convex term makes the smoothed dual strictly convex and differentiable. The smoothing parameter controls how far it moves.

## The temperature

The smoothing term acts like a temperature in statistical mechanics. A high temperature blurs the kinks and a low one keeps them sharp.

To check your understanding, evaluate the rough dual, compute the probabilities and compare the smoothed and rough values.

The smoothed optimum is close to the true optimum with an error of order the smoothing parameter. The gradient is Lipschitz with a constant set by the same parameter.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

A dual function is \(f(y) = \max\{1, 2\}\) at a fixed \(y\), coming from two constraints. Smooth it with \(\mu = 1\).

**Step 1.** Replace the maximum by a log-sum-exp: \(f_\mu(y) = \mu \log\left(e^{1/\mu} + e^{2/\mu}\right)\).

**Step 2.** With \(\mu = 1\), \(f_1 = \log(e + e^2) = \log(3e) = 1 + \log 3 \approx 2.0986\).

**Step 3.** The weights are the softmax: \(w_1 = e/(3e) = 1/3\) and \(w_2 = 2/3\), so the gradient is the weighted combination of the two subgradients.

**Step 4.** The error is \(f_1 - f = 0.0986\), below the bound \(\mu \log 2 \approx 0.693\).

**Answer.** The smoothed function is within \(0.099\) of the true maximum and has a Lipschitz gradient of \(1/\mu = 1\).

**Check.** With \(\mu = 0.1\) the value becomes \(2 + 0.1\log(1 + e^{-10}) \approx 2.000045\), and the error falls below \(0.0001\), matching the linear decrease in \(\mu\).

## Derivation

For a maximum of finitely many smooth functions, \(f_\mu = \mu \log \sum_i \exp(f_i/\mu)\) satisfies
\[
f(y) \le f_\mu(y) \le f(y) + \mu \log m
\]
for \(m\) terms, because the largest exponential dominates and the remaining \(m-1\) contribute at most \(e^{\max/\mu}\) each. Its gradient is \(\sum_i w_i \nabla f_i\) with softmax weights \(w_i\), which is a convex combination of the available subgradients, so it lies in the subdifferential of \(f\). The smoothness constant is \(L/\mu\) for \(L\)-Lipschitz \(f_i\), so a smaller \(\mu\) buys accuracy at the price of a stiffer problem.

### Common mistake

Choosing \(\mu\) far below the accuracy the outer method can use. Below that scale the smoothed problem is numerically indistinguishable from the maximum, and the gradient differences that the method relies on are lost to rounding.
