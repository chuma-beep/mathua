# Model predictive control

Model predictive control solves a finite-horizon optimal control problem at every sample, applies the first control move, and repeats. The horizon recedes, so the plan is always recomputed from the measured state.

## The receding horizon

At each step the controller solves a problem over a window of future steps using the current state as the initial condition. Only the first input is applied, and the next measurement restarts the problem.

## Constraints

State and input bounds enter the finite-horizon problem directly, which is the main advantage over a fixed feedback law. The bounds make the problem a quadratic program with inequality constraints at every step of the window.

## Feasibility and stability

A terminal constraint or a terminal cost is what turns repeated feasibility into a stability proof. Without one the controller can be feasible at every step and still fail to converge.

To check your understanding, solve over a window, bound the state and add a terminal constraint.

Predictive control is a strategy for embedding constraints, and a terminal condition is what makes the repeated solve a stabilising controller rather than a sequence of good decisions.

## Worked example

System \(x_{k+1} = x_k + u_k\), cost \(x^2 + u^2\) per step, horizon \(N = 2\), current state \(x_0 = 1\). Choose \(u_0, u_1\).

**Step 1.** Write the states: \(x_1 = 1 + u_0\) and \(x_2 = 1 + u_0 + u_1\).

**Step 2.** The cost is \((1+u_0)^2 + u_0^2 + (1+u_0+u_1)^2 + u_1^2\).

**Step 3.** Stationarity in \(u_1\): \(2(1+u_0+u_1) + 2u_1 = 0\), so \(u_1 = -(1+u_0)/2\).

**Step 4.** Stationarity in \(u_0\): \(2(1+u_0) + 2u_0 + 2(1+u_0+u_1) = 0\), so \(2 + 3u_0 + u_1 = 0\). Combining gives \(u_0 = -0.6\) and \(u_1 = -0.2\).

**Step 5.** Apply only \(u_0 = -0.6\), reaching \(x_1 = 0.4\), and re-solve from there. A one-step horizon would have chosen \(u_0 = -0.5\).

**Answer.** The receding-horizon controller applies \(-0.6\), not the myopic \(-0.5\).

**Check.** The two-step plan ends at \(x_2 = 1 - 0.6 - 0.2 = 0.2\) with cost \(0.16 + 0.36 + 0.04 + 0.04 = 0.6\), better than the myopic plan's \(0.5^2 + 0.25 + 0.25^2 + 0 = 0.5625\)? Recompute the myopic: \(u_0 = -0.5\) then the best \(u_1 = -0.25\), cost \(0.25+0.25+0.0625+0.0625 = 0.625\). So \(0.6 < 0.625\) and the longer horizon genuinely helps.

## Derivation

MPC solves a finite-horizon optimal control problem at each sampling instant, applies the first control move, measures the new state and repeats. The repeated optimisation gives feedback without an explicit policy: the applied control depends on the measured state through the solve. Stability is not automatic. It follows from a terminal cost or terminal constraint that makes the optimal value a Lyapunov function, because the shifted plan from the next state is feasible and its value decreases by at least the stage cost.

### Common mistake

Assuming a longer horizon always means better behaviour. A long horizon without a terminal cost can leave the tail unconstrained, and the first move may be chosen to exploit that; the guarantee needs the terminal condition, not just more steps.
