# LU Factorization

**LU factorization:** write the matrix as the product of a lower-triangular matrix and an upper-triangular matrix, so the same elimination can be reused for many right-hand sides.

## Separating the elimination from the data

Gaussian elimination is a sequence of row operations that turns the matrix into an upper-triangular one. Recording the multipliers in a lower-triangular matrix turns that process into a factorization of the original matrix. Once the factors are known, a new right-hand side is handled by two cheap triangular solves instead of a fresh elimination.

## Worked: the multiplier

The multiplier that clears the entry below the pivot is that entry divided by the pivot. For a matrix whose first entry is two and whose lower-left entry is four, the multiplier is two. Each multiplier is exactly one entry of the lower-triangular factor, so the factorization is read off from the elimination rather than computed separately.

## Solving and factoring again

With the factorization in hand, solving is a forward substitution with the lower factor followed by a back-substitution with the upper one. Pivoting interleaves row interchanges with the factors, giving a permuted factorization in which the lower factor is still triangular. The factorization costs the same as one elimination and pays off when many right-hand sides share the same matrix.

## Theorem (the LU factorisation and its cost)

For a nonsingular $A$ there is a permutation $P$ with $PA=LU$, $L$ unit lower triangular and $U$ upper triangular; forming the factors costs $\frac{2}{3}n^3$ flops and each subsequent solve costs $2n^2$.

## Proof

Elimination with row exchanges performs the operations $E_k$, each unit lower triangular, so $E_m\cdots E_1P A=U$ and $L=(E_m\cdots E_1)^{-1}$ is unit lower triangular because the inverse of a unit triangular matrix preserves that structure. Counting: the $k$-th step updates an $(n-k)\times(n-k)$ block with two flops per entry, giving $\sum_k2(n-k)^2\approx\frac23n^3$.

## Worked example

**Step 1.** Factor $A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$.
**Step 2.** $l_{21}=0.25$, so $U=\begin{pmatrix}4&1\\0&2.75\end{pmatrix}$ and $L=\begin{pmatrix}1&0\\0.25&1\end{pmatrix}$.
**Step 3.** $LU$ reproduces $A$, and $\det A=4\cdot2.75=11$.

**Answer.** $L=\begin{pmatrix}1&0\\0.25&1\end{pmatrix}$, $U=\begin{pmatrix}4&1\\0&2.75\end{pmatrix}$.

**Check.** $(LU)_{21}=0.25\cdot4=1$ and $(LU)_{22}=0.25\cdot1+2.75=3$, matching $A$.

### Common mistake

storing $L$ with the multipliers negated, which computes the inverse factorisation and gives a wrong solve.
