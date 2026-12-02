# Subgradient optimisation of the Lagrangian

The Lagrangian dual is concave and usually nonsmooth, so its multipliers are updated by subgradient steps. Each step uses the constraint residual at the relaxed solution as the subgradient.

## The dual function

The dual value is the minimum of the Lagrangian over the integer variables. It is concave in the multipliers and its subgradient is the vector of constraint residuals at the minimiser.

## The step rule

A subgradient step moves the multipliers in the direction of the residual. The step size must decrease or be normalised against the estimated gap, otherwise the iterates oscillate.

## The stopping rule

The dual value rises toward the true bound, so a small increase over several iterations is the signal to stop. The best multipliers found are used, not the last ones.

To check your understanding, minimise over integers, move along the residual and track the best dual value.

Subgradient optimisation of the Lagrangian is a multiplier search, and its step rule is the only place where quality is decided.

## Worked example

Continue the knapsack with \(L(\lambda) = 5\lambda + \sum_i \max(0, c_i - \lambda w_i)\).

**Step 1.** Start at \(\lambda_0 = 2\). The relaxed solution is \(x = (1,1,1)\), with weight \(7 > 5\), so the constraint is violated.

**Step 2.** A subgradient of \(L\) at \(\lambda\) is \(b - a^\top x(\lambda) = 5 - 7 = -2\): \(L\) is decreasing there, so the minimiser lies to the right.

**Step 3.** The subgradient step \(\lambda_1 = \lambda_0 - t_0(-2)\) with \(t_0 = 0.5\) gives \(\lambda_1 = 3\).

**Step 4.** At \(\lambda = 3\) the relaxed solution is \(x = (1,1,0)\), with weight \(5\) exactly, so the subgradient is \(0\) and the bound \(17\) is certified.

**Answer.** \(\lambda = 3\) is optimal, and the relaxed solution is feasible, so the bound is attained.

**Check.** The bound \(17\) equals the value of the feasible point \((1,1,0)\), which proves optimality without any branching.

## Derivation

Each evaluation of \(L(\lambda)\) returns both a value and a subgradient \(b - a^\top x(\lambda)\), because the relaxed maximiser is a valid subgradient of the Lagrangian dual function by Danskin's theorem. Subgradient descent on \(L\) therefore needs only one relaxed solve per iteration. When a relaxed solution is feasible, its objective value is a lower bound and the Lagrangian value an upper bound, so equality certifies optimality. When the gap is positive, the relaxed solution must be repaired or the problem branched on, and the subgradient method only supplies bounds.

### Common mistake

Using a constant step size for many iterations. The subgradient method does not converge with a fixed step unless the problem is trivial; the step must diminish, or a Polyak-type rule with a known bound must be used, otherwise \(\lambda\) oscillates around the optimum.
