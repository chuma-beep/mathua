# Quotient spaces

A quotient space collapses a subspace to a single point. Its elements are cosets, and its dimension is the codimension of the subspace.

## Cosets

Two vectors are equivalent when their difference lies in the subspace. Each coset is a translate of the subspace, and the quotient is the set of translates.

## Dimension

The quotient of an n-dimensional space by a k-dimensional subspace has dimension n minus k. The quotient map is linear and surjective.

## Isomorphism

The first isomorphism theorem identifies the quotient by a kernel with the image. Dimension counting then gives rank-nullity.

To check your understanding, form a coset, subtract dimensions and apply the first isomorphism theorem.

Quotients are how linear algebra forgets a subspace while keeping the rest of the structure.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the quotient space dimension)

For a subspace $U\subseteq V$, the quotient $V/U$ with the cosets $v+U$ is a vector space of dimension $\dim V-\dim U$, and the projection $\pi:V\to V/U$ has kernel $U$.

## Proof

Addition and scaling of cosets are well defined because $U$ is a subspace, and the axioms hold coset by coset. If $u_1,\dots,u_k$ is a basis of $U$ extended to $u_1,\dots,u_n$ of $V$, then $u_{k+1}+U,\dots,u_n+U$ are independent (a relation gives a vector of $U$ inside the span of the extension, forcing zero coefficients) and span (any $v$ differs from its projection by an element of $U$). Hence the dimension is $n-k$; the kernel statement is immediate from $v+U=U$.

## Worked example

Take $V=\mathbb R^3$ and $U=\mathrm{span}(0,0,1)$.

**Step 1.** Cosets are determined by the first two coordinates.

**Step 2.** The map $\mathbb R^3/U\to\mathbb R^2$, $(a,b,c)+U\mapsto(a,b)$, is a well-defined isomorphism.

**Step 3.** $3-1=2$.

**Answer.** $\mathbb R^3/U\cong\mathbb R^2$, realised by dropping the last coordinate.

**Check.** $(a,b,c)-(a,b,0)\in U$, and the map is linear and bijective.

### Common mistake

Treating $V/U$ as a subspace of $V$; it is a space of cosets, and only a complement gives an isomorphic subspace.
