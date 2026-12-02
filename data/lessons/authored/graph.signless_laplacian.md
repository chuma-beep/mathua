# The signless Laplacian

The signless Laplacian adds the adjacency to the degree matrix, and its smallest eigenvalue detects bipartiteness.

## The definition

The signless Laplacian is \(Q=D+A\). It is positive semidefinite, and its row sums are the degrees, so the all-ones vector is an eigenvector with eigenvalue zero only when the graph has no edges.

## The spectrum

The eigenvalues are nonnegative and sum to \(2m\), the total degree. The smallest eigenvalue is zero exactly when the graph has a bipartite component.

## Comparison

The Laplacian is \(D-A\) and the signless Laplacian is \(D+A\). For a bipartite graph the two spectra coincide after a diagonal sign change, which is why bipartiteness is visible in the smallest signless eigenvalue.

To check your understanding, add the adjacency, sum the eigenvalues and write both Laplacians.

Changing the sign of the adjacency changes which structures the smallest eigenvalue detects.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the signless Laplacian detects bipartiteness)

Let $Q=D+A$. Then $Q$ is positive semidefinite with $x^{\mathsf T}Qx=\sum_{ij\sim}(x_i+x_j)^2$, and the nullity of $Q$ equals the number of bipartite connected components; in particular $Q$ is singular if and only if some component is bipartite.

## Proof

The quadratic form identity shows positive semidefiniteness. A vector $x$ lies in the kernel exactly when $x_i=-x_j$ on every edge, which is possible on a connected component precisely when the graph is bipartite, the two sides carrying opposite signs; a non-bipartite component contains an odd cycle, and summing the relations around it forces $x_i=-x_i$, hence $x_i=0$ throughout.

## Worked example

**Step 1.** For $C_4$, $Q=D+A=2I+A$, with spectrum $4,2,0,2$.
**Step 2.** The kernel is spanned by $(1,-1,1,-1)$, the bipartition signs.
**Step 3.** For $C_5$ the same construction fails around the odd cycle, and $Q$ has spectrum $4,2.618,2.618,0.382,0.382$, all positive.

**Answer.** Nullity 1 for $C_4$ and 0 for $C_5$, exactly as bipartiteness predicts.

**Check.** For $C_4$, $Q(1,-1,1,-1)^{\mathsf T}=(2-1,2+1,2-1,2+1)$ with the signs flipped correctly gives $(1,-1,1,-1)$, that is eigenvalue 0.

### Common mistake

confusing $Q$ with $L$; the sign in front of $A$ is what turns the kernel into a bipartiteness test.
