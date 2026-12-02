# The kernel trick

## From inner products to kernels

The dual form of the support vector machine depends on the training data only through inner products between pairs of points. A kernel replaces that inner product with a similarity function computed without explicitly building the transformed feature vector.

This allows a linear method to act in a high-dimensional feature space while the computational cost stays at the cost of evaluating the kernel on the original inputs.

## Common kernels

The polynomial kernel adds a constant and raises the inner product to a power. The radial basis function kernel depends on the squared distance between points and a bandwidth, giving large similarity to nearby points and small similarity to distant ones.

A valid kernel corresponds to an inner product in some feature space. The kernel matrix must be symmetric and positive semidefinite, which is the condition checked by Mercer's theorem.

## Kernel matrices

For n training points the kernel matrix has one entry for every ordered pair, so it contains n squared entries. Symmetry means only the diagonal and one triangle need to be computed, giving n times n plus one divided by two distinct values.

Kernel methods scale poorly when n is very large because the matrix grows quadratically, which is why approximations such as random features and the Nystrom method are used in practice.

## Theorem (the kernel trick replaces inner products in the dual)

The SVM dual is $\max_\alpha\sum_i\alpha_i-\frac12\sum_{i,j}\alpha_i\alpha_jy_iy_j\langle x_i,x_j\rangle$ subject to $0\le\alpha_i\le C$ and $\sum_i\alpha_iy_i=0$; replacing the inner product by $k(x_i,x_j)$ gives a nonlinear classifier with the same optimisation structure.

## Proof

The dual depends on the data only through the Gram matrix of inner products, which follows from writing the Lagrangian and using the stationarity conditions. Substituting a kernel corresponds to mapping the data into the feature space and running the linear SVM there; the objective remains a quadratic program of the same size, and the decision function becomes $\sum_i\alpha_iy_ik(x_i,x)+b$.

## Worked example

**Step 1.** Linear kernel on two points gives $K=\begin{pmatrix}1&0.5\\0.5&1\end{pmatrix}$.
**Step 2.** The RBF kernel with $\gamma=1$ gives $K=\begin{pmatrix}1&0.6065\\0.6065&1\end{pmatrix}$.
**Step 3.** The dual objective differs only through these entries, so the solution changes without any change of algorithm.

**Answer.** the same quadratic program with a different Gram matrix.

**Check.** Both $K$ matrices are PSD, which is what the dual's concavity requires; a non-PSD kernel would make the program unbounded.

### Common mistake

using a kernel that grows without bound, such as a high-degree polynomial without normalisation; the dual becomes badly scaled and the solver struggles.
