# Direct collocation

Direct collocation discretises both the state and the control, and imposes the dynamics as equality constraints at collocation points. The optimiser then handles states and controls together under a sparse constraint set.

## The transcription

The horizon is split into intervals, and within each interval the state is approximated by a polynomial. The dynamics are enforced at chosen nodes, which become equality constraints linking consecutive intervals.

## Sparsity

Each constraint involves only the variables of one or two intervals. The Jacobian is therefore banded, and a sparse linear solver keeps the cost close to linear in the number of intervals.

## Accuracy against robustness

More nodes improve the dynamics approximation but enlarge the problem. Collocation tolerates unstable dynamics far better than shooting because the state is a decision variable rather than a simulation output.

To check your understanding, split the horizon, couple neighbouring intervals and add nodes for accuracy.

Collocation trades a larger decision space for a sparse structure and a dynamics error that does not compound along the horizon.

## Worked example

One step of the system \(\dot x = u\), horizon \(h = 0.5\), with trapezoidal collocation from \(x_0 = 1\) and control \(u_0 = -1\), \(u_1 = -0.5\).

**Step 1.** Collocation imposes the dynamics at the endpoints as an equality: \(x_1 - x_0 = \tfrac{h}{2}(u_0 + u_1)\).

**Step 2.** Substitute: \(x_1 - 1 = 0.25(-1 - 0.5) = -0.375\).

**Step 3.** So \(x_1 = 0.625\). The exact solution of \(\dot x = u\) with a linearly interpolated \(u\) is the same quadratic, so the collocation constraint is exact here.

**Step 4.** Add the cost contributions \(\tfrac{h}{2}(x_0^2 + x_1^2) = 0.25(1 + 0.3906) = 0.3477\).

**Answer.** \(x_1 = 0.625\), stage cost \(0.3477\).

**Check.** Substituting into the differential equation at the midpoint gives \(\dot x = -0.75\), while the secant slope is \((0.625-1)/0.5 = -0.75\), so the collocation condition holds at both ends.

## Derivation

Direct collocation discretises both the state and the control at \(N+1\) nodes and adds the dynamics as equality constraints, turning the optimal control problem into a nonlinear program whose variables are all the node values. The trapezoidal rule uses \(x_{k+1} - x_k = \tfrac{h}{2}(f_k + f_{k+1})\), which is second-order accurate, and Hermite-Simpson adds the midpoint for fourth order. Because the solver handles the dynamics as constraints, it can exploit sparsity and does not need a stable forward simulation, which makes it more robust than shooting on unstable systems, at the cost of many more variables.

### Common mistake

Using an explicit integrator inside a nonlinear program without derivatives that match it. The optimiser differentiates the constraints, so an integrator whose derivatives are approximated inconsistently produces directions that are correct for the surrogate and wrong for the real problem.
