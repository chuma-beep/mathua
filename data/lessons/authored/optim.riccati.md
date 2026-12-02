# The Riccati equation

The Riccati equation is the matrix equation whose solution gives the regulator gain. For a finite horizon it is integrated backward in time, and for an infinite horizon it becomes an algebraic equation.

## The differential form

The matrix evolves backward from the terminal weight under a quadratic differential equation. Each step adds the state weight and subtracts a term that rewards control authority, which keeps the matrix positive semidefinite.

## The algebraic form

At steady state the derivative vanishes and the equation becomes algebraic. Its stabilising solution is the one that makes the closed loop stable, and it is unique under detectability and stabilisability.

## Solving it

The algebraic equation is solved by iteration, by a Schur decomposition of the associated Hamiltonian matrix, or by a structured eigensolver. The Hamiltonian approach is preferred when the dimensions are moderate because it is numerically stable.

To check your understanding, integrate backward, set the derivative to zero and iterate to convergence.

The Riccati equation is where the regulator's gain comes from, and its stabilising solution is the one an implementation must select.

## Worked example

Discrete Riccati recursion with scalars \(A = 1\), \(B = 1\), \(Q = 1\), \(R = 1\), starting from \(P_0 = 0\):
\[
P_{k+1} = Q + A^\top P_k A - \frac{A^\top P_k B\, B^\top P_k A}{R + B^\top P_k B}.
\]

**Step 1.** \(P_1 = 1 + 0 - 0 = 1\).

**Step 2.** \(P_2 = 1 + 1 - \tfrac{1}{1+1} = 1.5\).

**Step 3.** \(P_3 = 1 + 1.5 - \tfrac{2.25}{2.5} = 2.5 - 0.9 = 1.6\).

**Step 4.** \(P_4 = 1 + 1.6 - \tfrac{2.56}{2.6} = 2.6 - 0.9846 = 1.6154\).

**Answer.** The sequence increases toward the golden ratio \(\varphi = (1+\sqrt5)/2 \approx 1.618\), the positive root of \(P^2 - P - 1 = 0\).

**Check.** Substituting \(P = \varphi\) into the fixed-point equation gives \(1 + \varphi - \varphi^2/(1+\varphi) = 1 + \varphi - 1 = \varphi\), using \(\varphi^2 = \varphi + 1\).

## Derivation

The finite-horizon LQR value function is \(V_k(x) = x^\top P_k x\), and substituting into the dynamic programming recursion \(V_k(x) = \min_u\{x^\top Q x + u^\top R u + V_{k+1}(Ax+Bu)\}\) and minimising over \(u\) gives the Riccati recursion above, run backward from the terminal cost \(P_N\). Each step is a matrix quadratic equation, and the recursion converges to the stabilising solution of the algebraic equation when the horizon grows, because the map is a contraction on the cone of positive definite matrices under stabilisability and detectability.

### Common mistake

Running the recursion forward in time. The terminal cost is the only boundary datum, so the recursion must start at the end of the horizon and march backward; a forward run has no terminal data and does not converge to the optimal gain.
