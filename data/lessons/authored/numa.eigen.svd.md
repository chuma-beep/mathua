# The singular value decomposition

Every matrix factors as \(A=U\Sigma V^{T}\) with orthogonal factors and a diagonal \(\Sigma\) of nonnegative singular values. The factorisation exposes rank, range and conditioning at once.

## Singular values

The singular values are the square roots of the eigenvalues of \(A^{T}A\). There are \(\min(m,n)\) of them, counted with multiplicity.

## Low rank

Zero singular values mark directions the matrix annihilates. A truncated SVD keeps the largest k values and gives the best rank-k approximation in the Frobenius norm.

## Computation

Golub-Kahan bidiagonalisation followed by implicit QR is the standard dense algorithm. Its cost is \(O(mn^{2})\) when \(m\ge n\).

To check your understanding, relate values to eigenvalues, identify the null directions and bidiagonalise the matrix.

The SVD separates what a matrix stretches from how much it stretches.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the SVD is computed in two stages)

Every $A\in\mathbb R^{m\times n}$ factors as $U\Sigma V^{\mathsf T}$ with $\sigma_1\ge\cdots\ge\sigma_r>0$; it is computed by reducing $A$ to bidiagonal form with Householder reflectors on both sides at cost $2mn^2-2n^3/3$ flops, then applying implicit QR to the bidiagonal.

## Proof

The right singular vectors are the eigenvectors of $A^{\mathsf T}A$, and the left ones are $Av_i/\sigma_i$, so the decomposition follows from the spectral theorem applied to $A^{\mathsf T}A$. Bidiagonalisation uses reflectors to zero one column and one row at a time, which is the cheapest reduction that preserves singular values, and the bidiagonal's singular values are then found by an implicitly shifted QR iteration on the tridiagonal $B^{\mathsf T}B$.

## Worked example

**Step 1.** $A=\begin{pmatrix}3&0\\0&2\\0&0\end{pmatrix}$ is already diagonal.
**Step 2.** $A^{\mathsf T}A=\mathrm{diag}(9,4)$, so $\sigma=(3,2)$ and $V=I$.
**Step 3.** $U$ has columns $(1,0,0)$ and $(0,1,0)$, completed by $(0,0,1)$.

**Answer.** $A=U\Sigma V^{\mathsf T}$ with $\sigma=(3,2)$ and rank 2.

**Check.** $\|A\|_F^2=9+4=13=\sigma_1^2+\sigma_2^2$, as the Frobenius identity requires.

### Common mistake

forming $A^{\mathsf T}A$ explicitly for a badly conditioned matrix; the singular values below $\sqrt{\varepsilon}\sigma_1$ are then lost.
