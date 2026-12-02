# Gauss-Seidel iteration

Gauss-Seidel uses each new value as soon as it is computed. The sequential order usually halves the iteration count of Jacobi.

## Sequential updates

The first block uses the previous sweep, the second uses the new first block, and so on. Information travels through the sweep.

## The triangular split

The splitting keeps the lower triangle on the left and the strict upper triangle on the right. The iteration matrix is the inverse of the lower triangle times the upper one.

## Comparing with Jacobi

Both methods converge for the same diagonally dominant systems. Gauss-Seidel typically needs fewer sweeps but cannot be parallelised across blocks.

To check your understanding, use the newest values from the current sweep, apply sweeps until the residual is small and count the Jacobi sweeps.

The order of the sweep is part of the algorithm. Reordering the blocks changes the iterates even though the fixed point is the same.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Repeat the system \(4x_1 + x_2 = 1\), \(x_1 + 3x_2 = 2\) with Gauss-Seidel updates.

**Step 1.** Solve for each unknown as before: \(x_1 = (1 - x_2)/4\), \(x_2 = (2 - x_1)/3\), but use the newly computed \(x_1\) immediately.

**Step 2.** Start at \((0,0)\): \(x_1 = 0.25\), then \(x_2 = (2 - 0.25)/3 = 0.5833\).

**Step 3.** Next sweep: \(x_1 = (1 - 0.5833)/4 = 0.1042\), \(x_2 = (2 - 0.1042)/3 = 0.6319\).

**Step 4.** Continue: \(x_1 = (1 - 0.6319)/4 = 0.0920\), \(x_2 = (2 - 0.0920)/3 = 0.6360\).

**Answer.** The iterates approach \(x_1 = 1/11 \approx 0.0909\), \(x_2 \approx 0.6364\), and the error after four sweeps is already smaller than Jacobi's after the same number.

**Check.** Substituting the final values recovers both right-hand sides to three decimals.

## Derivation

With \(A = D + L + U\), Gauss-Seidel uses \((D + L)x^{k+1} = b - Ux^k\), so the iteration matrix is \(-(D+L)^{-1}U\). For a consistently ordered matrix its spectral radius is the square of Jacobi's, which is why the sweeps converge about twice as fast in the example above. Convergence is guaranteed when \(A\) is symmetric positive definite or strictly diagonally dominant. The method is naturally sequential: each component uses the components already updated in this sweep, so the parallelism available within a sweep is limited to a colouring of the dependency graph.

### Common mistake

Parallelising the inner loop as if it were Jacobi. Two components that share a row must not be updated simultaneously with stale values while claiming Gauss-Seidel's convergence rate; the guarantee is for the sequential update.
