# The generalized eigenvalue problem

The generalized problem \(Ax=\lambda Bx\) appears when a mass matrix or a constraint sits beside the operator. It reduces to a standard problem once \(B\) is factored.

## Cholesky reduction

When \(B\) is symmetric positive definite, write \(B=LL^{T}\) and solve the standard problem for \(L^{-1}AL^{-T}\). Symmetry is preserved.

## Singular B

If B is singular the pencil has infinite eigenvalues, one for each null direction. Those directions have no finite vibration frequency.

## Applications

Generalized problems arise from vibration analysis, constrained least squares and elliptic operators with weighted inner products.

To check your understanding, factor the mass matrix, find the null directions and recognise vibration analysis.

Factoring the second matrix turns a two-matrix problem back into a familiar one.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the generalized eigenproblem is a pencil)

For $A,B$ square with $B$ nonsingular, the generalized eigenvalues solve $\det(A-\lambda B)=0$; equivalently they are the eigenvalues of $B^{-1}A$, and when $B$ is symmetric positive definite they are real and the eigenvectors are $B$-orthogonal.

## Proof

Multiply $Ax=\lambda Bx$ by $B^{-1}$ to get $B^{-1}Ax=\lambda x$, so the generalized problem is an ordinary one for the nonsymmetric matrix $B^{-1}A$. When $B$ is positive definite it has a Cholesky factor $B=LL^{\mathsf T}$, and the substitution $y=L^{\mathsf T}x$ turns the pencil into the symmetric problem $L^{-1}AL^{-\mathsf T}y=\lambda y$, whose eigenvalues are real and whose eigenvectors are orthogonal in $y$, that is $B$-orthogonal in $x$.

## Worked example

**Step 1.** $A=\begin{pmatrix}2&0\\0&3\end{pmatrix}$, $B=\begin{pmatrix}2&0\\0&1\end{pmatrix}$.
**Step 2.** $\det(A-\lambda B)=(2-2\lambda)(3-\lambda)$.
**Step 3.** Eigenvalues $\lambda=1$ and $\lambda=3$, with eigenvectors $e_1$ and $e_2$.

**Answer.** $\lambda=1$ with $e_1$ and $\lambda=3$ with $e_2$.

**Check.** $Ae_1=(2,0)=1\cdot Be_1$ and $Ae_2=(0,3)=3\cdot Be_2$, both satisfied.

### Common mistake

inverting $B$ when it is only positive semidefinite; the pencil then has infinite eigenvalues and a direct inverse does not exist.
