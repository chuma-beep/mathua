# Givens rotations

A Givens rotation rotates a plane by an angle with a prescribed cosine and sine. It is used to introduce zeros one entry at a time.

## Rotation matrix

A 2x2 Givens rotation has cosine c and sine s on the diagonal and minus s and s off the diagonal. Its determinant is c squared plus s squared, which is 1. The matrix is orthogonal.

## Scaling the matrix

Multiplying the rotation by a common denominator clears the fractions. The (2,1) entry becomes the sine numerator. Scaling does not change the rotation, only the representation.

## Rotating a vector

The first component of G times (x,y) is c x minus s y. Multiplying by the common denominator clears the fraction. The result is an integer when the data are chosen from a Pythagorean triple.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (Givens rotations)

For a vector $(a,b)$ with $r=\sqrt{a^2+b^2}$, the rotation $G=\begin{pmatrix}c&s\\-s&c\end{pmatrix}$ with $c=a/r$, $s=b/r$ is orthogonal, has determinant one, and sends $(a,b)$ to $(r,0)$.

## Proof

$G(a,b)^{\mathsf T}=(ca+sb,\,-sa+cb)^{\mathsf T}=(a^2/r+b^2/r,\,-ba/r+ab/r)^{\mathsf T}=(r,0)^{\mathsf T}$. Orthogonality follows from $c^2+s^2=1$ and the determinant is $c^2+s^2=1$, so lengths and orientation are preserved.

## Worked example

Zero the second entry of $(3,4)$.

**Step 1.** $r=5$, $c=0.6$, $s=0.8$.

**Step 2.** $G=\begin{pmatrix}0.6&0.8\\-0.8&0.6\end{pmatrix}$.

**Step 3.** $G(3,4)^{\mathsf T}=(1.8+3.2,\,-2.4+2.4)^{\mathsf T}=(5,0)^{\mathsf T}$.

**Answer.** $G$ with $c=0.6$, $s=0.8$ maps $(3,4)$ to $(5,0)$.

**Check.** $\det G=0.36+0.64=1$ and the norm is preserved: $25=25$.

### Common mistake

Using $c=b/r$ and $s=a/r$, which rotates the wrong way and produces $(0,-r)$ or $(0,r)$ with a sign error; the pair must satisfy $ca+sb=r$.
