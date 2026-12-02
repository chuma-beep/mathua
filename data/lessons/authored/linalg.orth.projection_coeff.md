# Projection onto a vector

## Projecting a vector

The projection of a vector onto a direction is the part of it that lies along that direction, and the rest is perpendicular to it. Splitting a vector into those two parts is one of the most used operations in the subject.

The projection is a multiple of the direction vector, and the multiplier is the scalar the projection is described by.

## The formula

For a vector \(v\) and a direction \(u\), the scalar is

\[
c = \frac{v \cdot u}{u \cdot u},
\]

and the projection is \(cu\). The numerator measures how much of \(v\) points along \(u\) and the denominator corrects for the length of \(u\), which is why the direction only has to be non-zero rather than unit.

## What the coefficient means

The coefficient is the projection's length measured in units of the direction vector, so it is not the length itself unless the direction is a unit vector. That distinction is the usual error in a computation: a coefficient of three says the projection is three copies of the direction.

Choosing a unit direction removes the denominator, which is why orthonormal bases make projection arithmetic trivial.

## Theorem (Fourier coefficients and Parseval)

Let $q_1,\dots,q_k$ be orthonormal and $v$ in their span. Then $v=\sum_i c_iq_i$ with $c_i=\langle v,q_i\rangle$, and $\|v\|^2=\sum_i|c_i|^2$.

## Proof

Write $v=\sum_j c_jq_j$ and take the inner product with $q_i$: $\langle v,q_i\rangle=\sum_j c_j\langle q_j,q_i\rangle=c_i$ by orthonormality. For the norm, $\|v\|^2=\langle\sum c_jq_j,\sum c_iq_i\rangle=\sum_{i,j}c_j\overline{c_i}\delta_{ij}=\sum_i|c_i|^2$, all cross terms vanishing.

## Worked example

Express $v=(3,4)$ in the standard orthonormal basis of $\mathbb R^2$.

**Step 1.** $c_1=\langle v,(1,0)\rangle=3$ and $c_2=\langle v,(0,1)\rangle=4$.

**Step 2.** Parseval: $9+16=25=\|v\|^2$.

**Step 3.** In the rotated basis $q_1=(1,1)/\sqrt2$, $q_2=(1,-1)/\sqrt2$: $c_1=7/\sqrt2=4.9497$, $c_2=-1/\sqrt2=-0.7071$.

**Answer.** Coefficients $4.9497$ and $-0.7071$ in the rotated basis.

**Check.** $c_1^2+c_2^2=24.5+0.5=25$, matching $\|v\|^2$ again.

### Common mistake

Using non-orthonormal vectors in the coefficient formula. For a merely orthogonal basis the coefficient is $\langle v,q_i\rangle/\langle q_i,q_i\rangle$, and for a general basis a linear system is unavoidable.
