# The Invertible Matrix Theorem

## Equivalent conditions

The invertible matrix theorem collects many statements that are all true together for a square matrix. Invertibility, a nonzero determinant, full rank, a pivot in every row, and a trivial null space are different ways to describe the same property.

This section develops the idea and connects it to the surrounding linear algebra.

- List conditions equivalent to invertibility
- Translate between rank and nullity statements
- Recognise the unique-solution condition

## Rank and pivots

Row reduction reveals whether a square matrix is invertible. An n by n matrix needs n pivots, one in every row and column. A missing pivot leaves a free variable, so the homogeneous system has a nontrivial solution and the matrix cannot be inverted.

This section develops the idea and connects it to the surrounding linear algebra.

- Count pivots for an invertible matrix
- Relate free variables to failure of invertibility
- Use row reduction to decide invertibility

## Determinants and invertibility

The determinant gives a quick test for small matrices. A nonzero determinant means the matrix is invertible, while a zero determinant means it is singular. The test agrees with the pivot count and with the rank condition, which is the point of the theorem.

This section develops the idea and connects it to the surrounding linear algebra.

- Connect a nonzero determinant to invertibility
- Read the determinant of a singular matrix
- Choose the fastest test for a small matrix

## Theorem (equivalent conditions for invertibility)

For an $n\times n$ matrix $A$ the following are equivalent: $A$ is invertible; $\det A\ne0$; $\mathrm{rank}(A)=n$; the null space of $A$ is $\{0\}$; the columns of $A$ form a basis of $\mathbb R^n$; the system $Ax=b$ has a unique solution for every $b$.

## Proof

If $A$ is invertible and $Ax=0$, then $x=A^{-1}0=0$, so the null space is trivial; by rank–nullity the rank is $n$, so the columns span and are independent, hence form a basis, and $Ax=b$ has the unique solution $A^{-1}b$. Conversely a trivial null space makes the columns independent, hence a basis, so the linear map is a bijection with a linear inverse $A^{-1}$; and $\det A\ne0$ is equivalent to the columns being independent by multiplicativity of the determinant.

## Worked example

Invert $A=\begin{pmatrix}2&1\\1&1\end{pmatrix}$.

**Step 1.** $\det A=2-1=1\ne0$, so the inverse exists.

**Step 2.** $A^{-1}=\frac{1}{1}\begin{pmatrix}1&-1\\-1&2\end{pmatrix}$.

**Step 3.** $AA^{-1}=\begin{pmatrix}2-1&-2+2\\1-1&-1+2\end{pmatrix}=\begin{pmatrix}1&0\\0&1\end{pmatrix}$.

**Answer.** $A^{-1}=\begin{pmatrix}1&-1\\-1&2\end{pmatrix}$.

**Check.** Solving $Ax=(3,2)$ gives $x=(1,1)$, and $A^{-1}(3,2)=(1,1)$.

### Common mistake

Concluding invertibility from a nonzero determinant computed with a sign error, or inverting a matrix whose columns are dependent. Check the product $AA^{-1}=I$ as the final test.
