# Eigenvalue interlacing

Deleting a vertex interlaces the adjacency eigenvalues, which bounds how far one deletion can move the spectrum.

## Cauchy interlacing

If \(H\) is obtained from \(G\) by deleting a vertex, the adjacency eigenvalues interlace: \(\lambda_1(G)\ge\lambda_1(H)\ge\lambda_2(G)\ge\cdots\). Each eigenvalue of the subgraph is trapped between two consecutive eigenvalues of the larger graph.

## Repeated deletion

Deleting \(k\) vertices leaves the eigenvalues interlaced between the eigenvalues of the original graph shifted by at most \(k\). The \(i\)-th eigenvalue of the subgraph lies between \(\lambda_i(G)\) and \(\lambda_{i+k}(G)\).

## Consequences

Interlacing bounds the spectral radius of an induced subgraph by that of the whole graph. It also shows that the largest eigenvalue of a proper induced subgraph is strictly smaller when the graph is connected and the eigenvector has no zero entries.

To check your understanding, delete one vertex, delete \(k\) vertices and bound a subgraph radius.

A subgraph cannot have an eigenvalue outside the interval set by its parent, and the ordering is rigid.

## Theorem (eigenvalue interlacing)

If $H$ is obtained from $G$ by deleting a vertex, then the eigenvalues of $A_H$ interlace those of $A_G$: $\lambda_1\ge\mu_1\ge\lambda_2\ge\mu_2\ge\cdots$. The same holds for any principal submatrix, and for $L$ versus $L_H$.

## Proof

$A_H$ is the compression of $A_G$ to the coordinate subspace of the remaining vertices. For a symmetric matrix, Cauchy interlacing says the eigenvalues of a compression interlace those of the full matrix: write the full matrix in a basis beginning with an orthonormal basis of the subspace, and apply the min-max characterisation of eigenvalues to the nested subspaces.

## Worked example

**Step 1.** $K_4$ has spectrum $3,-1,-1,-1$.
**Step 2.** Delete a vertex: $K_3$ has spectrum $2,-1,-1$.
**Step 3.** The chain $3\ge2\ge-1\ge-1\ge-1\ge-1$ holds, with the deleted eigenvalue being $-1$.

**Answer.** The spectra interlace with $\mu=(2,-1,-1)$ squeezed between the $\lambda$ values.

**Check.** Deleting a second vertex gives $K_2$ with spectrum $1,-1$, still interlacing $2\ge1\ge-1\ge-1$.

### Common mistake

expecting a deleted eigenvalue to be an eigenvalue of the smaller graph; the eigenvalues shift and only the ordering is constrained.
