# Multiobjective KKT conditions

At a smooth Pareto point a nonnegative combination of the objective gradients vanishes. The multipliers are the weights that make the point optimal for a weighted sum.

## Stationarity

The condition is a nonnegative combination of gradients equal to zero, with not all multipliers zero. It generalises the single-objective stationarity condition.

## The multiplier cone

The admissible multipliers form a cone. A point whose gradients admit such a combination is supported by some weighting.

## Weighted stationarity

Normalising the multipliers to sum to one gives the weights of a scalarised problem. The normalised weights are the local trade-off rates.

To check your understanding, form a gradient combination, test cone membership and normalise the weights.

The multiobjective KKT conditions are the bridge from geometry to weights.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Check the multiobjective condition at \(x=1.5\) for \(f_1=x\) and \(f_2=(x-2)^2\).

**Step 1. Gradients.** \(f_1'=1\) and \(f_2'=-1\).

**Step 2. Seek nonnegative weights.** \(w_1(1)+w_2(-1)=0\) with \(w_1,w_2\ge0\) is solved by any equal pair, for instance \(w=(0.5,0.5)\).

**Step 3. Check the weights are not all zero.** They sum to one, so they satisfy the condition.

**Answer.** The point satisfies the necessary condition and is Pareto optimal.

**Check.** At \(x=0.5\) the gradients are \(1\) and \(-3\), and no nonnegative combination of those two numbers vanishes, which is the certificate that the point is dominated.

## Theorem

At a smooth Pareto point satisfying a constraint qualification, there are nonnegative multipliers, not all zero, with \(\sum_i w_i\nabla f_i=0\). The condition is necessary and, under convexity, sufficient.

### Common mistake

Concluding optimality from one zero combination. The condition is necessary; a point that satisfies it can still be dominated when the problem is nonconvex.
