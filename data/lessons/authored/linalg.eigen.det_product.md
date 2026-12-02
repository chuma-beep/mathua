# The determinant as a product of eigenvalues

## The determinant

The determinant measures the factor by which a matrix scales signed area, and it is computed from the entries by the cofactor expansion or the row-reduction rules.

It equals the product of the eigenvalues, counting multiplicity, which is the second of the two invariants a matrix carries.

## Why it is the product

The characteristic polynomial has the determinant as its constant term, with a sign, and the constant term of a polynomial is the product of its roots up to the leading coefficient. Setting the two readings against each other gives the identity.

For a triangular matrix the entries on the diagonal are the eigenvalues, so the product is immediate: the determinant is the product of the diagonal entries.

## Both invariants together

The trace gives the sum of the eigenvalues and the determinant their product, so for a two-by-two matrix the pair determines them completely. Knowing one eigenvalue and either invariant gives the other, which is why questions about a single unknown eigenvalue are usually one subtraction or one division.

A determinant of zero says one eigenvalue is zero, which means the matrix collapses a direction, which is the same fact as it having no inverse.

## Theorem (determinant as the product of eigenvalues)

For any square matrix, $\det A=\prod_i\lambda_i$ and $\det(A^k)=\prod_i\lambda_i^k$. In particular a matrix is singular exactly when 0 is an eigenvalue.

## Proof

The constant term of $\det(\lambda I-A)$ is $\det(-A)=(-1)^n\det A$ and also $(-1)^n\prod\lambda_i$. Dividing by $(-1)^n$ gives the product formula. For powers, the eigenvalues of $A^k$ are $\lambda_i^k$ because $Av=\lambda v$ implies $A^kv=\lambda^kv$, and a triangularisation shows there are no others; the product formula then applies.

## Worked example

For the upper triangular matrix $A=\begin{pmatrix}1&2&3\\0&2&4\\0&0&3\end{pmatrix}$.

**Step 1.** A triangular matrix has its eigenvalues on the diagonal: $1,2,3$.

**Step 2.** $\det A=1\cdot2\cdot3=6$ by the same triangularity.

**Step 3.** $\det(A^2)=6^2=36$ and the eigenvalues of $A^2$ are $1,4,9$, whose product is 36.

**Answer.** $\det A=6=\prod\lambda_i$.

**Check.** Cofactor expansion along row 1 confirms $1(6)-2(0)+3(0)=6$.

### Common mistake

Multiplying only the distinct eigenvalues, or expecting the determinant of a sum to be the sum of determinants.
