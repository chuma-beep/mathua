# Elementary matrices

Elementary matrices encode a single row operation. Multiplying by one performs that operation on another matrix.

## Row operations as matrices

An elementary matrix is the identity with one row operation applied. Adding a multiple of one row to another produces an entry below or above the diagonal. Swapping rows or scaling a row gives the other two types.

## Determinants

A row-addition elementary matrix has determinant 1. A row swap has determinant minus 1. A row scaling by k has determinant k, which is why the determinant tracks the volume change.

## Inverses and entries

The inverse of a row-addition matrix adds the opposite multiple. The inverse of a swap is the same swap. Entries of the elementary matrix record the operation directly.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (elementary matrices perform row operations)

Left multiplication by an elementary matrix performs one row operation: swapping rows $i,j$, multiplying row $i$ by $c\neq0$, or adding $c$ times row $j$ to row $i$. The determinant is $-1$, $c$, and $1$ respectively.

## Proof

An elementary matrix $E$ is the identity with that one operation applied to its own rows. Then $(EA)_{i\cdot}=\sum_k E_{ik}A_{k\cdot}$, and because $E$ has a single nonzero entry in each of the affected rows the sum reduces to the intended combination of rows of $A$. The determinant values follow from multilinearity and antisymmetry: a swap flips the sign, scaling one row scales the determinant, and adding a multiple of another row leaves it unchanged.

## Worked example

Let $A=\begin{pmatrix}1&2\\3&4\end{pmatrix}$ and add $2$ times row 1 to row 2.

**Step 1.** $E=\begin{pmatrix}1&0\\2&1\end{pmatrix}$.

**Step 2.** $EA=\begin{pmatrix}1&2\\2+3&4+4\end{pmatrix}=\begin{pmatrix}1&2\\5&8\end{pmatrix}$.

**Step 3.** $\det E=1$, so $\det(EA)=\det A=-2$.

**Answer.** $\begin{pmatrix}1&2\\5&8\end{pmatrix}$ with determinant $-2$.

**Check.** Direct computation: $1\cdot8-2\cdot5=-2$, unchanged.

### Common mistake

Multiplying on the right, which performs a column operation, not the row operation measured by the determinant in this form.
