# Nilpotent matrices

A nilpotent matrix becomes the zero matrix after finitely many powers. Its only eigenvalue is zero and its trace and determinant both vanish.

## The square

A nilpotent matrix has a smallest positive power equal to zero. For a 2x2 matrix, a zero trace and a zero determinant are enough to make the square zero. The square is computed by the usual row-column product.

## Nilpotency index

The nilpotency index is the least k with A to the k equal to zero. The zero matrix has index 1 and every nonzero 2x2 nilpotent matrix has index 2. The index measures how many multiplications are needed to annihilate the matrix.

## Recognising nilpotence

For 2x2 matrices, trace zero and determinant zero are equivalent to nilpotence. A direct check is to square the matrix and inspect all four entries. The answer is 1 when every entry of the square is zero.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (nilpotent structure)

If $N^k=0$ for some $k$, then all eigenvalues of $N$ are $0$, the characteristic polynomial is $t^n$, $\operatorname{tr}N=0$ and $\det N=0$. The least such $k$ is the index of nilpotency, at most $n$, and $N$ is similar to a block-diagonal of shift blocks.

## Proof

If $Nx=\lambda x$ with $x\neq0$ then $0=N^kx=\lambda^kx$, so $\lambda=0$. Over $\mathbb C$ the characteristic polynomial therefore has all roots zero. The index bound follows because the chain $\ker N\subseteq\ker N^2\subseteq\cdots$ is strictly increasing until it stabilises at $\mathbb F^n$, so it can grow at most $n$ times. The Jordan form of a single eigenvalue zero has shift blocks $J_k(0)$.

## Worked example

Let $N=\begin{pmatrix}0&1&0\\0&0&1\\0&0&0\end{pmatrix}$.

**Step 1.** $N^2=\begin{pmatrix}0&0&1\\0&0&0\\0&0&0\end{pmatrix}$ and $N^3=0$.

**Step 2.** The index is 3, the maximum for $3\times3$.

**Step 3.** Trace 0, determinant 0, characteristic polynomial $t^3$.

**Answer.** Index 3, all eigenvalues zero, one Jordan block.

**Check.** $N e_3=e_2$, $N e_2=e_1$, $N e_1=0$: the shift chain has length 3, matching the index.

### Common mistake

Concluding that a matrix with zero trace is nilpotent. $\operatorname{diag}(1,-1)$ has trace 0 and is not nilpotent.
