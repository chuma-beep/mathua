# Block coordinate descent

Block coordinate descent moves one group of variables at a time and holds the rest fixed. Each step solves a smaller problem exactly or approximately.

## One block at a time

The variables are partitioned into blocks. A step optimises one block with the others frozen, which reduces the dimension of each solve.

## The block gradient

With the other blocks fixed the gradient of the block is the matching slice of the full gradient. Its size measures how far the block is from its own optimum.

## Sweep order

A cyclic sweep visits every block in order and starts again. Randomised orders can be faster when the blocks are strongly coupled.

To check your understanding, fix the other blocks, partition the variables and count the blocks per sweep.

Convergence needs each block subproblem to be solved well enough. A loose block solve can stall the sweep.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(f(x,y) = x^2 + y^2 + xy - 4x - 5y\).

**Step 1.** Fix \(y\) and minimise over \(x\): \(2x + y - 4 = 0\), so \(x = (4 - y)/2\).

**Step 2.** Fix \(x\) and minimise over \(y\): \(2y + x - 5 = 0\), so \(y = (5 - x)/2\).

**Step 3.** Start at \((0,0)\): \(x = 2\), then \(y = 1.5\), then \(x = 1.25\), then \(y = 1.875\).

**Step 4.** Continue: \(x = 1.0625\), \(y = 1.9688\), approaching \((1,2)\).

**Answer.** The minimiser is \((1,2)\), where \(2(1) + 2 - 4 = 0\) and \(2(2) + 1 - 5 = 0\).

**Check.** The Hessian \(\begin{pmatrix}2&1\\1&2\end{pmatrix}\) is positive definite, so the stationary point is the unique minimiser, and \(f(1,2) = 1 + 4 + 2 - 4 - 10 = -7\).

## Derivation

Block coordinate descent fixes all blocks but one and solves the resulting lower-dimensional problem exactly, cycling through the blocks. For a smooth \(f\) with a block-wise Lipschitz gradient and a coupling that is not too strong, the iterates converge to a stationary point, and to the global minimiser when \(f\) is convex. The contraction rate for a quadratic is governed by the off-diagonal block of the Hessian relative to the diagonal blocks: if \(H = D + E\) with \(D\) block diagonal, the iteration matrix is \(-D^{-1}E\), and convergence requires its spectral radius below one, which is exactly the condition \(2\|D^{-1}E\| < 1\) in the symmetric case.

### Common mistake

Assuming coordinate descent converges for any convex function. It can cycle on a non-smooth convex function with coupled coordinates, and it fails on a non-convex function even when each coordinate problem is easy. The guarantee needs either smoothness with a controlled coupling or separability.
