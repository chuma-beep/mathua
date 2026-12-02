# Kernel principal components

Kernel principal components perform principal component analysis in a feature space without computing its coordinates. The eigenvectors of the centred Gram matrix supply the projections.

## Centring

The Gram matrix is centred by subtracting row means, column means and the grand mean. Without centring the components do not have zero mean in feature space.

## The eigenproblem

An \(n\)-point data set yields an \(n \times n\) eigenproblem. The number of non-zero eigenvalues is at most the feature dimension.

## Projection

A test point projects onto a component through kernel values against the training points. Each projection costs \(n\) kernel evaluations.

To check your understanding, subtract the row means, size the matrix and evaluate the kernels.

Kernel PCA finds nonlinear directions with a linear eigenproblem on the Gram matrix.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (kernel PCA diagonalises the centred Gram matrix)

Kernel PCA computes the centred Gram matrix $\tilde K=K-\mathbf 1_nK-K\mathbf 1_n+\mathbf 1_nK\mathbf 1_n$, where $\mathbf 1_n$ is the all-ones matrix divided by $n$, and takes its leading eigenvectors $\alpha$; the projection of a new point is $\sum_i\alpha_ik(x_i,x)$.

## Proof

In feature space PCA requires the eigenvectors of the covariance $\frac1n\sum_i\phi(x_i)\phi(x_i)^{\mathsf T}$, which lie in the span of the features. Writing an eigenvector as $\sum_i\alpha_i\phi(x_i)$ and multiplying by the covariance gives the eigenvalue problem $K\alpha=n\lambda\alpha$ for the uncentred Gram matrix; centring the features corresponds to the double-centring formula above.

## Worked example

**Step 1.** Three points in one dimension, $0,1,2$, RBF with $\gamma=1$.
**Step 2.** $K$ has rows $(1,0.6065,0.1353)$, $(0.6065,1,0.6065)$, $(0.1353,0.6065,1)$.
**Step 3.** After centring, the first eigenvector is proportional to $(1,0,-1)$, capturing the curvature that linear PCA cannot.

**Answer.** the first kernel component separates the two endpoints from the middle point.

**Check.** Linear PCA on these three points has only one nonzero component, so the second kernel component is genuinely new structure.

### Common mistake

forgetting to centre the Gram matrix; the first component then captures the mean of the features rather than the leading variance.
