# The interior-point Newton system

The Newton system of an interior-point method is the linear system solved each iteration. Its matrix is symmetric indefinite and its right-hand side holds the residuals.

## The block form

With equality constraints the matrix is a Hessian block, a constraint block and a zero corner. The Hessian block carries a diagonal term from the barrier that keeps it positive definite on the feasible subspace.

## The Schur complement

Eliminating the primal block leaves the constraint block times the inverse Hessian times its transpose. The result is a smaller system for the multipliers, often the cheaper solve.

## The conditioning

As the parameter falls the diagonal term grows and the system becomes ill-conditioned. Regularisation or a different elimination order keeps the factorisation usable.

To check your understanding, identify the blocks, eliminate the primal block and compute a diagonal term.

The Newton system is where the cost of an interior-point method lives.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Assemble the Newton system for the perturbed conditions \(x-s=1\), \(1-\lambda=0\), \(xs=\mu\) at \(\mu=1\), \(x=1.618\), \(s=0.618\).

**Step 1. Residuals.** \(r_p=1.618-0.618-1=0\), \(r_d=1-\lambda=0\), \(r_c=1.618\cdot0.618-1=0\).

**Step 2. Jacobian.** Differentiating with respect to \((\Delta x,\Delta s,\Delta\lambda)\) gives
\[
J=\begin{pmatrix}1&-1&0\\0&0&-1\\s&x&0\end{pmatrix}
=\begin{pmatrix}1&-1&0\\0&0&-1\\0.618&1.618&0\end{pmatrix}.
\]

**Step 3. Direction.** With zero residuals the step is zero, which is what a point on the central path should give.

**Answer.** The system is \(3\times3\) here, and it grows as \(3m\) for \(m\) inequalities, which is why structure and sparsity matter.

**Check.** At a smaller \(\mu\), say \(0.25\), the residual \(r_c\) is nonzero and the same Jacobian produces a nonzero step that reduces it.

## Theorem

The Newton system has a unique solution when the Jacobian is nonsingular, which holds when the point is strictly feasible and the constraint Jacobian has full row rank. Eliminating the slack block reduces it to a symmetric system in the primal and dual variables.

### Common mistake

Ignoring the third block. Dropping the complementarity row leaves a system that cannot see the gap, and the step then improves feasibility without improving optimality.
