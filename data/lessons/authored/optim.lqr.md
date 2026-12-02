# The linear quadratic regulator

The linear quadratic regulator is the optimal control problem with linear dynamics and a quadratic cost. It is the one optimal control problem with a closed-form solution, and that solution is a state feedback law.

## The problem

The state evolves under a linear map plus a linear control input. The cost penalises state deviation and control effort with positive semidefinite and positive definite weights, and the horizon is often infinite.

## The feedback law

The optimal control is a constant matrix times the state, so the control is computed from the current state rather than from a precomputed trajectory. The matrix comes from the solution of an algebraic Riccati equation.

## The weights as design

The state weight and the control weight trade settling speed against effort. Changing them changes the closed-loop poles, so tuning the regulator is a pole placement exercise expressed in cost terms.

To check your understanding, use linear dynamics, multiply the state by a matrix and trade speed against effort.

The regulator is the reference case for optimal control: a closed-form feedback law whose only design freedom is the pair of weights.

## Worked example

The scalar system \(\dot x = u\) with cost \(\int_0^\infty (x^2 + u^2)\,dt\).

**Step 1.** For LQR with \(A = 0\), \(B = 1\), \(Q = 1\), \(R = 1\), the algebraic Riccati equation is \(0 = A^\top P + PA - PBR^{-1}B^\top P + Q = -P^2 + 1\).

**Step 2.** The stabilising solution is \(P = 1\), the positive root.

**Step 3.** The gain is \(K = R^{-1}B^\top P = 1\), so \(u = -Kx = -x\).

**Step 4.** The closed loop \(\dot x = -x\) has value \(x(0)^2P = 1\) from \(x(0)=1\).

**Answer.** \(P = 1\), \(K = 1\), \(u = -x\), optimal cost \(1\).

**Check.** Direct integration with \(x = e^{-t}\) gives \(\int_0^\infty 2e^{-2t} = 1\), matching \(x(0)^\top P x(0)\).

## Derivation

For \(\dot x = Ax + Bu\) and quadratic cost, the value function is quadratic, \(V(x) = x^\top P x\). Substituting into the HJB equation and minimising over \(u\) gives \(u = -R^{-1}B^\top P x\), and the remaining terms give the algebraic Riccati equation
\[
A^\top P + PA - PBR^{-1}B^\top P + Q = 0 .
\]
The equation is quadratic in \(P\), so it generally has several solutions; only the positive definite one corresponds to a stabilising controller, and it exists when \((A,B)\) is stabilisable and \((Q^{1/2},A)\) is detectable. The closed-loop matrix \(A - BR^{-1}B^\top P\) is then Hurwitz, so the state converges and the cost is finite.

### Common mistake

Taking any solution of the Riccati equation. A non-stabilising solution gives a finite-looking cost but an unstable closed loop, and the true cost is infinite.
