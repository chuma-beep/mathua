# Similar Matrices

## The similarity relation

Two square matrices A and B are similar when B = P inverse A P for some invertible matrix P. The matrix P represents a change of basis, so similar matrices describe the same linear transformation in different coordinate systems.

This section develops the idea and connects it to the surrounding linear algebra.

- Write the similarity equation
- Check that similarity uses an invertible change of basis
- Recognise similarity as an equivalence relation

## Invariants under similarity

Similar matrices share eigenvalues, trace, determinant, and characteristic polynomial. These quantities are invariants of the underlying transformation, which is why they can be computed from whichever representative is easiest to work with.

This section develops the idea and connects it to the surrounding linear algebra.

- Compare traces of similar matrices
- Compare determinants of similar matrices
- Compare characteristic polynomials

## Diagonalisation as similarity

Diagonalisation is the special case where the similar matrix is diagonal. A matrix is diagonalisable exactly when it has enough independent eigenvectors to form a basis, and the diagonal entries of the resulting matrix are its eigenvalues.

This section develops the idea and connects it to the surrounding linear algebra.

- Express diagonalisation as similarity
- Identify the diagonal entries as eigenvalues
- Decide when a matrix is similar to a diagonal matrix

## Theorem (similar matrices share the characteristic polynomial)

If $B=P^{-1}AP$ then $\det(B-\lambda I)=\det(A-\lambda I)$, so similar matrices have the same eigenvalues, trace and determinant.

## Proof

$B-\lambda I=P^{-1}AP-\lambda P^{-1}P=P^{-1}(A-\lambda I)P$. Taking determinants and using multiplicativity, $\det(B-\lambda I)=\det(P^{-1})\det(A-\lambda I)\det(P)=\det(A-\lambda I)$ since $\det(P^{-1})\det(P)=1$. Equality of the polynomials gives equal roots, and comparing coefficients gives equal trace and determinant.

## Worked example

Take $A=\begin{pmatrix}2&1\\0&3\end{pmatrix}$ and $P=\begin{pmatrix}1&1\\0&1\end{pmatrix}$.

**Step 1.** $P^{-1}=\begin{pmatrix}1&-1\\0&1\end{pmatrix}$.

**Step 2.** $B=P^{-1}AP=\begin{pmatrix}1&-1\\0&1\end{pmatrix}\begin{pmatrix}2&1\\0&3\end{pmatrix}\begin{pmatrix}1&1\\0&1\end{pmatrix}=\begin{pmatrix}2&0\\0&3\end{pmatrix}$.

**Step 3.** Both have characteristic polynomial $(\lambda-2)(\lambda-3)$.

**Answer.** $B$ is similar to $A$ and shares eigenvalues 2 and 3, trace 5 and determinant 6.

**Check.** $\mathrm{tr}\,B=2+3=5=\mathrm{tr}\,A$ and $\det B=6=\det A$.

### Common mistake

Assuming similar matrices are equal, or that any two matrices with the same eigenvalues are similar. $\begin{pmatrix}2&1\\0&2\end{pmatrix}$ and $\begin{pmatrix}2&0\\0&2\end{pmatrix}$ share the eigenvalue 2 but are not similar.
