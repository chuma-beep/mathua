# The Hamilton-Jacobi-Bellman equation

Dynamic programming defines a value function as the best remaining cost from a state and time. The Hamilton-Jacobi-Bellman equation is the partial differential equation that the value function satisfies.

## The value function

The value function records the optimal cost to the horizon from every state and time. Its gradient with respect to the state is the costate, so the value function encodes the whole family of optimal trajectories at once.

## The equation

The equation sets the time derivative of the value plus the minimum over the control of the Hamiltonian to zero, with a terminal condition at the horizon. The minimum is taken pointwise, exactly as in the Hamiltonian formulation.

## Why it is hard

The equation lives in the state space, which grows with the dimension, and its solution needs a grid or a parametric approximation. Curse of dimensionality is the reason direct methods often beat dynamic programming in practice.

To check your understanding, record the remaining cost, differentiate in time and face state-space growth.

The Bellman equation is exact and global, and its cost is the state-space grid that makes it impractical above a few dimensions.

## Worked example

For the infinite-horizon problem with \(\dot x = u\) and running cost \(x^2 + u^2\), find the value function and the optimal feedback.

**Step 1.** Suppose \(V(x) = a x^2\). The HJB equation is \(0 = \min_u\left(x^2 + u^2 + V'(x)u\right)\).

**Step 2.** The inner minimisation gives \(2u + V'(x) = 0\), so \(u = -V'(x)/2 = -a x\).

**Step 3.** Substitute: \(0 = x^2 + a^2x^2 - 2a^2x^2 = x^2(1 - a^2)\), so \(a = 1\) and \(V(x) = x^2\).

**Step 4.** The feedback is \(u = -x\), giving \(x(t) = e^{-t}\) from \(x(0)=1\) and cost \(\int_0^\infty 2e^{-2t}\,dt = 1 = V(1)\).

**Answer.** \(V(x) = x^2\) with optimal feedback \(u = -x\).

**Check.** \(V\) satisfies the HJB equation identically and the closed-loop cost from \(x=1\) equals \(V(1)\).

## Derivation

Dynamic programming defines \(V(x,t)\) as the best cost-to-go from state \(x\) at time \(t\). Splitting the horizon into a short interval and using the principle of optimality gives
\[
-\partial_t V = \min_u\left(L(x,u) + \nabla_x V^\top f(x,u)\right),
\]
with terminal condition \(V(x,T) = \phi(x)\). The minimising \(u\) is the optimal control, so the equation both certifies optimality and yields the feedback law. For a convex \(L\) and linear dynamics the minimiser is unique and the equation is necessary and sufficient, a verification theorem: any smooth solution with the right growth bound is the value function.

### Common mistake

Solving the HJB equation but ignoring the boundary condition. Without the terminal condition the solution is one of many, and only the one matching the terminal cost describes the actual cost-to-go.
