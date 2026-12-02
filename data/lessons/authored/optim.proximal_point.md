# The proximal point step

A proximal step trades a little objective for a shorter move. It turns an unstable gradient step into a firmly contractive one.

## The proximal step

The update minimises the objective plus half the squared distance from the current point, scaled by the step. The penalty keeps the new point near the old one.

## The fixed point

A point is optimal exactly when it equals its own proximal image. This is why proximal iterations converge to minimisers rather than to stationary points of a penalty.

## Choosing the step

A larger step makes the method more like a projection and a smaller step makes it more like gradient descent. The contraction factor depends on that choice.

To check your understanding, add the quadratic to the distance penalty, apply the proximal map and apply the map repeatedly.

The proximal step is implicit, so it is often solved in closed form. A quadratic objective gives a simple scaling of the gradient.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(f(z) = |z - 2|\) by proximal point iteration with step \(t = 1\) from \(x_0 = 0\).

**Step 1.** One step solves \(x_{1} = \arg\min_z |z - 2| + \tfrac12 (z - 0)^2\).

**Step 2.** For \(z < 2\) the derivative is \(-1 + z\), zero at \(z = 1\); that point is in the region, so it is the minimiser.

**Step 3.** From \(x_1 = 1\), solve \(\min_z |z-2| + \tfrac12(z-1)^2\). For \(z<2\) the derivative is \(-1 + (z-1)\), zero at \(z=2\), which is the boundary of the region; the right derivative at \(z=2\) is \(+1 > 0\), so \(z = 2\) is optimal.

**Answer.** \(x_1 = 1\), \(x_2 = 2\), which is the minimiser of \(f\).

**Check.** At \(z = 2\) the objective is \(0 + \tfrac12(1)^2 = 0.5\), and any \(z \ne 2\) adds \(|z-2|\) faster than the quadratic term can decrease.

## Derivation

The proximal point method replaces a difficult minimisation by a sequence of easier ones:
\[
x_{k+1} = \operatorname{prox}_{t f}(x_k) = \arg\min_z\ f(z) + \frac{1}{2t}\|z - x_k\|^2 .
\]
The added term makes the subproblem strongly convex whenever \(f\) is convex, so it has a unique solution even when \(f\) has a flat region or several minimisers. The optimality condition \(0 \in \partial f(x_{k+1}) + (x_{k+1} - x_k)/t\) rearranges to \(x_k - x_{k+1} \in t\,\partial f(x_{k+1})\), which is an implicit subgradient step: the subgradient is evaluated at the new point, not the old one. For convex \(f\) with a minimiser the method converges for any fixed \(t > 0\), and the residual \(\|x_k - x_{k+1}\|/t\) bounds the distance to optimality.

### Common mistake

Reading the step as a gradient step with a damping term. Nothing is evaluated at \(x_k\) except the centre of the quadratic; the next point solves a whole optimisation problem, which is why the method is stable on non-smooth \(f\) but costs a subproblem solve per iteration.
