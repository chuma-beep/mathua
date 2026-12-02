# The duality gap

The duality gap is the difference between a primal objective value and a dual objective value at a feasible pair. It is always non-negative and it bounds the suboptimality of both. A small gap is the standard stopping certificate in convex optimization.

## Computing a gap

Evaluate the primal objective at a feasible point and the dual function at a dual-feasible multiplier vector, then subtract. Absolute values are unnecessary because the sign is guaranteed. The result is a number in objective units, which makes it directly comparable with a tolerance.

## Testing a stopping rule

Stop when the gap falls below a tolerance. The gap bounds how much better the true optimum can be than the current primal point, so the tolerance has a clear meaning. A relative tolerance divides the gap by the objective magnitude and is safer across scales.

## Comparing two pairs

Two feasible pairs can be ranked by their gaps, and the smaller gap certifies a better bound. The primal values and dual values each improve in their own direction, so the comparison should report both. A pair with a smaller gap but a worse primal value is still a better certificate, not a better solution.

The gap is the number that makes a solver's stopping rule meaningful. It converts an abstract convergence claim into a bound on how far the answer can be from optimal.

## Worked example

Measure the gap for "minimise \(x^2\) subject to \(x\ge1\)" at two dual points.

**Step 1. Dual function.** \(g(\lambda)=\lambda-\lambda^2/4\) for \(\lambda\ge0\).

**Step 2. At \(\lambda=1\).** \(g=0.75\) against the primal optimum \(1\), so the gap is \(0.25\).

**Step 3. At \(\lambda=2\).** \(g=1\), so the gap is \(0\).

**Answer.** The gap is the distance from a dual value to the primal optimum, and it closes exactly at the dual optimum.

**Check.** \(\lambda=3\) gives \(g=0.75\) again, so a symmetric pair of dual points shares the same bound.

## Theorem

The gap is nonnegative for every feasible pair and zero exactly at optimality. For a convex problem with a Slater point, the infimum of the gap over all feasible pairs is zero, and a gap below \(\epsilon\) certifies that the primal value is within \(\epsilon\) of optimal.

### Common mistake

Using the gap as a stopping test without a primal value. The gap compares two numbers, so a dual-only run has to be paired with a primal candidate before the comparison means anything.
