# Gram matrices

A Gram matrix collects all pairwise kernel values on a data set. It is square and symmetric, and it is positive semidefinite for every valid kernel.

## Size and symmetry

For \(n\) points the matrix has \(n^2\) entries. Symmetry leaves \(n(n+1)/2\) entries to store.

## Positive semidefiniteness

Every eigenvalue of a Gram matrix is non-negative. That property is exactly what the kernel trick requires.

## Rank

The rank is at most the number of distinct feature vectors. A linear kernel on \(n\) points in \(d\) dimensions has rank at most \(d\).

To check your understanding, count entries, check eigenvalues and bound the rank.

The Gram matrix is the kernel viewed as a finite quadratic form.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Gram matrix is positive semidefinite)

For a kernel $k$ and points $x_1,\dots,x_n$, the matrix $K_{ij}=k(x_i,x_j)$ is symmetric positive semidefinite, and it is positive definite when the points are distinct and the kernel is strictly positive definite.

## Proof

Symmetry is the symmetry of $k$. For any $c$, $c^{\mathsf T}Kc=\sum_{i,j}c_ic_jk(x_i,x_j)=\|\sum_ic_i\phi(x_i)\|^2\ge0$ using the feature map, so the matrix is PSD. Strict positive definiteness requires that no nontrivial combination of the feature vectors vanishes, which holds for distinct points under an RBF kernel.

## Worked example

**Step 1.** $x_1=1$, $x_2=2$, linear kernel $k(x,y)=xy$.
**Step 2.** $K=\begin{pmatrix}1&2\\2&4\end{pmatrix}$.
**Step 3.** Eigenvalues $0$ and $5$, so the matrix is PSD but singular.

**Answer.** $K$ PSD with eigenvalues $0$ and $5$.

**Check.** $\det K=4-4=0$, consistent with a zero eigenvalue; the two feature vectors are parallel.

### Common mistake

inverting the Gram matrix without a nugget term; a singular or nearly singular $K$ makes the solve unstable.
