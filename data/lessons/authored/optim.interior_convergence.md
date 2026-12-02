# Convergence of interior-point methods

Interior-point methods converge in a number of iterations that grows with the logarithm of the accuracy rather than with the problem size.

## The iteration count

Each step reduces the complementarity gap by a constant factor. Reaching a gap from an initial gap takes about the logarithm of the ratio divided by the logarithm of the reduction.

## Work per iteration

One factorisation of the KKT matrix dominates the cost. Its size grows with the variables and constraints, so total work is the iteration count times the factorisation.

## Polynomial bounds

Worst-case bounds are polynomial in the dimension and the number of bits of the data. The logarithmic factor in accuracy is what makes the methods competitive.

To check your understanding, apply a reduction factor, estimate a factorisation and read a worst-case bound.

Interior-point complexity is logarithmic in accuracy and polynomial in size.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Estimate the outer iterations needed to reduce the duality gap from \(1\) to \(10^{-6}\) with a tenfold increase of \(t\) per step.

**Step 1. Relate gap to \(t\).** The gap is \(m/t\), so \(t\) must reach \(10^{6}m\).

**Step 2. Count the steps.** Each step multiplies \(t\) by \(10\), so the count is \(\log_{10}(10^{6})=6\).

**Step 3. Add the per-step work.** With two or three Newton steps each, the total is under twenty Newton systems.

**Answer.** About six outer iterations, whatever the dimension, because the count depends on the logarithm of the accuracy.

**Check.** Reaching \(10^{-12}\) would take only six more steps, which is the practical meaning of a logarithmic bound.

## Theorem

For self-concordant barriers, a path-following method reaches duality gap \(\epsilon\) in \(O(\sqrt{m}\log(m/\epsilon))\) Newton steps, and primal-dual methods in \(O(\sqrt{m}\log(1/\epsilon))\) iterations. The dimension enters only through the square root of the constraint count.

### Common mistake

Expecting the iteration count to grow with the number of variables. It grows with the logarithm of the accuracy, and a linear program with a million variables still takes tens of iterations.
