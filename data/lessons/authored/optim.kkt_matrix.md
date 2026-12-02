# The KKT matrix

The KKT matrix assembles the Hessian of the Lagrangian and the constraint Jacobian into one block matrix. Solving a linear system with it gives the Newton step for an equality-constrained problem together with the new multipliers. Its structure determines whether the step is unique.

## Assembling the matrix

Place the Hessian of the Lagrangian in the top-left block, the constraint Jacobian in the top-right and its transpose in the bottom-left, with zeros in the bottom-right. The right-hand side combines the negative gradient and the constraint residual. The sign conventions must match the definition of the Lagrangian.

## Testing nonsingularity

The KKT matrix is nonsingular when the Hessian is positive definite on the null space of the Jacobian and the Jacobian has full row rank. A rank-deficient Jacobian means the constraints are dependent and the multipliers are not unique. Checking the rank is part of checking the model.

## Solving a small system

For a small problem, write the block equations and eliminate the step to get a reduced system in the multipliers, then back-substitute. The reduced system has the size of the number of constraints, which is often much smaller than the number of variables. This elimination is the Schur complement step.

The KKT matrix is the linear algebra of constrained optimization. Its blocks, rank and factorization explain both Newton steps and the conditions under which multipliers are unique.

## Worked example

Assemble and solve the KKT system for "minimise \(x^2+y^2\) subject to \(x+y=4\)".

**Step 1. Identify the blocks.** \(H=2I\), \(A=(1,1)\), \(b=4\).

**Step 2. Write the system.**
\[
\begin{pmatrix}2&0&1\\0&2&1\\1&1&0\end{pmatrix}
\begin{pmatrix}x\\y\\\lambda\end{pmatrix}
=\begin{pmatrix}0\\0\\4\end{pmatrix}.
\]

**Step 3. Eliminate.** The first row gives \(x=-\lambda/2\) and the second \(y=-\lambda/2\). Substituting into the third, \(-\lambda=4\), so \(\lambda=-4\) and \(x=y=2\).

**Answer.** The step lands on the constrained minimiser with multiplier \(-4\).

**Check.** \(2x+\lambda=4-4=0\) and \(2y+\lambda=0\), and the constraint holds, so all three rows are satisfied.

## Theorem

A regular KKT point has an invertible KKT matrix exactly when the Hessian is positive definite on the null space of the Jacobian. That condition is the second-order sufficient condition, and it is what makes a Newton step on the KKT system well defined.

### Common mistake

Testing the full KKT matrix for positive definiteness. It is always indefinite when the constraint block is present, because it holds zeros on the diagonal; only its inertia matters.
