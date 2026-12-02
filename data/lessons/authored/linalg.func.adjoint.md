# Adjoint maps

The adjoint of a linear map is defined by moving the map to the other side of an inner product. In coordinates it is the conjugate transpose.

## Definition

The adjoint T star satisfies the identity pairing Tx with y equals pairing x with T star y. Existence follows from the Riesz representation theorem.

## Matrix

With orthonormal bases the matrix of the adjoint is the conjugate transpose. Over the reals it is the transpose.

## Kernels

The kernel of the adjoint is the orthogonal complement of the image. This identity explains the four fundamental subspaces.

To check your understanding, move the map across, take the conjugate transpose and complement the image.

Adjoints convert questions about images into questions about kernels and back.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the adjoint exists and is unique)

For a linear $T:V\to W$ between finite-dimensional inner product spaces there is exactly one linear $T^*:W\to V$ with $\langle Tv,w\rangle_W=\langle v,T^*w\rangle_V$ for all $v,w$; in orthonormal coordinates, $[T^*]=\overline{[T]}^{\mathsf T}$.

## Proof

For fixed $w$, the map $v\mapsto\langle Tv,w\rangle$ is linear, so by the Riesz representation theorem it equals $\langle v,z\rangle$ for a unique $z$; define $T^*w=z$. Linearity in $w$ follows from uniqueness and the bilinearity of the inner product. For the matrix claim, take standard orthonormal bases: $\langle Tv,w\rangle=\sum_i (Tv)_i\overline{w_i}=\sum_{i,j}T_{ij}v_j\overline{w_i}=\sum_j v_j\overline{\sum_i \overline{T_{ij}}w_i}=\langle v,\overline{T}^{\mathsf T}w\rangle$.

## Worked example

Take $A=\begin{pmatrix}1&2\\3&4\end{pmatrix}$ and check $A^*=A^{\mathsf T}$.

**Step 1.** The transpose is $A^{\mathsf T}=\begin{pmatrix}1&3\\2&4\end{pmatrix}$, and with $v=(1,0)$, $w=(2,3)$ we have $Av=(1,3)$, so $\langle Av,w\rangle=2+9=11$.

**Step 2.** $A^{\mathsf T}w=(1\cdot2+3\cdot3,\ 2\cdot2+4\cdot3)=(11,16)$, so $\langle v,A^{\mathsf T}w\rangle=11$.

**Step 3.** The two values agree, which is the defining property of the adjoint.

**Answer.** $\langle Av,w\rangle=\langle v,A^{\mathsf T}w\rangle=11$.

**Check.** Row times column: $(A^{\mathsf T}w)_1=1\cdot2+3\cdot3=11$ and $(A^{\mathsf T}w)_2=2\cdot2+4\cdot3=16$; the first component matches $\langle Av,w\rangle$.

### Common mistake

Transposing without conjugating in the complex case, and preferring rows over columns when multiplying.
