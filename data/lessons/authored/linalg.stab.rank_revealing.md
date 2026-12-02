# Rank-revealing factorisations

A rank-revealing factorisation exposes the numerical rank of a matrix. Small singular values are separated from large ones by a threshold.

## Numerical rank

The numerical rank counts singular values above a tolerance. The tolerance is usually a multiple of machine epsilon times the largest singular value.

## Factorisations

QR with column pivoting and the singular value decomposition both reveal rank. The SVD gives the most reliable separation.

## Truncation

Dropping small singular values gives a low-rank approximation. The error is the largest dropped singular value.

To check your understanding, choose a tolerance, pivot the columns and drop small values.

Rank is a discrete idea, but numerical rank depends on a threshold and therefore on the data scale.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (numerical rank from singular values)

Let $\sigma_1\ge\cdots\ge\sigma_n\ge0$ be the singular values of $A$ and fix a tolerance $\tau$. Then $\mathrm{rank}_\tau(A)=\#\{i:\sigma_i>\tau\}$, the truncation $A_k=\sum_{i\le k}\sigma_iu_iv_i^{\mathsf T}$ satisfies $\|A-A_k\|_2=\sigma_{k+1}$, and if the gap $\sigma_k/\sigma_{k+1}$ is large the numerical rank is stable under perturbations of size below the gap.

## Proof

The SVD gives $\|Ax\|_2\ge\sigma_k\|x\|$ on the span of the first $k$ right singular vectors and $\|Ax\|_2\le\sigma_{k+1}\|x\|$ on its orthogonal complement, so the effective rank and the truncation error follow. Weyl's inequality moves each $\sigma_i$ by at most $\|\delta A\|_2$, so a gap larger than the perturbation preserves the count.

## Worked example

$A=\mathrm{diag}(1,\,10^{-3},\,0)$ with $\tau=10^{-6}$.

**Step 1.** $\sigma=(1,10^{-3},0)$, so the numerical rank is 2.

**Step 2.** Truncating to $k=1$ gives error $\sigma_2=10^{-3}$; to $k=2$ gives $0$.

**Answer.** Numerical rank 2, exact rank 2, stable for perturbations below $10^{-3}$.

**Check.** With $\tau=10^{-2}$ the numerical rank would be 1, showing the tolerance is a modelling choice, not a property of $A$.

### Common mistake

Choosing $\tau$ smaller than the rounding level of the data, which reports noise as rank.
