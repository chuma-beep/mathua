# Conditioning from singular values

The 2-norm condition number is the ratio of the largest to the smallest singular value. It measures how much a relative error in the data can grow in the solution.

## Definition

\(\kappa_2(A)=\sigma_{\max}/\sigma_{\min}\) for an invertible matrix. A singular matrix has an infinite condition number.

## Error bound

A relative perturbation of size \(\epsilon\) in \(A\) can change the solution of \(Ax=b\) by about \(\kappa_2(A)\epsilon\). The bound is sharp for some right-hand sides.

## Reading the ratio

A condition number near one means well conditioned. Each factor of ten adds roughly one lost decimal digit in the answer.

To check your understanding, form the ratio, perturb the matrix and interpret a small ratio.

The singular value ratio is the honest measure of how much an answer can drift.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (singular values and the 2-norm condition number)

For $A=U\Sigma V^{\mathsf T}$, $\|A\|_2=\sigma_1$, $\|A^{-1}\|_2=1/\sigma_n$ when $A$ is square and nonsingular, and $\kappa_2(A)=\sigma_1/\sigma_n$; the smallest singular value is the distance to the nearest singular matrix.

## Proof

The 2-norm is the largest factor by which $A$ stretches a vector, which is $\sigma_1$ because the columns of $V$ are orthonormal and $\Sigma$ scales them. The inverse has singular values $1/\sigma_i$ in reverse order, so its norm is $1/\sigma_n$. For the distance statement, $A-\sigma_n u_nv_n^{\mathsf T}$ is singular by construction and any perturbation making $A$ singular must move it by at least $\sigma_n$ in the 2-norm by Weyl's inequality.

## Worked example

**Step 1.** $A=\begin{pmatrix}3&0\\0&2\\0&0\end{pmatrix}$ has singular values 3 and 2.
**Step 2.** For the square $B=\mathrm{diag}(1,10^{-3})$, $\sigma_1=1$ and $\sigma_2=10^{-3}$.
**Step 3.** $\kappa_2(B)=10^{3}$, and $B-10^{-3}e_2e_2^{\mathsf T}=\mathrm{diag}(1,0)$ is singular.

**Answer.** $\kappa_2=10^{3}$, with the nearest singular matrix at distance $10^{-3}$.

**Check.** $\|B(0,1)\|=10^{-3}$ and $\|(0,1)\|=1$, so the smallest stretch is indeed $10^{-3}$.

### Common mistake

computing the condition number from the determinant or the entries; only the singular value ratio gives the normwise condition number.
