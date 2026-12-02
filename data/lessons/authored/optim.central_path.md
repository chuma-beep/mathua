# The central path

The central path is the curve of points that minimise a barrier-penalised objective as the barrier parameter falls. It turns an inequality-constrained problem into a sequence of smooth ones.

## The barrier family

For a problem with m inequalities the barrier objective is f(x) minus mu times the sum of the logarithms of the slacks. Each positive mu gives one point on the path, and the point moves as mu changes.

## Following the parameter

Reducing mu pushes the point toward the boundary and toward the constrained optimum. The duality gap along the path is bounded by m mu, so a small parameter certifies a small gap.

## Reading a point

At a path point the barrier gradient vanishes. The multiplier estimate is mu divided by the matching slack, which is why multipliers grow as slacks shrink.

To check your understanding, write the barrier objective, predict the direction of movement and solve the stationarity equation.

Central-path methods trade one hard constrained problem for a sequence of smooth unconstrained ones.

## Worked example

Trace the central path for "minimise \(x\) subject to \(x\ge1\)".

**Step 1. Barrier problem.** Minimise \(x-\tfrac1t\ln(x-1)\) for \(x>1\).

**Step 2. Solve.** The derivative \(1-\tfrac{1}{t(x-1)}\) vanishes at \(x(t)=1+\tfrac1t\).

**Step 3. Evaluate along the path.** \(x(1)=2\), \(x(10)=1.1\), \(x(100)=1.01\).

**Answer.** The path runs from the analytic centre towards the optimum as \(t\) grows, and it never touches the boundary at finite \(t\).

**Check.** The duality gap at parameter \(t\) is \(1/t\), so it shrinks exactly as the path approaches the solution.

## Theorem

For a convex problem with a strictly feasible point, the central path is well defined and smooth for every \(t>0\), and it converges to the analytic centre of the optimal set as \(t\to\infty\). Each point on it satisfies the perturbed complementarity condition \(s_i\lambda_i=1/t\).

### Common mistake

Confusing the path with the iterates. A path-following method stays near the path and only approximately on it, and the neighbourhood is what makes the analysis work.
