# Dual coordinate ascent

Dual coordinate ascent updates one dual variable at a time while holding the others fixed. Each update is cheap and often has a closed form.

## One coordinate at a time

Fixing every other multiplier reduces the dual to a function of one variable. Maximising that function gives the new value.

## The update

With box constraints the update is a projection of an unconstrained maximiser onto the box. Clamping the maximiser to the bounds gives the answer.

## Convergence

A sweep costs one pass over the coordinates. The method converges when the largest coordinate change falls below a tolerance.

To check your understanding, fix the other multipliers, compute the unconstrained value and measure a sweep.

Coordinate ascent is the dual counterpart of coordinate descent.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Solve \(\min\tfrac12\alpha^\top K\alpha-\mathbf1^\top\alpha\) with \(K=\begin{pmatrix}2&1\\1&2\end{pmatrix}\) by coordinate ascent from \(\alpha=0\).

**Step 1. Update \(\alpha_1\).** Holding \(\alpha_2=0\), the minimiser is \(\alpha_1=1/K_{11}=0.5\).

**Step 2. Update \(\alpha_2\).** Now \(\alpha_2=(1-K_{21}\alpha_1)/K_{22}=(1-0.5)/2=0.25\).

**Step 3. Sweep again.** \(\alpha_1=(1-0.25)/2=0.375\), then \(\alpha_2=(1-0.375)/2=0.3125\).

**Answer.** The iterates approach the exact solution \(\alpha=(1/3,1/3)\), which solves \(K\alpha=\mathbf1\).

**Check.** \(K(1/3,1/3)=(1,1)\), so the gradient vanishes there.

## Theorem

For a positive definite kernel matrix, each coordinate update is a closed-form one-dimensional minimisation, and the method converges to the unique dual optimum. Each update costs one row of the kernel matrix, so the whole sweep costs the same as one gradient evaluation.

### Common mistake

Forgetting the constraint box in a support vector machine dual. The update there must also be clipped to \([0,C]\), and an unclipped step can leave the feasible set.
