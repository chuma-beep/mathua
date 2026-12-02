# The trust-region subproblem

The trust-region subproblem minimizes a quadratic model inside a ball. It is a small constrained problem that is solved at every outer iteration. Its solution either lies strictly inside the ball, where it is an unconstrained minimizer, or on the boundary, where a multiplier enforces the radius.

## Testing a boundary solution

A solution on the boundary satisfies the ball constraint with equality. The stationarity condition includes the multiplier times the point, so the gradient of the model must be parallel to the point. A solution inside the ball must have a zero multiplier and a vanishing model gradient.

## Solving a two-variable subproblem

For a diagonal model, the interior candidate is the unconstrained minimizer and the boundary case reduces to one equation in the multiplier. Solving it gives the step. For a general model the same structure holds with an eigendecomposition, and the multiplier is found by a scalar root search.

## Finding the multiplier

The multiplier is non-negative and makes the shifted matrix positive semidefinite. Its value is the smallest number that both keeps the shifted curvature non-negative and makes the step fit the radius. This characterization is what makes the subproblem solvable without enumerating boundary points.

The trust-region subproblem is where curvature and the radius meet. Its multiplier is the same Lagrange object as in the constrained theory, applied to a single quadratic ball constraint.

## Worked example

Solve \(\min \tfrac12p^\top Ap+g^\top p\) with \(A=\mathrm{diag}(1,4)\), \(g=(2,4)\), radius \(1\).

**Step 1. Try the unconstrained minimiser.** It is \(p=-A^{-1}g=(-2,-1)\), whose norm \(\sqrt5\approx2.24\) exceeds the radius.

**Step 2. Move to the boundary.** Solve \((A+\lambda I)p=-g\) with \(\|p\|=1\): \(p_1=-2/(1+\lambda)\) and \(p_2=-4/(4+\lambda)\).

**Step 3. Solve for the multiplier.** At \(\lambda=1\), \(\|p\|^2=1+0.64=1.64\); at \(\lambda=2\), \(0.444+0.444=0.889\). Interpolating, \(\lambda\approx1.77\) gives \(\|p\|^2\approx1.00\).

**Step 4. Record the step.** \(p\approx(-0.72,-0.69)\), on the boundary.

**Answer.** The constrained minimiser lies on the trust-region boundary with multiplier about \(1.77\).

**Check.** At \(\lambda=0\) the Newton point is outside the ball, so the boundary case applies, and the multiplier is positive as the boundary solution requires.

## Theorem

The trust-region subproblem has a global solution \(p(\lambda)=-(A+\lambda I)^{-1}g\) for a unique \(\lambda\ge0\) chosen so that \(\|p(\lambda)\|\le\Delta\), with equality unless \(\lambda=0\). When \(A\) is positive definite and the Newton point is inside, \(\lambda=0\).

### Common mistake

Solving on the boundary first. The unconstrained Newton point is checked first, and only an outside point forces the multiplier search.
