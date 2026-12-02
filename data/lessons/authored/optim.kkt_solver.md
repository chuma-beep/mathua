# KKT linear solvers

A constrained Newton step is a linear system with the KKT matrix. The matrix is symmetric and indefinite, so a Cholesky factorisation does not apply and a direct solver must tolerate a zero diagonal block.

## Block elimination

The primal block is eliminated first when it is invertible, which leaves a smaller system in the multipliers. That system is the Schur complement, and it is positive definite when the constraints are independent and the primal block is positive definite.

## Symmetric indefinite factorisation

An LDL factorisation with symmetric pivoting handles the full KKT matrix without elimination. The pivoting keeps the factorisation stable, and the inertia of the diagonal block reveals whether the reduced Hessian is correct.

## Which to choose

Block elimination is faster when the primal block factorises cheaply and the multiplier count is small. The indefinite factorisation is more robust when the primal block is singular or the constraints are nearly dependent.

To check your understanding, eliminate the primal block, factor the full matrix and count multipliers.

The KKT solve is the inner loop of every second-order constrained method, and the choice between elimination and indefinite factorisation decides its robustness.

## Worked example

Solve the equality-constrained QP \(\min \tfrac12 x^\top H x\) subject to \(Ax = b\) with \(H = 2I\), \(A = (1,1)\), \(b = 1\).

**Step 1.** The KKT system is
\[
\begin{pmatrix} H & A^\top \\ A & 0\end{pmatrix}\begin{pmatrix} x \\ \lambda\end{pmatrix} = \begin{pmatrix} -g \\ b \end{pmatrix}
\]
with \(g = 0\).

**Step 2.** The first block gives \(2x + \lambda(1,1)^\top = 0\), so \(x_i = -\lambda/2\).

**Step 3.** The second block gives \(x_1 + x_2 = 1\), so \(-\lambda = 1\) and \(\lambda = -1\).

**Step 4.** Hence \(x = (0.5, 0.5)\).

**Answer.** \(x^\top = (0.5,0.5)\), \(\lambda = -1\).

**Check.** Substituting gives \(2(0.5) - 1 = 0\) in each component, and the constraint holds.

## Derivation

The KKT matrix is symmetric but indefinite: it has \(n\) positive eigenvalues from \(H\) and \(m\) negative ones from the constraint block when \(A\) has full row rank and \(H\) is positive definite on the null space of \(A\). Solving it directly by a symmetric indefinite factorisation, such as an LDL factorisation with pivoting, preserves that structure. A common alternative eliminates the constraint by a null-space basis \(Z\), solves the reduced system \(Z^\top H Z\, x_Z = -Z^\top g\) and recovers the multipliers from \(A^\top \lambda = -g - Hx\).

### Common mistake

Forming the normal equations \(A H^{-1} A^\top \lambda = b - A H^{-1} g\) and solving them without checking the conditioning. The product squares the condition number, so a badly scaled constraint matrix loses accuracy even when the KKT system itself is well conditioned.
