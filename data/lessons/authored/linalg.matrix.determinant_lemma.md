# The matrix determinant lemma

The matrix determinant lemma updates a determinant after adding a rank-one term. It reduces a large determinant to a scalar correction.

## The lemma

For an invertible A, the determinant of A plus u v transpose is det A times 1 plus v transpose A inverse u. The scalar v transpose A inverse u is the only new quantity. The lemma is the rank-one case of the Weinstein-Aronszajn identity.

## Determinant update

Compute the scalar first and then multiply by the original determinant. The result can be zero even when A is invertible. A zero result means the rank-one update destroyed invertibility.

## Change in determinant

The change in the determinant is det A times the scalar. This is often easier to read than the new determinant itself. It separates the effect of the update from the size of the original matrix.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (matrix determinant lemma)

For invertible $A$ and column vectors $u,v$, $\det(A+uv^{\mathsf T})=\det(A)\bigl(1+v^{\mathsf T}A^{-1}u\bigr)$.

## Proof

Write $A+uv^{\mathsf T}=A(I+A^{-1}uv^{\mathsf T})$. The matrix $I+A^{-1}uv^{\mathsf T}$ has eigenvalue 1 on the hyperplane orthogonal to $v$ and eigenvalue $1+v^{\mathsf T}A^{-1}u$ on the line spanned by $A^{-1}u$, since $(I+A^{-1}uv^{\mathsf T})A^{-1}u=A^{-1}u(1+v^{\mathsf T}A^{-1}u)$. Multiplying eigenvalues and using multiplicativity gives the formula.

## Worked example

Take $A=I_2$, $u=(1,2)$, $v=(3,4)$.

**Step 1.** $uv^{\mathsf T}=\begin{pmatrix}3&4\\6&8\end{pmatrix}$, so $A+uv^{\mathsf T}=\begin{pmatrix}4&4\\6&9\end{pmatrix}$.

**Step 2.** $\det=36-24=12$ directly.

**Step 3.** The lemma predicts $1\cdot(1+v\cdot u)=1+3+8=12$.

**Answer.** $\det(A+uv^{\mathsf T})=12$.

**Check.** Both routes agree, and $v^{\mathsf T}A^{-1}u=v\cdot u=11$.

### Common mistake

Using $u^{\mathsf T}v$ in place of $v^{\mathsf T}A^{-1}u$, or applying the lemma when $A$ is singular without the adjugate form.
