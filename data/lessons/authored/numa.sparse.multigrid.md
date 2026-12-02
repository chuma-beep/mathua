# Multigrid

Multigrid attacks smooth error on a coarse grid and oscillatory error on the fine grid. One cycle reduces error at every frequency, so the iteration count barely grows with the grid size.

## Smoothing

A few Jacobi or Gauss-Seidel sweeps remove high-frequency error quickly. The remaining error is smooth and can be represented on a coarser grid.

## The cycle

Restriction transfers the residual down, a coarse solve corrects it and prolongation interpolates the correction back. The V-cycle visits each level once.

## Complexity

With geometric coarsening the number of levels is \(\log_2 n\) and the work per cycle is proportional to the number of unknowns. That is optimal for a linear solver.

To check your understanding, damp the high frequencies, restrict the residual and count the levels.

Multigrid is the rare method whose cost per unknown does not grow with the grid.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (multigrid converges at a rate independent of the mesh)

A two-grid method smooths the error with a few Jacobi or Gauss-Seidel sweeps, restricts the residual to a coarse grid, solves there, prolongates the correction, and smooths again; the resulting convergence factor is bounded independently of $h$ because the smoother removes the high-frequency error and the coarse grid removes the low-frequency error.

## Proof

Split the error into frequencies above and below the coarse grid's resolution. The smoother damps the high frequencies by a factor bounded below 1 uniformly in $h$, as the iteration matrix's spectrum shows for the upper half of the modes. The remaining low frequencies are represented on the coarse grid, where the same problem appears with half the unknowns, so a recursive application reduces them. Combining the two gives a contraction factor independent of $h$.

## Worked example

**Step 1.** Solve the discrete Laplacian with $h=0.01$ to tolerance $10^{-8}$.
**Step 2.** Conjugate gradients needs about 200 iterations; a V-cycle multigrid converges in about 10, each costing a few sweeps per level.
**Step 3.** At $h=0.001$ the CG count rises to 630 while the multigrid count stays near 10.

**Answer.** about 10 V-cycles regardless of $h$, against 200 and 630 for CG.

**Check.** The work per V-cycle is proportional to the number of unknowns, since each level has a quarter of the previous one, so the total is a small multiple of one fine-grid sweep.

### Common mistake

using multigrid as a solver for a problem with highly variable coefficients without adapting the interpolation; the coarse-grid correction then no longer represents the low-frequency error.
