# Costate equations

The costate is the multiplier attached to the dynamics, and it measures the marginal cost of the state. Its equation is the dual of the state equation and runs backward in time.

## The economic reading

The costate at a time is the sensitivity of the optimal cost to a small change in the state at that time. A large costate means that the state is expensive and worth correcting.

## The backward equation

The costate derivative is the negative derivative of the Hamiltonian with respect to the state. The terminal cost provides the terminal costate, so the equation is integrated from the horizon back to the start.

## The jump conditions

A state constraint that becomes active introduces a jump in the costate. The jump is the multiplier of the constraint, and ignoring it produces a trajectory that satisfies the dynamics but not optimality.

To check your understanding, read a marginal cost, differentiate the Hamiltonian and detect an active state constraint.

The costate prices the state, and its backward equation is the shadow-price system of an optimal control problem.

## Worked example

For \(\min \int_0^1 (x^2+u^2)\) with \(\dot x = u\), \(x(0)=1\), free \(x(1)\), the optimum is \(x = \cosh(1-t)/\cosh 1\).

**Step 1.** The costate satisfies \(\dot p = -2x\) with \(p(1) = 0\), since there is no terminal cost.

**Step 2.** Integrate: \(p(t) = 2\sinh(1-t)/\cosh 1\).

**Step 3.** Check the control condition \(2u + p = 0\): \(u = -\sinh(1-t)/\cosh 1\), which matches \(\dot x\).

**Step 4.** The costate is the shadow price of the state: increasing \(x(0)\) by \(\delta\) raises the optimal cost by approximately \(p(0)\delta\).

**Answer.** \(p(0) = 2\tanh 1 \approx 1.523\), so a unit increase in the initial state costs about \(1.52\).

**Check.** The optimal value as a function of \(x(0)\) is \(V(x_0) = x_0^2\tanh 1\), whose derivative at \(x_0=1\) is \(2\tanh 1\), matching \(p(0)\).

## Derivation

The costate is the Lagrange multiplier for the state equation, and it equals the gradient of the value function with respect to the state: \(p(t) = \partial V/\partial x(t)\). That identity explains both the dynamics and the boundary condition. Differentiating \(V\) along an optimal trajectory gives \(\dot V = V_x \dot x + V_t\), and comparing with the HJB equation yields \(\dot p = -H_x\). At the terminal time, \(p(T) = \partial \phi/\partial x\) when there is a terminal cost and \(p(T) = 0\) when the terminal state is free. For a fixed terminal state, \(p(T)\) is determined by the solution rather than prescribed.

### Common mistake

Interpreting the costate as a physical momentum in every problem. It is a sensitivity, and its sign and scale depend on how the cost and the constraint were written; the same trajectory can carry different costate values under a sign flip in the dynamics.
