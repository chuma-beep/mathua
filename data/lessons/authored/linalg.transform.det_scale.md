# Rotation-scaling matrices

## Rotation and scaling

A matrix of the form with equal diagonal entries and opposite off-diagonal entries is a rotation combined with a scaling: it turns every vector through the same angle and multiplies its length by the same factor.

That single shape covers both operations at once, which is why it is the standard example of a transformation that is not a pure rotation or a pure scaling.

## The determinant as a squared scale

Its determinant is the sum of the two squared entries, which is the square of the scaling factor. A determinant of the sum of squares can never be negative, and that is a property of rotations: they never reverse orientation, so the signed area they scale cannot change sign.

A pure rotation has a determinant of one, which is the case where the scaling factor is one.

## When the determinant is zero

Since the determinant is a sum of squares, it is zero only when both entries are zero, in which case the matrix sends everything to the origin. So a matrix of this shape is either invertible or the zero matrix, with nothing in between.

That is a useful thing to notice: for the shapes that represent a geometric operation, the algebra of the determinant says something about the geometry directly.

## Theorem (determinant as volume scaling)

For a linear map $T$ on $\mathbb R^n$ with matrix $A$, the volume of $T(S)$ equals $|\det A|$ times the volume of $S$, and the sign of $\det A$ records whether orientation is preserved.

## Proof

Any region is approximated by small parallelepipeds, and $T$ maps the unit cube to the parallelepiped spanned by the columns of $A$, whose volume is $|\det A|$ by the Gram determinant identity $\det(A^{\mathsf T}A)=(\det A)^2$ together with the fact that the volume of a parallelepiped is the square root of the Gram determinant. Linearity extends the scaling to unions of cubes, and a limiting argument to measurable sets. Orientation is the sign because the determinant changes sign exactly under an odd permutation of the columns.

## Worked example

Compare a shear and a scaling on the unit square.

**Step 1.** Shear $A=\begin{pmatrix}1&2\\0&1\end{pmatrix}$: $\det A=1$, so area is preserved; the square becomes a parallelogram with base 1 and height 1.

**Step 2.** Scaling $B=\mathrm{diag}(2,3)$: $\det B=6$, so area $1$ becomes $6$.

**Step 3.** Reflection $C=\mathrm{diag}(-1,1)$: $\det C=-1$, area preserved but orientation reversed.

**Answer.** Shears and rotations preserve area, dilations multiply it, reflections flip orientation.

**Check.** Shoelace on the sheared vertices $(0,0),(1,0),(3,1),(2,1)$ gives $\tfrac12|0+1+2+0-(0+0+2+2)|=1$, matching $|\det A|$.

### Common mistake

Reading $|\det A|$ as an area for a non-square matrix. For $A\in\mathbb R^{m\times n}$ the factor is the product of singular values, and the determinant is defined only when $m=n$.
