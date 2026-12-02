# Drop tolerances

An incomplete factorisation keeps only entries that pass a drop tolerance, trading exactness for sparsity. The result is applied as a preconditioner rather than solved exactly.

## Incomplete LU

ILU with no fill keeps exactly the pattern of the original matrix. ILU with a drop tolerance keeps entries larger than a threshold and discards the rest.

## Effect on convergence

A looser tolerance gives a sparser factor and a worse preconditioner. The iteration count rises while the cost per step falls.

## Stability

Dropping entries can make the factorisation unstable, so the diagonal is shifted when a pivot becomes too small. The shift is reduced as the iteration proceeds.

To check your understanding, keep the original pattern, trade fill for steps and detect a small pivot.

Every dropped entry is a memory saving paid for in iteration count.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (dropping small fill gives an incomplete factorisation)

Incomplete LU keeps only entries that are nonzero in a prescribed pattern (ILU(0)) or above a drop tolerance $\tau$; the resulting $\tilde L\tilde U\approx A$ is used as a preconditioner, and smaller $\tau$ means more fill, more work per iteration, and fewer iterations.

## Proof

The dropped entries are exactly the fill that the preconditioner chooses not to represent, so $\tilde L\tilde U=A+E$ with $E$ supported on the dropped positions. Using $\tilde L\tilde U$ as a preconditioner makes the preconditioned matrix close to the identity when the dropped entries are small, which is why the iteration count falls as $\tau$ decreases; the trade is that each application costs proportionally to the retained fill.

## Worked example

**Step 1.** A matrix with entries of magnitude 1 on the diagonal and 0.01 in the fill positions.
**Step 2.** With $\tau=0.1$ the fill is dropped and the factorisation keeps only the original pattern.
**Step 3.** With $\tau=0.001$ the fill is retained and the preconditioned residual after one application falls from $10^{-2}$ to $10^{-4}$.

**Answer.** $\tau=0.001$ retains the fill and reduces the residual by two more digits per application.

**Check.** The dropped mass is bounded by $\tau$ times the number of dropped entries, so the perturbation $E$ shrinks linearly in $\tau$.

### Common mistake

dropping entries by position alone on a matrix with wildly varying scales; the drop test must be relative to the row norm, not absolute.
