# Karush-Kuhn-Tucker conditions

The KKT conditions extend the Lagrange multiplier rule to inequality constraints. They combine stationarity of the Lagrangian, primal feasibility, dual feasibility and complementary slackness. For a convex problem satisfying a qualification they are sufficient as well as necessary.

## Testing a KKT point

Check four things: the gradient of the Lagrangian vanishes, every constraint holds, every inequality multiplier is non-negative, and each slack times its multiplier is zero. A failure in any one disqualifies the point. The order of the checks matters only for readability, not for the conclusion.

## Solving a small system

Assume an active set, set the inactive multipliers to zero, solve the stationarity equations together with the active constraints, then verify the signs and the inactive feasibility. If a multiplier has the wrong sign, the assumed active set is wrong and another must be tried. For small problems this enumeration is practical.

## Identifying a missing condition

A candidate that satisfies stationarity and feasibility but not the multiplier signs is not a KKT point. The missing condition is almost always dual feasibility or complementary slackness. Naming which one fails is more useful than reporting a generic failure.

KKT is the standard optimality certificate for constrained problems. It unifies equality and inequality constraints and gives the multipliers that sensitivity analysis reads.

## Worked example

Solve "minimise \(x^2+y^2\) subject to \(x+y\ge2\)" by the KKT conditions.

**Step 1. Write the Lagrangian.** \(L=x^2+y^2+\lambda(2-x-y)\) with \(\lambda\ge0\).

**Step 2. Stationarity.** \(2x=\lambda\) and \(2y=\lambda\), so \(x=y\).

**Step 3. Complementary slackness.** If \(\lambda=0\) then \(x=y=0\), which violates \(x+y\ge2\). So \(\lambda>0\) and the constraint is tight: \(2x=2\), giving \(x=y=1\).

**Step 4. Recover the multiplier.** \(\lambda=2\).

**Answer.** The minimum is \(2\) at \((1,1)\) with multiplier \(2\).

**Check.** The projection of the unconstrained minimiser \((0,0)\) onto the line \(x+y=2\) is \((1,1)\), and \(\lambda=2\) is twice the distance, as the multiplier rule predicts.

## Theorem

For a convex problem with differentiable data satisfying a constraint qualification, the KKT conditions are necessary and sufficient for optimality. Sufficiency does not need the qualification: any KKT point of a convex problem is a global minimiser.

### Common mistake

Dropping the sign condition on the multipliers. For "at least" constraints written as \(2-x-y\le0\) the multiplier is nonnegative; writing the constraint the other way flips the sign and the stationarity equations then fail.
