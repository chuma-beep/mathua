# Bilevel programs

A bilevel program has an outer objective and an inner optimisation whose solution depends on the outer variables. The outer decision is evaluated at the inner optimum, not at any other feasible point.

## The nested structure

For each outer choice the inner problem is solved to optimality and the resulting inner variable is substituted into the outer objective. The outer feasible set may itself depend on the inner solution.

## Reformulations

When the inner problem is convex, its optimality conditions can replace it. That produces a single-level problem with complementarity constraints, which is nonconvex even though the inner problem is convex.

## Why they are hard

The value function of the inner problem is generally nonsmooth and the bilevel feasible set is not convex. Gradient methods need a derivative of the inner solution, which is where implicit differentiation enters.

To check your understanding, solve the inner problem, replace the inner problem by its conditions and face a nonsmooth value function.

A bilevel program is a nested decision, and the single-level reformulation trades an inner solver for complementarity constraints.

## Worked example

Outer: minimise \(F(\theta) = (z - 1)^2 + \theta^2\). Inner: \(z(\theta) = \arg\min_z\ z^2 - 2\theta z\).

**Step 1.** The inner problem has \(2z - 2\theta = 0\), so \(z(\theta) = \theta\).

**Step 2.** Substitute into the outer objective: \(F(\theta) = (\theta - 1)^2 + \theta^2 = 2\theta^2 - 2\theta + 1\).

**Step 3.** Stationarity: \(4\theta - 2 = 0\), so \(\theta = 0.5\).

**Step 4.** Then \(z = 0.5\) and \(F = 0.25 + 0.25 = 0.5\).

**Answer.** \(\theta^\star = 0.5\), \(z^\star = 0.5\), outer value \(0.5\).

**Check.** The derivative of the outer objective at \(\theta = 0.5\) is \(4(0.5) - 2 = 0\), and moving to \(\theta = 0.6\) gives \(F = 0.16 + 0.36 = 0.52 > 0.5\).

## Derivation

A bilevel program has the form \(\min_\theta F(\theta, z)\) subject to \(z \in \arg\min_z f(\theta, z)\). Optimising \(F\) while ignoring the inner dependence gives the wrong gradient, because a change in \(\theta\) moves the inner solution too. When the inner problem is strongly convex and smooth, the inner solution is differentiable and the outer gradient is
\[
\nabla F = \nabla_\theta F + \left(\frac{dz}{d\theta}\right)^\top \nabla_z F,
\]
with \(dz/d\theta\) from the implicit function theorem applied to the inner optimality condition. When the inner problem is only convex, the solution may jump and no gradient exists, which is why bilevel problems are delicate.

### Common mistake

Treating the inner variable as a constant when differentiating the outer objective. That is the "first-order" approximation, and it can point in the wrong direction whenever the outer gradient and the inner response disagree.
