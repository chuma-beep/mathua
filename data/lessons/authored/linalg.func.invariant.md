# Invariant subspaces

A subspace is invariant under a linear map when the map sends it into itself. Invariant subspaces are the pieces from which a map is assembled.

## Restriction

An invariant subspace lets the map be restricted to it. The restriction is again linear, and its matrix is a diagonal block of the full matrix.

## Eigenlines

A one-dimensional invariant subspace is spanned by an eigenvector. Invariant subspaces generalise eigenspaces to higher dimension.

## Irreducibility

A map is irreducible on a subspace when no proper nonzero invariant subspace exists. Over the complex numbers every map has an eigenline, so irreducible pieces are one-dimensional.

To check your understanding, restrict the map, identify an eigenvector and rule out proper pieces.

Finding invariant subspaces is the first step toward block diagonalisation.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (invariant subspaces give block triangular matrices)

If $U$ is $T$-invariant, meaning $T(U)\subseteq U$, then in a basis adapted to $U$ the matrix of $T$ is block upper triangular $\begin{pmatrix}A&B\\0&C\end{pmatrix}$, and the characteristic polynomial factors as $\chi_T=\chi_{T|_U}\chi_{T|_{V/U}}$.

## Proof

Let $u_1,\dots,u_k$ be a basis of $U$ and extend to a basis of $V$. Invariance makes the first $k$ columns have zeros below the $k$-th row, giving the block form. Expanding the determinant of $tI-[T]$ along the block structure, or applying the Leibniz formula with the zero block, gives $\det(tI-A)\det(tI-C)$.

## Worked example

Take $A=\begin{pmatrix}2&1\\0&3\end{pmatrix}$ and $U=\mathrm{span}(1,0)$.

**Step 1.** $A(1,0)=(2,0)\in U$, so $U$ is invariant.

**Step 2.** In the adapted basis the matrix is already block triangular with $A=2$ and $C=3$.

**Step 3.** $\chi_A=(t-2)(t-3)$, matching the eigenvalue list.

**Answer.** $U$ is invariant and $\chi_A=(t-2)(t-3)$.

**Check.** The eigenvalues of the restriction and the quotient are 2 and 3, whose product is the determinant 6.

### Common mistake

Testing invariance with a single vector when the subspace needs several: one image inside $U$ does not imply all are.
