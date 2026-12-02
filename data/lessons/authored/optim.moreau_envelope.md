# The Moreau envelope

The Moreau envelope smooths a function by minimising it plus a distance penalty. The smoothed function shares the minimisers of the original.

## The envelope

The envelope at a point is the smallest value of the function plus the scaled squared distance. It is always at least as small as the function itself.

## The gradient

The gradient of the envelope is the scaled displacement from the point to its proximal image. That identity is what makes the envelope useful for optimisation.

## The smoothing effect

A larger smoothing parameter gives a flatter envelope. The original function is recovered in the limit as the parameter goes to zero.

To check your understanding, compute the proximal image, subtract the proximal image from the point and evaluate the original at the point.

The envelope is convex whenever the original function is convex. Its gradient need not exist for the original, which is the point of the construction.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Take \(f(x) = |x|\) and \(\lambda = 1\). The envelope is \(e_1 f(x) = \min_z |z| + \tfrac12 (z - x)^2\).

**Step 1.** For \(x \ge 1\) the minimiser is \(z = x - 1 \ge 0\), giving \(e_1 f(x) = (x - 1) + \tfrac12 = x - \tfrac12\).

**Step 2.** For \(|x| \le 1\) the minimiser is \(z = 0\), giving \(e_1 f(x) = \tfrac12 x^2\).

**Step 3.** For \(x \le -1\) symmetry gives \(e_1 f(x) = -x - \tfrac12\).

**Step 4.** Evaluate: \(e_1 f(0.5) = 0.125\), \(e_1 f(2) = 1.5\), \(e_1 f(-3) = 2.5\).

**Answer.** The envelope is \(\tfrac12 x^2\) on \([-1,1]\) and \(|x| - \tfrac12\) outside it.

**Check.** At \(x = 2\) the slope is \(1\), matching the subgradient of \(f\) at the proximal point \(z = 1\); at \(x = 0.5\) the slope is \(0.5\), and the proximal point is \(0\) with \(0 \in \partial f(0) = [-1,1]\).

## Derivation

The envelope is the infimal convolution of \(f\) with \(\tfrac{1}{2\lambda}\|\cdot\|^2\). Its gradient is Lipschitz with constant \(1/\lambda\), and it is differentiable even when \(f\) is not, with
\[
\nabla e_\lambda f(x) = \frac{x - \operatorname{prox}_{\lambda f}(x)}{\lambda}.
\]
Because \(e_\lambda f \le f\) everywhere with equality at every minimiser of \(f\), minimising the envelope is equivalent to minimising \(f\), and the envelope inherits the same minimisers and the same minimum value. Applying the proximal operator to the envelope reproduces the proximal operator of \(f\), so the pair describe the same problem from two sides.

### Common mistake

Expecting the envelope to change the minimiser. It smooths the function near the kinks but leaves the minimisers and the optimal value untouched; a method that converges on the envelope therefore converges on the original problem's solutions, not on an approximation to them.
