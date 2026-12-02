# Preconditioners

A preconditioner approximates the matrix well enough that an iterative solver converges in few steps, yet stays cheap to apply. It changes the conditioning of the iteration without changing the solution.

## Left and right

A left preconditioner acts on the residual; a right one acts on the update. Symmetric problems need a split preconditioner to preserve symmetry.

## Jacobi

The diagonal preconditioner divides each residual entry by the corresponding diagonal entry. It costs one vector operation and removes simple scaling.

## Quality measure

The condition number of \(M^{-1}A\) governs the iteration count. Reducing that number by a factor of four roughly halves the number of steps.

To check your understanding, choose the side, read the diagonal and form the preconditioned matrix.

A preconditioner is judged by the conditioning it leaves behind and the cost it adds.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a preconditioner trades setup cost for iteration count)

A preconditioner $M\approx A$ is applied by solving $Mz=r$ at each iteration; the iteration count scales like $\sqrt{\kappa(M^{-1}A)}$, so a preconditioner that halves the condition number exponent halves the iterations, and the total time is the product of iteration count and cost per iteration.

## Proof

The convergence bound for conjugate gradients depends on $\kappa(M^{-1}A)$, and the preconditioned system has the same solution as the original. The setup cost is paid once, the per-iteration cost is the cost of applying $M^{-1}$, and the total is their sum; the optimal choice balances a good approximation against cheap application, which is why simple choices such as Jacobi or ILU(0) often beat elaborate ones.

## Worked example

**Step 1.** Discrete Laplacian with $h=0.01$: $\kappa\approx4\times10^{4}$, so CG needs about $\sqrt\kappa=200$ iterations.
**Step 2.** Jacobi preconditioning leaves $\kappa$ unchanged in order, so no gain; incomplete Cholesky with the same pattern reduces $\kappa$ to about $10^{3}$.
**Step 3.** The iteration count falls to about 32, at the cost of a triangular solve per iteration.

**Answer.** 32 iterations with incomplete Cholesky against 200 without, at twice the cost per iteration.

**Check.** Halving the condition number by a factor of 40 reduces the iteration count by $\sqrt{40}=6.3$, matching the observed ratio.

### Common mistake

building an expensive preconditioner whose application costs as much as the original solve; the total time then rises even though the iterations fall.
