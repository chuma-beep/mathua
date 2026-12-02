# Jacobi iteration

Jacobi iteration updates every block from the previous iterate. The updates are independent, so the method parallelises across blocks.

## Simultaneous updates

Each block is solved using the values from the end of the previous sweep. No block sees a value produced during the current sweep.

## The iteration matrix

A linear system splits into a diagonal part and the rest. The iteration matrix is the inverse of the diagonal times the remainder.

## Spectral radius

The method converges exactly when the spectral radius of the iteration matrix is below one. Diagonal dominance is a cheap sufficient condition.

To check your understanding, sum the off-diagonal magnitudes in a row, apply one sweep and read the previous iterate.

The price of independence is slower convergence than a sequential sweep. The gain is that every block can run at once.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Solve \(4x_1 + x_2 = 1\), \(x_1 + 3x_2 = 2\) by Jacobi iteration.

**Step 1.** Solve each equation for its own unknown: \(x_1 = (1 - x_2)/4\) and \(x_2 = (2 - x_1)/3\).

**Step 2.** Start at \((0,0)\): \(x_1 = 0.25\), \(x_2 = 0.6667\).

**Step 3.** Next sweep uses the previous values: \(x_1 = (1 - 0.6667)/4 = 0.0833\), \(x_2 = (2 - 0.25)/3 = 0.5833\).

**Step 4.** Continue: \(x_1 = (1 - 0.5833)/4 = 0.1042\), \(x_2 = (2 - 0.0833)/3 = 0.6389\).

**Answer.** The exact solution is \(x_1 = 1/11 \approx 0.0909\), \(x_2 \approx 0.6364\); the iterates approach it.

**Check.** \(4(0.0909) + 0.6364 = 0.3636 + 0.6364 = 1\) and \(0.0909 + 3(0.6364) = 0.0909 + 1.9091 = 2\).

## Derivation

Split \(A = D + L + U\) into diagonal, strictly lower and strictly upper parts. Jacobi uses \(D x^{k+1} = b - (L+U)x^k\), so the error \(e^k = x^k - x^\star\) satisfies \(e^{k+1} = -D^{-1}(L+U)e^k\). Convergence for every starting point is equivalent to the spectral radius of \(D^{-1}(L+U)\) being below one. Here that matrix is \(\begin{pmatrix}0&-1/4\\-1/3&0\end{pmatrix}\), with eigenvalues \(\pm\sqrt{1/12} \approx 0.289\), so each sweep reduces the error by roughly \(0.29\). A sufficient condition is strict diagonal dominance, which holds here since \(4 > 1\) and \(3 > 1\).

### Common mistake

Updating the right-hand side with the newest values in the same sweep. That is Gauss-Seidel, a different method with a different iteration matrix and usually faster convergence; mixing the two inside one sweep breaks the analysis and can even slow it down.
