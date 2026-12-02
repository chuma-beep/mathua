# The control Hamiltonian

The Hamiltonian packages the running cost and the dynamics into one scalar function of state, control and costate. Minimising it over the control at each instant gives the optimal control as a pointwise decision.

## The definition

The Hamiltonian is the running cost plus the inner product of the costate with the state derivative. The costate plays the role of a multiplier attached to the dynamics at every instant.

## Pointwise minimisation

At an interior optimum the derivative of the Hamiltonian with respect to the control vanishes. With a control bound the minimisation becomes a constrained problem at each instant, and the solution may sit on the boundary.

## The costate equation

The costate obeys a differential equation driven by the derivative of the Hamiltonian with respect to the state, integrated backward from the terminal condition. State and costate together form a two-point boundary value problem.

To check your understanding, add the running cost, differentiate in the control and integrate backward.

The Hamiltonian converts a calculus of variations problem into a pointwise minimisation plus a boundary value problem, which is the form every indirect method solves.

## Worked example

Continue the problem \(\min \int_0^1 (x^2+u^2)\) with \(\dot x = u\), \(x(0)=1\), whose solution is \(x = \cosh(1-t)/\cosh 1\) and \(u = -\sinh(1-t)/\cosh 1\).

**Step 1.** The Hamiltonian is \(H(x,u,p) = x^2 + u^2 + p u\).

**Step 2.** Stationarity in \(u\) gives \(p = -2u = 2\sinh(1-t)/\cosh 1\).

**Step 3.** Check the costate equation: \(\dot p = -2\cosh(1-t)/\cosh 1 = -2x\), which equals \(-\partial H/\partial x\).

**Step 4.** Check the state equation: \(\partial H/\partial p = u = \dot x\).

**Answer.** \(H\) along the optimal trajectory is \(x^2 + u^2 + pu = x^2 + u^2 - 2u^2 = x^2 - u^2 = 1/\cosh^2 1\), a constant.

**Check.** A time-invariant problem has a constant Hamiltonian along the optimum, and the value \(1/\cosh^2 1 \approx 0.42\) is indeed constant here.

## Derivation

The Hamiltonian is the Legendre transform of the Lagrangian with respect to \(\dot x\): \(H = L + p^\top f\), where \(p\) is the costate. Hamilton's equations \(\dot x = H_p\) and \(\dot p = -H_x\) reproduce the state equation and the costate equation, and \(H_u = 0\) gives the control. When the dynamics and cost do not depend explicitly on time, \(dH/dt = 0\) along an optimal trajectory, which is the control-theoretic analogue of conservation of energy. The Hamiltonian also gives the sensitivity of the optimal value to a perturbation of the state: \(p(t) = \partial V/\partial x(t)\).

### Common mistake

Treating the Hamiltonian as the instantaneous cost. It is a transformed quantity that includes the price of the state, and its constancy is a diagnostic of optimality, not an objective to minimise pointwise.
