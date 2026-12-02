# Lagrangian relaxation for integer programs

Lagrangian relaxation moves hard constraints into the objective with multipliers. The relaxed integer problem is often easy, and its value bounds the original problem for any nonnegative multipliers.

## The relaxation

Each relaxed constraint contributes its residual times a multiplier to the objective. For a minimisation with a less-than constraint the multiplier is nonnegative, and the relaxed value is a lower bound.

## Choosing what to relax

The constraints that couple the variables are the ones worth relaxing, because the remaining problem usually decomposes. Relaxing too much weakens the bound and relaxing too little leaves the problem hard.

## Recovering feasibility

The relaxed solution usually violates some relaxed constraint. A repair heuristic turns it into a feasible integer point, and the gap between that point and the bound measures the relaxation quality.

To check your understanding, price each relaxed constraint, target coupling constraints and repair the relaxed point.

Lagrangian relaxation buys an easy subproblem and a bound, and the multiplier search is what converts the bound into a usable one.

## Worked example

Maximise \(10x_1 + 7x_2 + 4x_3\) subject to \(3x_1 + 2x_2 + 2x_3 \le 5\) with \(x_i \in \{0,1\}\).

**Step 1.** Relax the knapsack constraint with multiplier \(\lambda \ge 0\):
\[
L(\lambda) = 5\lambda + \sum_i \max(0,\ c_i - \lambda w_i).
\]

**Step 2.** At \(\lambda = 2\) the terms are \(4\), \(3\) and \(0\), so \(L = 10 + 7 = 17\).

**Step 3.** At \(\lambda = 3\) the terms are \(1\), \(1\) and \(0\), so \(L = 15 + 2 = 17\).

**Step 4.** At \(\lambda = 2.5\) the terms are \(2.5\), \(2\) and \(0\), so \(L = 12.5 + 4.5 = 17\).

**Answer.** The Lagrangian bound is \(17\), attained at \(\lambda = 3\) where the relaxed solution is \(x = (1,1,0)\), which is feasible and optimal.

**Check.** The feasible set has \((1,1,0)\) with value \(17\); no binary point beats it, since \((1,1,1)\) is infeasible and dropping any chosen item lowers the value.

## Derivation

Relaxing a hard constraint into the objective with a price \(\lambda \ge 0\) gives, for every \(\lambda\), an upper bound on the integer optimum:
\[
\max\ c^\top x \le \max_x \left(c^\top x + \lambda(b - a^\top x)\right) = \lambda b + \sum_i \max(0, c_i - \lambda a_i).
\]
The relaxed problem separates over items, so it costs linear time, and the best bound is \(\min_{\lambda \ge 0} L(\lambda)\), a convex one-dimensional problem. The bound equals the LP relaxation value when the relaxed solution satisfies complementary slackness; it can be strictly better than the LP bound when the coupling constraint is the only source of integrality.

### Common mistake

Using a negative multiplier. For a \(\le\) constraint with a maximisation, only \(\lambda \ge 0\) yields a valid upper bound; a negative price makes the bound invalid and the tree may be pruned around the true optimum.
