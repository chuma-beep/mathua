# The QR Algorithm

## The Basic Iteration

The QR algorithm repeatedly factors a matrix into an orthogonal factor and an upper triangular factor. It then multiplies the factors in the reverse order.

Each step preserves eigenvalues because the new matrix is orthogonally similar to the old one. Under mild conditions the off-diagonal entries shrink and the matrix approaches triangular form.

The diagonal entries of the limiting triangular matrix are the eigenvalues. For a symmetric matrix the limit is diagonal, and the orthogonal factors accumulate the eigenvectors.

## Shifts

A shift subtracts a scalar from the diagonal before the factorization and adds it back afterwards. A good shift greatly accelerates the disappearance of the subdiagonal entries.

The Rayleigh quotient shift uses the bottom-right entry. The Wilkinson shift chooses the eigenvalue of the trailing two by two block that is closer to that entry.

Deflation is applied once a subdiagonal entry becomes negligible. The problem then splits into smaller blocks, and the work shrinks at every stage.

## Reading Eigenvalues

For an upper triangular matrix the eigenvalues are simply the diagonal entries. The QR algorithm drives a general matrix toward that form through orthogonal similarity.

A real matrix may have complex eigenvalues, which appear as two by two blocks in the real Schur form. Those blocks are solved as quadratics rather than forced to become diagonal.

The algorithm is the standard dense eigensolver because it is backward stable and its cost is cubic in the matrix size. The preliminary reduction to Hessenberg form makes each QR step much cheaper.

## Theorem (the unshifted QR algorithm converges to a triangular matrix)

The iteration $A_k=Q_kR_k$, $A_{k+1}=R_kQ_k$ preserves eigenvalues and, under mild conditions, converges to an upper triangular matrix with the eigenvalues on the diagonal ordered by decreasing modulus; with shifts $\mu_k$ it converges cubically for symmetric matrices.

## Proof

Since $A_k=Q_kR_k$, we have $A_{k+1}=R_kQ_k=Q_k^{\mathsf T}A_kQ_k$, a similarity transformation, so the eigenvalues are invariant. The product $Q_1\cdots Q_k$ tends to the orthogonal factor of the $QR$ decomposition of $A^k$, whose columns align with the dominant eigenvectors; hence the strictly lower part of $A_k$ tends to zero, with the entry $(i,j)$ decaying like $(\lambda_i/\lambda_j)^k$.

## Worked example

**Step 1.** $A=\begin{pmatrix}2&1\\1&2\end{pmatrix}$; its $QR$ factor has $Q$ the rotation by $45^\circ$, with columns $(0.8944,0.4472)$ and $(-0.4472,0.8944)$.
**Step 2.** $R=\begin{pmatrix}2.2361&1.7889\\0&1.3416\end{pmatrix}$, so $RQ=\begin{pmatrix}2.8&0.6\\0.6&1.2\end{pmatrix}$.
**Step 3.** The off-diagonal entry shrinks by about a factor of $1/3$ per step, giving $\mathrm{diag}(3,1)$ after a few iterations.

**Answer.** $A_1=\begin{pmatrix}2.8&0.6\\0.6&1.2\end{pmatrix}$, converging to $\mathrm{diag}(3,1)$.

**Check.** Trace $2.8+1.2=4$ and determinant $3.36-0.36=3$ are unchanged, as similarity requires.

### Common mistake

running the algorithm without deflation on a large matrix; the lower-right block is already converged and continuing wastes work.
