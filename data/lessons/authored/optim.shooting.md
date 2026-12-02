# Single shooting

Single shooting treats the control sequence as the only decision variable and simulates the dynamics to obtain the state. The optimisation therefore lives in a low-dimensional space but sees a nonlinear map.

## The parameterisation

The control is discretised into a fixed number of parameters. For any parameter vector the dynamics are integrated forward, which produces the entire state trajectory and the cost.

## The sensitivity

The gradient of the cost with respect to the controls is computed by propagating derivatives through the integrator, either by finite differences or by an adjoint pass. The adjoint costs one backward integration regardless of the number of controls.

## The weakness

A small change in an early control can move a late state a long way, so the problem is badly conditioned and sensitive. That is why shooting struggles with unstable dynamics and long horizons.

To check your understanding, discretise the control, propagate derivatives and amplify early changes.

Shooting is simple to state and hard to condition, and the conditioning is a property of the dynamics rather than of the solver.

## Worked example

Minimise \((1+u_0)^2 + u_0^2 + (1+u_0+u_1)^2 + u_1^2\) by single shooting, starting from \(u = (0,0)\) with step \(0.2\).

**Step 1.** The gradient is \(\partial_{u_0} = 2 + 3u_0 + u_1\) and \(\partial_{u_1} = 1 + u_0 + 2u_1\).

**Step 2.** At \((0,0)\) the gradient is \((2, 1)\), so the first step gives \(u = (-0.4, -0.2)\).

**Step 3.** There the gradient is \((2 - 1.2 - 0.2,\ 1 - 0.4 - 0.4) = (0.6, 0.2)\), so the next step gives \(u = (-0.52, -0.24)\).

**Step 4.** Continuing converges to \(u = (-0.6, -0.2)\), where both components vanish.

**Answer.** \(u^\star = (-0.6, -0.2)\), the same optimum the direct stationarity solve gave.

**Check.** Substituting: \(2 + 3(-0.6) + (-0.2) = 0\) and \(1 + (-0.6) + 2(-0.2) = 0\).

## Derivation

Single shooting treats the control sequence as the decision variable and computes the state by simulating the dynamics forward. The cost becomes a function of the controls alone, and its gradient comes from the adjoint recursion: simulate forward once, then propagate the costate backward, giving \(\nabla_{u_k} = 2Ru_k + B^\top p_{k+1}\). The decision space is one control per step, but the map from controls to states can be ill-conditioned on unstable dynamics, because a small control change produces a large terminal state change over a long horizon.

### Common mistake

Approximating the gradient by finite differences over the whole control sequence. Each perturbation needs a full simulation, the cost grows with the number of steps, and the quotient loses accuracy exactly where the dynamics amplify small changes.
