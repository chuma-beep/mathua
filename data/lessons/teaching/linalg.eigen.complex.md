# Complex Eigenvalues

## A rotation has no real eigenvector

A rotation in the plane generally has no real eigenvector, because no nonzero vector is mapped to a scalar multiple of itself. Its characteristic equation has a negative discriminant and therefore a conjugate pair of complex eigenvalues.

This section develops the idea and connects it to the surrounding linear algebra.

- Write the matrix of a quarter turn
- Solve the characteristic equation
- Interpret the missing real solution

## Complex conjugate pairs

For a real matrix the nonreal eigenvalues occur in conjugate pairs. If p + qi is an eigenvalue then p - qi is also an eigenvalue, and the corresponding eigenvectors are conjugates as well.

This section develops the idea and connects it to the surrounding linear algebra.

- Recognise conjugate eigenvalues of a real matrix
- Add and multiply a conjugate pair
- Read the trace and determinant from the pair

## Trace and determinant

The trace and determinant remain real even when the eigenvalues are complex. The trace is the sum of the pair and equals twice the real part, while the determinant is the product and equals the squared modulus of the pair.

This section develops the idea and connects it to the surrounding linear algebra.

- Use trace as the sum of eigenvalues
- Use determinant as the product of eigenvalues
- Recover a complex pair from trace and determinant

## Theorem (complex eigenvalues come in conjugate pairs for real matrices)

If $A$ is real and $Av=\lambda v$ with $\lambda\notin\mathbb R$, then $A\bar v=\bar\lambda\bar v$, so non-real eigenvalues occur in conjugate pairs with conjugate eigenvectors, and $A$ has a $2\times2$ rotation-scaling block in an appropriate real basis.

## Proof

Conjugating $Av=\lambda v$ and using that $A$ is real gives $A\bar v=\bar\lambda\bar v$. The pair $\{v,\bar v\}$ spans a real 2-dimensional invariant subspace in which $A$ acts as $\begin{pmatrix}a&-b\\b&a\end{pmatrix}$ when $\lambda=a+bi$, because that block has eigenvalues $a\pm bi$ and the same restriction as $A$.

## Worked example

$A=\begin{pmatrix}0&-1\\1&0\end{pmatrix}$.

**Step 1.** Characteristic polynomial $\lambda^2+1=0$, eigenvalues $\pm i$.

**Step 2.** For $\lambda=i$: $A-iI=\begin{pmatrix}-i&-1\\1&-i\end{pmatrix}$ kills $(1,-i)$.

**Step 3.** The matrix rotates the plane by $90^\circ$, consistent with eigenvalues on the unit circle and trace 0, determinant 1.

**Answer.** Eigenvalues $\pm i$ with eigenvectors $(1,\mp i)$.

**Check.** $\mathrm{tr}\,A=0= i+(-i)$ and $\det A=1=i\cdot(-i)$.

### Common mistake

Expecting real eigenvectors for a rotation, or forgetting that a real matrix cannot have a single non-real eigenvalue without its conjugate.
