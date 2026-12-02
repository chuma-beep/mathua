# Preconditioned iterations

A preconditioner is an approximate inverse applied to a system before iteration. A good one clusters the spectrum and reduces the iteration count.

## Construction

The preconditioner should be cheap to apply and close to the inverse of the matrix. Diagonal scaling, incomplete factorisations and multigrid are common choices.

## Spectrum

Preconditioning changes the eigenvalue distribution of the iteration operator. Clustering eigenvalues near one is the goal.

## Trade-off

A stronger preconditioner costs more per step but needs fewer steps. The best choice minimises total work, not either count alone.

To check your understanding, approximate the inverse, cluster eigenvalues and count work per step.

Preconditioning is the practical difference between a textbook Krylov method and a solver.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (preconditioning changes the condition number)

If left preconditioning replaces $Ax=b$ by $M^{-1}Ax=M^{-1}b$ with $M$ invertible and cheap, the relevant condition number becomes $\kappa(M^{-1}A)$ and the iteration converges at the rate governed by $\rho(I-M^{-1}A)$.

## Proof

The preconditioned system has the same solution. An iterative method applied to it sees the matrix $M^{-1}A$, and its convergence depends on the spectrum of the iteration matrix built from $M^{-1}A$; when $M$ approximates $A$ the product $M^{-1}A$ is close to the identity, whose spectral radius of deviation is small. Nothing else in the problem changes, so the solution set is identical.

## Worked example

$A=\begin{pmatrix}1&0\\0&10^{-3}\end{pmatrix}$, with Jacobi preconditioning $M=D$.

**Step 1.** $\kappa(A)=10^{3}$.

**Step 2.** $M^{-1}A=I$, so $\kappa(M^{-1}A)=1$, and the iteration converges in one step.

**Answer.** Condition number falls from $10^{3}$ to $1$.

**Check.** With a poor $M=I$ nothing changes; with $M$ too ill-conditioned itself, such as $\mathrm{diag}(10^{-6},1)$, the product becomes worse.

### Common mistake

Choosing a preconditioner that is expensive to apply. If solving with $M$ costs as much as solving with $A$, the total work is higher even though the iteration count falls.
