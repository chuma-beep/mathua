# Gauss-Jordan elimination

Gauss-Jordan elimination reduces an augmented matrix to reduced row echelon form, so the solution is read directly from the last column.

## The augmented matrix

Write each equation as a row, with the constants in an extra column. Row operations preserve the solution set.

The goal is a pivot of 1 in each variable column and zeros elsewhere in that column.

A row swap is a valid operation and may be needed to bring a nonzero entry into the pivot position.

## Elimination and back substitution

Gauss-Jordan elimination removes variables both above and below each pivot. The result needs no separate back substitution.

The determinant is the product of the pivots before normalization, with a sign change for each row swap.

The extra work above the pivots is what distinguishes Gauss-Jordan from ordinary Gaussian elimination.

## Singular systems

A zero pivot with a nonzero constant in its row means the system is inconsistent. A zero row of zeros means infinitely many solutions.

The coefficient determinant is zero exactly when the system does not have a unique solution.

A nearly zero pivot can cause instability even when the matrix is not exactly singular.

## Theorem (Gauss-Jordan elimination produces the inverse directly)

Reducing $[A\mid I]$ to $[I\mid A^{-1}]$ by row operations solves $n$ systems at once and costs about $n^3$ flops, versus $\frac23n^3$ for LU plus $n$ triangular solves.

## Proof

Each row operation is left multiplication by an invertible elementary matrix. When the left block has become the identity the accumulated product $E$ satisfies $EA=I$, so $E=A^{-1}$, and the right block, which started as $I$, has become $E$. Applying the same operations to all $n$ right-hand sides simultaneously is exactly what solving $AX=I$ means.

## Worked example

**Step 1.** $A=\begin{pmatrix}2&1\\1&1\end{pmatrix}$, augmented with $I$.
**Step 2.** $R_1- R_2$ gives $(1,0\mid1,-1)$; then $R_2-R_1$ gives $(0,1\mid-1,2)$.
**Step 3.** $A^{-1}=\begin{pmatrix}1&-1\\-1&2\end{pmatrix}$.

**Answer.** $A^{-1}=\begin{pmatrix}1&-1\\-1&2\end{pmatrix}$.

**Check.** Multiplying: first column $(2-1,\,1-2)=(1,0)$ and second $(-2+2,\,-1+4)=(0,1)$.

### Common mistake

using Gauss-Jordan to solve many right-hand sides when an LU factorisation would be cheaper and equally accurate.
