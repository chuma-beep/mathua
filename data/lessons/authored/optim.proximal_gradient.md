# Proximal gradient

Proximal gradient takes a gradient step on the smooth part and applies the proximal operator of the nonsmooth part.

## The iteration

The step first moves along the negative gradient of the smooth term. The proximal operator then handles the penalty.

## The step size

A step below one over the Lipschitz constant guarantees descent. A larger step can diverge even when the proximal part is exact.

## Convergence

With a suitable step the objective decreases at every iteration and the iterates converge to a minimiser. The rate depends on the strong convexity of the smooth part.

To check your understanding, take the gradient step, bound the step and check descent.

Proximal gradient is gradient descent that leaves the differentiable world only once per step.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(\tfrac12(x-3)^2+|x|\) by proximal gradient with step \(1\) from \(x_0=0\).

**Step 1. Gradient step on the smooth part.** \(x=0-1(0-3)=3\).

**Step 2. Proximal step.** \(\mathrm{prox}(3)=\mathrm{soft}(3,1)=2\).

**Step 3. Repeat.** The gradient at \(2\) is \(-1\), so the trial is \(3\), and the proximal step returns \(2\) again.

**Answer.** The method reaches the optimum \(x=2\) in one iteration.

**Check.** At \(2\) the subgradient condition \(2-3+1=0\) holds, so the fixed point is the minimiser.

## Theorem

Proximal gradient converges with step \(1/L\) when the smooth part is \(L\)-smooth, and the objective decreases at every iteration. The rate is \(O(1/k)\) in objective value for convex problems and linear when the smooth part is strongly convex.

### Common mistake

Scaling the proximal step by the step size twice. The proximity term already carries the step, so the shrinkage is \(\eta\lambda\), not \(\lambda\).
