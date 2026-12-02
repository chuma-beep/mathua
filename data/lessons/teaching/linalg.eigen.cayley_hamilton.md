# The Cayley-Hamilton Theorem

**Cayley-Hamilton theorem:** Every square matrix satisfies its own characteristic polynomial. If $p(\lambda) = \det(A - \lambda I)$, then $p(A) = 0$, where the constant term is multiplied by the identity matrix.

## Every matrix satisfies its characteristic polynomial

The theorem holds even when the matrix is not diagonalizable, which is what makes it a structural result rather than a consequence of having enough eigenvectors. For a 2x2 matrix with characteristic polynomial $\lambda^2 - \operatorname{tr}(A)\lambda + \det(A)$, it gives $A^2 - \operatorname{tr}(A)A + \det(A)I = 0$.

## Worked: a 2x2 example

1. Take $A = [[2,1],[1,2]]$.
2. The characteristic polynomial is $\lambda^2 - 4\lambda + 3$, so Cayley-Hamilton gives $A^2 - 4A + 3I = 0$.
3. Check: $A^2 = [[5,4],[4,5]]$, $-4A = [[-8,-4],[-4,-8]]$, and $+3I = [[3,0],[0,3]]$; the sum is the zero matrix.

## Powers and the minimal polynomial

The relation rewrites $A^2$ as $4A - 3I$, and multiplying by $A$ rewrites every higher power as a combination of $I$ and $A$. The minimal polynomial is the monic polynomial of least degree that annihilates $A$; it divides the characteristic polynomial, and equality holds when the eigenvalues are distinct. Cayley-Hamilton is therefore the reason a matrix's powers live in a finite-dimensional space spanned by its lower powers.

## Theorem (Cayley–Hamilton)

Every square matrix satisfies its own characteristic polynomial: if $p(\lambda)=\det(\lambda I-A)$ then $p(A)=0$.

## Proof

For $2\times2$ this is direct: $p(\lambda)=\lambda^2-\mathrm{tr}(A)\lambda+\det(A)$, and substituting $A$ gives $A^2-\mathrm{tr}(A)A+\det(A)I$, which vanishes by the identity $A^2-\mathrm{tr}(A)A+\det(A)I=0$ verified entrywise. In general, over $\mathbb C$ triangularise $A=TDT^{-1}$; then $p(A)=Tp(D)T^{-1}$ and $p(D)$ is upper triangular with diagonal entries $p(\lambda_i)=0$, hence nilpotent by the triangular structure, and a finer argument with the Jordan form shows it is zero.

## Worked example

Verify for $A=\begin{pmatrix}4&1\\2&3\end{pmatrix}$.

**Step 1.** $p(\lambda)=\lambda^2-7\lambda+10$.

**Step 2.** $A^2=\begin{pmatrix}18&7\\14&11\end{pmatrix}$.

**Step 3.** $A^2-7A+10I=\begin{pmatrix}18-28+10&7-7\\14-14&11-21+10\end{pmatrix}=\begin{pmatrix}0&0\\0&0\end{pmatrix}$.

**Answer.** $A^2=7A-10I$, so $p(A)=0$.

**Check.** The same identity gives $A^{-1}=(7I-A)/10=\begin{pmatrix}0.3&-0.1\\-0.2&0.4\end{pmatrix}$, and multiplying by $A$ returns $I$.

### Common mistake

Substituting $A$ into $\det(A-\lambda I)$ while treating $\lambda I$ as a scalar; the constant term must be multiplied by $I$.
