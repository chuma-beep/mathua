# The Transpose of a Matrix

## Reading a transpose

A transpose turns each row into a column while keeping the order of the entries. The entry in row i and column j of the original matrix becomes the entry in row j and column i of the transpose, and the shape swaps from m by n to n by m.

This section develops the idea and connects it to the surrounding linear algebra.

- Identify rows of the original matrix as columns of the transpose
- Write the entry in a named position after transposing
- Recognise that the shape swaps

## Transpose rules

Transposing a sum distributes across the sum, but transposing a product reverses the order. The identity (AB)^T = B^T A^T matters because matrix multiplication is not commutative, and the double transpose returns the original matrix.

This section develops the idea and connects it to the surrounding linear algebra.

- Apply the transpose to a sum
- Apply the transpose to a product in the correct order
- Use the double transpose identity

## Symmetric matrices

A square matrix is symmetric when it equals its transpose. Symmetry forces entries mirrored across the main diagonal to match, so the condition can be checked by comparing one entry above the diagonal with its partner below it.

This section develops the idea and connects it to the surrounding linear algebra.

- State the condition for symmetry
- Test a small matrix for symmetry
- Connect symmetry to the transpose

## Theorem (the transpose reverses products)

For conformable matrices, $(AB)^{\mathsf T}=B^{\mathsf T}A^{\mathsf T}$, and $(A^{\mathsf T})^{\mathsf T}=A$.

## Proof

The $(i,j)$ entry of $(AB)^{\mathsf T}$ is $(AB)_{ji}=\sum_k a_{jk}b_{ki}$, which is the sum over $k$ of $(B^{\mathsf T})_{ik}(A^{\mathsf T})_{kj}$, the $(i,j)$ entry of $B^{\mathsf T}A^{\mathsf T}$. The double transpose identity is immediate from the definition $(A^{\mathsf T})_{ij}=a_{ji}$.

## Worked example

Take $A=\begin{pmatrix}1&2\\3&4\end{pmatrix}$, $B=\begin{pmatrix}0&1\\1&0\end{pmatrix}$.

**Step 1.** $AB=\begin{pmatrix}2&1\\4&3\end{pmatrix}$, so $(AB)^{\mathsf T}=\begin{pmatrix}2&4\\1&3\end{pmatrix}$.

**Step 2.** $B^{\mathsf T}=B$ and $A^{\mathsf T}=\begin{pmatrix}1&3\\2&4\end{pmatrix}$, so $B^{\mathsf T}A^{\mathsf T}=\begin{pmatrix}2&4\\1&3\end{pmatrix}$.

**Step 3.** The two agree.

**Answer.** $(AB)^{\mathsf T}=B^{\mathsf T}A^{\mathsf T}$ verified on this pair.

**Check.** The order matters: $A^{\mathsf T}B^{\mathsf T}=\begin{pmatrix}3&1\\4&2\end{pmatrix}$, which is different.

### Common mistake

Writing $(AB)^{\mathsf T}=A^{\mathsf T}B^{\mathsf T}$. The reversal is the whole content of the identity.
