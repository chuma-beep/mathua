# Active-set methods

An active-set method maintains a working set of constraints treated as equalities. It solves the equality-constrained subproblem, checks the multipliers and updates the working set by adding or dropping a constraint. The name describes the data structure as much as the algorithm.

## Choosing the working set

Start from a feasible point and a set of active constraints. Solve the equality-constrained problem on that set. If a multiplier is negative, the corresponding constraint should leave the working set. If the step violates another constraint, that one joins the set.

## Taking an active-set step

Solve the KKT system for the current working set to get a direction, then take the largest step that keeps feasibility. A blocked step adds the blocking constraint to the set. A full step with a negative multiplier drops the offending constraint. Each iteration changes the set by one constraint.

## Testing optimality on a face

On the face defined by the working set, optimality means the reduced gradient vanishes and all multipliers are non-negative. The test is the KKT test restricted to the face. A negative multiplier means a direction into the feasible region lowers the objective, so the face is not optimal.

Active-set methods are finite and exact for quadratic programs. They make the working set explicit, which makes both the algorithm and its failure modes easy to inspect.

## Worked example

Solve the quadratic program "minimise \((x-2)^2+(y-2)^2\) subject to \(x+y\le3\)" by an active-set method.

**Step 1. Start with an empty working set.** The unconstrained minimiser is \((2,2)\), infeasible.

**Step 2. Add the violated constraint.** Treat \(x+y=3\) as an equality and minimise there, giving \((1.5,1.5)\).

**Step 3. Compute the multiplier.** With \(L=(x-2)^2+(y-2)^2+\mu(x+y-3)\), stationarity gives \(-1+\mu=0\), so \(\mu=1\).

**Step 4. Test.** The multiplier is nonnegative, so the constraint belongs in the working set and \((1.5,1.5)\) is optimal.

**Answer.** The optimum is \((1.5,1.5)\) with value \(0.5\) and one active constraint.

**Check.** Moving along \(x+y=3\) in either direction increases the distance to \((2,2)\), so no feasible descent direction remains.

## Theorem

At each iteration an active-set method solves an equality-constrained subproblem on the working set. If its solution is feasible and every multiplier for a constraint in the working set is nonnegative, it is optimal; otherwise a constraint with a negative multiplier is dropped and the iteration continues.

### Common mistake

Keeping a constraint in the working set whose multiplier is negative. That constraint is pulling the solution the wrong way, and dropping it strictly lowers the objective.
