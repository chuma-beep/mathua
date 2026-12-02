# The inverse of a two-by-two matrix

## The two-by-two formula

For a matrix with entries \(a\), \(b\), \(c\) and \(d\), the inverse is

\[
A^{-1} = \frac{1}{ad - bc}\begin{pmatrix} d & -b \\ -c & a \end{pmatrix}.
\]

The diagonal entries swap, the other two change sign, and the whole thing is divided by the determinant.

## Why the determinant divides

The determinant measures how much the matrix scales area. Its inverse has to undo that scaling, so it carries the reciprocal, and when the determinant is zero there is no scaling to undo because the matrix has collapsed the plane onto a line.

That is why a zero determinant means no inverse exists, and it is not a special case but the arithmetic of the formula failing to make sense.

## Inverses of larger matrices

For larger matrices there is no comparable formula to memorise: the inverse is found by row reduction, and the determinant is one of the numbers the process produces rather than something to divide by at the start.

The two-by-two case is worth knowing by hand because it appears constantly, and because the general method's behaviour is visible in it.

## Theorem (the 2x2 inverse)

For $A=\begin{pmatrix}a&b\\c&d\end{pmatrix}$ with $ad-bc\neq0$, $A^{-1}=\frac{1}{ad-bc}\begin{pmatrix}d&-b\\-c&a\end{pmatrix}$; if $ad-bc=0$ no inverse exists.

## Proof

Multiply out: $\begin{pmatrix}a&b\\c&d\end{pmatrix}\begin{pmatrix}d&-b\\-c&a\end{pmatrix}=(ad-bc)\begin{pmatrix}1&0\\0&1\end{pmatrix}$ by direct computation of the four entries. Dividing by the nonzero determinant gives a right inverse, and a square matrix with a right inverse is invertible. If the determinant vanishes the columns are dependent, so the image is at most one-dimensional and $A$ is not surjective.

## Worked example

Invert $A=\begin{pmatrix}4&7\\2&6\end{pmatrix}$.

**Step 1.** $\det=24-14=10$.

**Step 2.** $A^{-1}=\frac1{10}\begin{pmatrix}6&-7\\-2&4\end{pmatrix}$.

**Step 3.** Check the first column: $A(0.6,-0.2)^{\mathsf T}=(4\cdot0.6-7\cdot0.2,\,2\cdot0.6-6\cdot0.2)=(2.4-1.4,\,1.2-1.2)=(1,0)$.

**Answer.** $A^{-1}=\begin{pmatrix}0.6&-0.7\\-0.2&0.4\end{pmatrix}$.

**Check.** Row 2 times column 1 gives $2(0.6)+6(-0.2)=1.2-1.2=0$.

### Common mistake

Swapping $a$ and $d$ but also swapping $b$ and $c$ without the sign change; the off-diagonal entries must be negated and transposed relative to their original positions.
