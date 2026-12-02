# Schur complements

A Schur complement eliminates one block of a matrix. For a 2x2 block matrix with a scalar first block, it is d minus c a inverse b.

## The Schur complement

Partition a matrix into blocks A, B, C and D. The Schur complement of A is D minus C A inverse B. It is the block analogue of eliminating a variable. When A is the scalar a, the formula reduces to d minus c b over a.

## Determinant

The determinant of the full block matrix is the determinant of A times the determinant of its Schur complement. For a 1x1 block this is a times d minus c b over a. The product simplifies to the usual 2x2 determinant.

## Invertibility

The block matrix is invertible exactly when A is invertible and the Schur complement is nonzero. A zero Schur complement signals a dependency between the blocks. This criterion is the block version of a zero determinant.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (the Schur complement determinant identity)

For a block matrix $M=\begin{pmatrix}A&B\\C&D\end{pmatrix}$ with $A$ invertible, the Schur complement is $S=D-CA^{-1}B$ and
$$\det M=\det A\cdot\det S.$$
If $M$ is symmetric positive definite then so are $A$ and $S$.

## Proof

Factor $M=\begin{pmatrix}I&0\\ CA^{-1}&I\end{pmatrix}\begin{pmatrix}A&0\\0&S\end{pmatrix}\begin{pmatrix}I&A^{-1}B\\0&I\end{pmatrix}$, verified by block multiplication using $D=CA^{-1}B+S$. The determinants of the first and third factors are 1 (unit triangular blocks), so taking determinants gives $\det M=\det A\det S$. For positivity, $x^{\mathsf T}Ax>0$ follows from testing vectors with zero second block, and $y^{\mathsf T}Sy>0$ from testing vectors with second block $y$ and first block $-A^{-1}By$.

## Worked example

Take $M=\begin{pmatrix}4&2\\2&3\end{pmatrix}$.

**Step 1.** $A=(4)$, $B=(2)$, $C=(2)$, $D=(3)$.

**Step 2.** $S=3-2\cdot\tfrac14\cdot2=3-1=2$.

**Step 3.** $\det A\cdot\det S=4\cdot2=8$, and $\det M=12-4=8$.

**Answer.** $S=2$ and $\det M=8$.

**Check.** The eigenvalues $5.5616$ and $1.4384$ are positive, so $M$ is positive definite and $S=2>0$ as the theorem predicts.

### Common mistake

Using $D-BA^{-1}C$ interchangeably with $D-CA^{-1}B$; only the latter gives the determinant identity for this ordering of the blocks.
