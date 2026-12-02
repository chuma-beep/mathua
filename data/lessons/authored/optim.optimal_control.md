# Optimal control problems

An optimal control problem chooses a control signal that steers a dynamical system while minimising a cost. The state evolves under a differential equation, the control is bounded, and the cost accumulates over time.

## The three ingredients

A dynamics model maps the state and control to a state derivative. A running cost charges the state and control at each instant. A terminal cost charges the final state, and the horizon is either fixed or free.

## The decision variable

The unknown is a function of time, not a vector. Discretising the horizon turns it into a finite vector, and the discretisation is a modelling choice that changes the feasible set.

## Constraints

Control bounds, state bounds and path constraints all appear as pointwise inequalities. A path constraint couples every instant, which is what separates optimal control from a stack of independent optimisations.

To check your understanding, define the dynamics, choose a control function and bound the control.

An optimal control problem is an optimisation over functions, and every practical method is a choice about how to make that finite.

## Worked example

Minimise \(\int_0^1 (x^2 + u^2)\,dt\) subject to \(\dot x = u\) and \(x(0) = 1\), with free terminal state.

**Step 1.** Form the Hamiltonian \(H = x^2 + u^2 + p\,u\).

**Step 2.** Minimise over \(u\): \(2u + p = 0\), so \(u = -p/2\).

**Step 3.** The costate equation is \(\dot p = -\partial H/\partial x = -2x\).

**Step 4.** Solve the pair: differentiating \(u = -p/2\) gives \(\dot u = -\dot p/2 = x\), and with \(\dot x = u\) the system is \(\ddot x = x\), whose decaying solution from \(x(0) = 1\) with a free endpoint, requiring \(p(1) = 0\) hence \(u(1) = 0\), is \(x(t) = \cosh(1-t)/\cosh 1\).

**Step 5.** The cost is \(\int_0^1 (x^2 + \dot x^2)\,dt = \tanh 1 \approx 0.7616\).

**Answer.** \(x(t) = \cosh(1-t)/\cosh 1\), \(u(t) = -\sinh(1-t)/\cosh 1\), cost \(\tanh 1\).

**Check.** \(x(0) = \cosh 1/\cosh 1 = 1\) and \(u(1) = -\sinh 0 = 0\), matching the free-endpoint condition \(p(1) = 0\).

## Derivation

The problem is an infinite-dimensional optimisation over a function \(u(\cdot)\) constrained by a differential equation. Introducing the costate \(p(t)\) as a multiplier for the dynamics turns it into the unconstrained minimisation of
\[
\int_0^1 \big(L(x,u) + p(\dot x - f(x,u))\big)\,dt ,
\]
and integration by parts moves the derivative from \(x\) onto \(p\), producing the costate equation \(\dot p = -H_x\) and the boundary condition \(p(T) = \phi_x(x(T))\) for a terminal cost \(\phi\). Together with \(\dot x = H_p\) and \(0 = H_u\) these are Pontryagin's conditions, necessary for an optimum and, when \(H\) is convex in \((x,u)\), sufficient.

### Common mistake

Setting \(p(T) = 0\) without checking whether the terminal state is free. A fixed terminal state makes \(p(T)\) free and adds the transversality condition on \(x(T)\); using the wrong one of the two produces a trajectory that misses the boundary data.
