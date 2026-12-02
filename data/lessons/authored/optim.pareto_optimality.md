# Pareto optimality tests

A Pareto optimality test asks whether any feasible direction improves every objective at once. If none does, the point is locally optimal.

## Sufficient conditions

For convex objectives over a convex set, a point supported by a weighted sum is globally Pareto optimal. Convexity is what upgrades a local condition to a global one.

## Convex fronts

A convex front contains every weighted-sum optimum. A nonconvex front leaves a gap that no weight reaches.

## Testing a candidate

Compare the candidate with its neighbours. If a neighbour is better in every objective, the candidate is dominated and the search continues.

To check your understanding, check convexity, recognise a convex front and compare with neighbours.

Optimality in several objectives is a statement about directions, not about a single number.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Test \(x=0.5\) and \(x=1.5\) for \(f_1=x\) and \(f_2=(x-2)^2\).

**Step 1. Directions at \(x=0.5\).** The derivative of \(f_1\) is \(1\) and of \(f_2\) is \(-3\). Increasing \(x\) improves both, so the point is dominated.

**Step 2. Directions at \(x=1.5\).** The derivatives are \(1\) and \(-1\). Any increase helps \(f_1\) and hurts \(f_2\), and any decrease does the reverse, so no direction improves both.

**Answer.** \(0.5\) is dominated, \(1.5\) is Pareto optimal.

**Check.** A dominated point always has a direction with both directional derivatives negative, which is exactly the test applied here.

## Theorem

A feasible point is Pareto optimal exactly when no feasible direction has a strictly negative derivative for every objective. For a convex problem this is equivalent to the existence of nonnegative weights whose weighted gradient vanishes.

### Common mistake

Testing only coordinate directions. A point can be best along each axis and still be improved along a diagonal, so the test needs all feasible directions.
