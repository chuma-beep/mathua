# Quadratic programs

A quadratic program minimises a quadratic objective over linear constraints. It is the simplest constrained problem with a curved objective.

## The form

The objective is half x transposed H x plus c transposed x, and the constraints are linear. A positive semidefinite H makes the problem convex.

## The KKT system

At an optimum the gradient is balanced by a combination of active constraint gradients. The multipliers of inactive constraints are zero.

## Solving it

Active-set methods add and remove constraints. Interior-point methods solve a sequence of smooth problems and are often faster on large instances.

To check your understanding, evaluate the objective, form the stationarity condition and take an active-set step.

A quadratic program is the workhorse behind portfolio, control and fitting models.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(x^2+y^2\) subject to \(x+y\ge1\).

**Step 1. Try the unconstrained point.** \((0,0)\) violates the constraint.

**Step 2. Project onto the line.** The closest point on \(x+y=1\) to the origin is \((0.5,0.5)\).

**Step 3. Evaluate.** \(f=0.25+0.25=0.5\).

**Answer.** The optimum is \(0.5\) at \((0.5,0.5)\) with multiplier \(1\).

**Check.** The KKT stationarity \(2x=\lambda\) gives \(\lambda=1\), and the value \(0.5\) equals half the squared distance to the line.

## Theorem

A convex quadratic program with linear constraints has an optimum whenever it is feasible and bounded, and the KKT conditions are sufficient. If the objective is strictly convex the solution is unique, so a solver reports a point rather than a set.

### Common mistake

Assuming every quadratic program is convex. With an indefinite Hessian the feasible set can contain saddle points, and the KKT conditions no longer certify a global optimum.
