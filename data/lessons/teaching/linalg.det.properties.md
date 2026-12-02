# Properties of Determinants

## Scaling and products

Determinants respond predictably to row operations. Adding a multiple of one row to another leaves the determinant unchanged, swapping two rows changes its sign, and scaling a single row by k multiplies the determinant by k. Scaling the whole n by n matrix by k multiplies the determinant by k raised to n.

This section develops the idea and connects it to the surrounding linear algebra.

- Track the effect of scaling one row
- Use the product rule for determinants
- Count the dimension exponent when a whole matrix is scaled

## Determinants of inverses

The determinant is multiplicative, so det(AB) = det(A)det(B) for square matrices of the same size. This rule extends to products of several matrices and explains why an inverse has determinant equal to the reciprocal of the original determinant.

This section develops the idea and connects it to the surrounding linear algebra.

- Relate the determinant of an inverse to the original determinant
- Recognise a nonzero determinant as invertibility
- Compute a determinant from known factors

## Singular matrices

A square matrix has determinant zero exactly when its rows or columns are linearly dependent. In that case the matrix is singular and cannot be inverted. A repeated row, a zero row, or a column that is a multiple of another all force the determinant to vanish.

This section develops the idea and connects it to the surrounding linear algebra.

- Detect a zero determinant
- Connect a repeated row to singularity
- Use singularity in a solving argument

## Theorem (multiplicativity and invariance)

For square matrices of the same size, $\det(AB)=\det A\det B$, $\det A^{\mathsf T}=\det A$, swapping two rows negates the determinant, and adding a multiple of one row to another leaves it unchanged.

## Proof

Each statement follows from the characterisation of the determinant as the unique alternating multilinear function of the rows normalised at the identity: the transpose statement holds because the determinant can be expanded along rows or columns, and multiplicativity follows by writing $AB$ as $A$ applied to the rows of $B$, so the determinant scales by $\det A$ times the determinant of $B$. Row swaps and additions are the elementary operations whose effect on the alternating form is sign change and no change respectively.

## Worked example

Let $A=\begin{pmatrix}2&0\\0&1\end{pmatrix}$ and $B=\begin{pmatrix}3&0\\0&1\end{pmatrix}$.

**Step 1.** $\det A=2$, $\det B=3$.

**Step 2.** $AB=\begin{pmatrix}6&0\\0&1\end{pmatrix}$, so $\det(AB)=6$.

**Step 3.** And $2\cdot3=6$, as predicted.

**Answer.** $\det(AB)=6=\det A\det B$.

**Check.** $\det A^{\mathsf T}=2=\det A$, and swapping the rows of $A$ gives determinant $-2$.

### Common mistake

Assuming $\det(A+B)=\det A+\det B$. It is false: here $A+B=\begin{pmatrix}5&0\\0&2\end{pmatrix}$ has determinant 10, not $2+3=5$.
