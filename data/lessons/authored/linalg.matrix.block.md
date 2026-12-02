# Block matrices

A block matrix treats smaller matrices as entries. Block multiplication and block determinants follow the usual rules when the block sizes match.

## Block-diagonal determinant

A block-diagonal matrix has square blocks on the diagonal and zeros elsewhere. Its determinant is the product of the block determinants. This rule turns a large determinant into smaller ones.

## Trace

The trace of a block matrix is the sum of the traces of its diagonal blocks. Off-diagonal blocks do not contribute. The rule holds for any square block partition.

## Block multiplication

Multiply block matrices as if the blocks were scalars, provided the inner dimensions match. The (1,1) block of M squared is A squared when M is block diagonal. The off-diagonal zero blocks stay zero.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (block multiplication)

If the partitions of $A$ and $B$ are conformable, meaning the column split of $A$ matches the row split of $B$, then the product $AB$ is computed block by block: $(AB)_{ij}=\sum_k A_{ik}B_{kj}$ with each product an ordinary matrix product.

## Proof

The $(i,j)$ block of $AB$ consists of entries whose row index lies in block row $i$ and column index in block column $j$. Summing over the intermediate index runs through each block column $k$, and within a fixed $k$ the sum is exactly the matrix product of the corresponding blocks. Since matrix multiplication is associative and additive entrywise, regrouping the sum by $k$ is legitimate.

## Worked example

Multiply $A=\operatorname{diag}(A_1,A_2)$ with $A_1=\begin{pmatrix}1&2\\3&4\end{pmatrix}$, $A_2=(2)$ by $B=\operatorname{diag}(I_2,(3))$.

**Step 1.** Both matrices are block diagonal with the same partition, so the product is block diagonal with blocks $A_1I_2$ and $A_2\cdot3$.

**Step 2.** $A_1I_2=A_1=\begin{pmatrix}1&2\\3&4\end{pmatrix}$.

**Step 3.** $2\cdot3=6$, so the second block is $(6)$.

**Answer.** $\begin{pmatrix}1&2&0\\3&4&0\\0&0&6\end{pmatrix}$.

**Check.** Multiplying entrywise confirms the off-diagonal block is zero because both operands have zeros there, and the diagonal blocks are correct.

### Common mistake

Splitting $A$ and $B$ at incompatible indices, which makes the block sum meaningless even though the full product exists.
