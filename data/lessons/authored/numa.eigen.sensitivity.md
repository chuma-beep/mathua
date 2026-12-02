# Eigenvalue sensitivity

An eigenvalue moves when the matrix is perturbed, and the movement depends on the angle between its left and right eigenvectors. Near-defective eigenvalues are far more sensitive than the matrix condition number suggests.

## First-order shift

For a simple eigenvalue, \(d\lambda=v^{T}Eu/(v^{T}u)\), where \(u\) and \(v\) are right and left eigenvectors. The denominator can be tiny even when \(A\) is well conditioned.

## The amplification factor

The quantity \(1/|v^{T}u|\) is the condition number of the eigenvalue. It equals one for a normal matrix and grows without bound as the eigenvalue becomes defective.

## Practical reading

A cluster of eigenvalues is hard to resolve individually because perturbations mix the cluster. Algorithms therefore compute invariant subspaces rather than single vectors.

To check your understanding, perturb the matrix, form the reciprocal overlap and resolve a cluster.

An eigenvalue is only as stable as the angle between its two eigenvectors.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the eigenvalue condition number is the reciprocal of the eigenvector overlap)

For a simple eigenvalue $\lambda$ with right eigenvector $x$ and left eigenvector $y$ (of $A^{\mathsf T}$), a perturbation $\delta A$ shifts the eigenvalue by at most $\|y^{\mathsf T}\delta Ax\|/|y^{\mathsf T}x|$ to first order; the factor $1/|y^{\mathsf T}x|$ is the condition number, infinite for a defective eigenvalue.

## Proof

Differentiate $Ax=\lambda x$: $\delta A\,x+A\,\delta x=\delta\lambda\,x+\lambda\,\delta x$. Multiply on the left by $y^{\mathsf T}$ and use $y^{\mathsf T}A=\lambda y^{\mathsf T}$ to cancel the $\delta x$ terms, leaving $y^{\mathsf T}\delta A\,x=\delta\lambda\,y^{\mathsf T}x$. Dividing gives the bound. When $x$ and $y$ are nearly orthogonal the denominator is small and the shift is large, which is exactly the defective case.

## Worked example

**Step 1.** The Jordan block $\begin{pmatrix}1&1\\0&1\end{pmatrix}$ perturbed by $\varepsilon$ in the $(2,1)$ entry.
**Step 2.** The perturbed eigenvalues solve $(1-\lambda)^2=\varepsilon$, so $\lambda=1\pm\sqrt\varepsilon$.
**Step 3.** With $\varepsilon=10^{-4}$ the shift is $10^{-2}$, one hundred times the perturbation size.

**Answer.** shift $\sqrt\varepsilon=10^{-2}$ from a perturbation of $10^{-4}$.

**Check.** The eigenvectors coincide, so $y^{\mathsf T}x=0$ and the condition number is infinite, consistent with the square-root shift.

### Common mistake

assuming every eigenvalue is well conditioned; a symmetric matrix has condition number 1, a defective one is arbitrarily sensitive.
