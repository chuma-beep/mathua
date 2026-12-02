# The primal-dual saddle formulation

A constrained convex problem becomes a saddle problem through its Lagrangian. The primal variable minimises and the multiplier maximises, and the saddle point is exactly the primal-dual optimal pair when strong duality holds.

## The Lagrangian as a saddle function

The Lagrangian is convex in the primal variable for fixed multipliers and affine in the multipliers for a fixed primal variable. That makes it convex-concave, which is the structure the saddle theory needs.

## Recovering the optimum

At a saddle point the primal coordinate solves the constrained problem and the multiplier coordinate is an optimal dual certificate. Complementary slackness appears as the condition that the multiplier vanishes where the constraint is slack.

## Why the reformulation helps

The saddle form removes the constraint from the update and replaces it with a gradient step on the multiplier. That makes first-order methods applicable to constrained problems without an inner solve, at the cost of a two-timescale dynamic.

To check your understanding, keep convexity in the primal block, read the primal coordinate and move the constraint into an update.

The saddle formulation turns a constraint into a second variable, and the price is that convergence now depends on the balance between the two blocks.

## Worked example

Minimise \(x^2\) subject to \(x \ge 1\).

**Step 1.** Write the constraint as \(1 - x \le 0\) and form \(L(x,y) = x^2 + y(1 - x)\) with \(y \ge 0\).

**Step 2.** Minimise over \(x\): \(2x - y = 0\), so \(x = y/2\), giving the dual function \(g(y) = -y^2/4 + y\).

**Step 3.** Maximise over \(y \ge 0\): \(-y/2 + 1 = 0\), so \(y = 2\) and \(g(2) = 1\).

**Step 4.** The primal point is \(x = y/2 = 1\), which is feasible and has \(f(1) = 1\).

**Answer.** The saddle point is \((x,y) = (1,2)\) with value \(1\); the multiplier \(2\) is the shadow price of the constraint.

**Check.** Complementary slackness holds: the constraint is active at \(x = 1\), and \(y = 2 > 0\). The primal value and the dual value agree at \(1\).

## Derivation

The Lagrangian \(L(x,y) = f(x) + y^\top g(x)\) with \(y \ge 0\) is convex in \(x\) and concave (affine) in \(y\). A saddle point satisfies
\[
L(x^\star, y) \le L(x^\star, y^\star) \le L(x, y^\star)
\]
for all feasible \(x\) and all \(y \ge 0\). The left inequality forces \(g(x^\star) \le 0\), so the point is primal feasible; the right one forces \(\nabla f(x^\star) + \sum y_i \nabla g_i(x^\star) = 0\). Strong duality — the equality of the primal and dual optimal values — holds under a constraint qualification such as Slater's condition, and then every primal-dual optimal pair is a saddle point of \(L\).

### Common mistake

Maximising the dual without keeping \(y \ge 0\). Negative multipliers correspond to constraints that push the wrong way, and a dual optimum outside the orthant has no primal counterpart.
