# Permutation matrices

A permutation matrix has exactly one 1 in each row and column. Multiplying by it permutes coordinates, and its determinant is the sign of the permutation.

## The permutation-matrix shape

Start with the identity and permute its rows. The result has one 1 in each row and column and zeros elsewhere. It is an orthogonal matrix, so its inverse is its transpose.

## Sign and inversions

The determinant of a permutation matrix is plus or minus 1. It is plus when the number of inversions is even and minus when the number is odd. An inversion is a pair of positions whose values are out of order.

## Acting on a vector

Multiplying a permutation matrix by a vector reorders the vector's entries. The new i-th entry is the entry at the position named by the permutation. The operation is a relabelling, not a linear combination.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (permutation matrices and the sign)

A permutation matrix $P_\sigma$ has $(P_\sigma)_{ij}=1$ exactly when $j=\sigma(i)$. Then $P_\sigma P_\tau=P_{\sigma\circ\tau}$, $P_\sigma^{-1}=P_\sigma^{T}$, and $\det P_\sigma=\operatorname{sgn}\sigma=(-1)^{N(\sigma)}$, where $N(\sigma)$ is the number of inversions.

## Proof

The product formula gives $(P_\sigma P_\tau)_{ij}=\sum_k[\,i\xrightarrow{\sigma}k\,][\,k\xrightarrow{\tau}j\,]$, which is nonzero exactly when $j=\tau(\sigma(i))$, so the product is $P_{\sigma\circ\tau}$. The transpose reverses the arrow, giving the inverse. The determinant is a sum over permutations of products of entries; the only nonzero term for $P_\sigma$ is $\sigma$ itself, with value $\operatorname{sgn}\sigma$.

## Worked example

Take $\sigma=(1\,2\,3)$, so $P$ sends row 1 to position 2.

**Step 1.** $P_\sigma=\begin{pmatrix}0&0&1\\1&0&0\\0&1&0\end{pmatrix}$.

**Step 2.** Inversions of $(2,3,1)$: pairs $(2,1)$ and $(3,1)$, so $N=2$ and $\det=+1$.

**Step 3.** $P_\sigma^3=I$ and $\det(P^3)=1=(\det P)^3$, consistent.

**Answer.** A permutation matrix of order 3 with determinant $+1$.

**Check.** $\operatorname{sgn}(1\,2\,3)=\operatorname{sgn}$ of a 3-cycle $=+1$, matching $N=2$ even.

### Common mistake

Reading the sign from the cycle type alone: a 3-cycle is even, but a transposition is odd, and the inversion count is the reliable route.
