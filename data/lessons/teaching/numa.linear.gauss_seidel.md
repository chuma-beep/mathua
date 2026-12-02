# The Gauss-Seidel Method

**Gauss-Seidel method:** like Jacobi, but each updated value is used immediately in the equations that follow, which usually converges faster.

## Using fresh values at once

Gauss-Seidel visits the unknowns in order and, as soon as a new value is computed, uses it in the equations that come after in the same sweep. The information therefore travels across the mesh within one sweep rather than waiting for the next. This small change of bookkeeping often roughly halves the number of iterations.

## Worked: the second unknown

When computing the second unknown, Gauss-Seidel uses the first unknown's new value from the same sweep rather than its old value. That makes the second equation's estimate a little closer to the solution, and the effect compounds down the sweep. The result is the same converged solution as Jacobi, reached sooner.

## Its guarantee and its matrix form

Like Jacobi, Gauss-Seidel is guaranteed to converge when the matrix is strictly diagonally dominant. It can be written as a splitting in which the iteration matrix involves the lower triangle of the matrix, because the already-updated entries are the lower-triangular part. Successive over-relaxation generalises the method by extrapolating with an over-relaxation parameter.

## Theorem (Gauss-Seidel uses each updated component immediately)

The Gauss-Seidel sweep $x_i^{(k+1)}=\frac1{a_{ii}}\bigl(b_i-\sum_{j<i}a_{ij}x_j^{(k+1)}-\sum_{j>i}a_{ij}x_j^{(k)}\bigr)$ converges for every start when $A$ is symmetric positive definite, with iteration matrix $(D-L)^{-1}U$.

## Proof

For SPD $A$ the matrix $D-L$ is invertible and $(D-L)^{-1}U$ is similar to a symmetric matrix, so its eigenvalues are real; the eigenvalue relation $|\lambda|^2=1-\mu$ with $\mu$ an eigenvalue of $D^{-1}A$ lying in $(0,2]$ gives $|\lambda|<1$ except when $\mu=2$. Hence the spectral radius is below one and the iteration converges.

## Worked example

**Step 1.** Same $A$ and $b$, $x_0=0$.
**Step 2.** $x_1=0.25$ from row 1; row 2 uses the new value: $x_2=(2-0.25)/3=0.58333$.
**Step 3.** One sweep matches two Jacobi sweeps in the second component.

**Answer.** $x_1=(0.25,\,0.58333)$ after one sweep.

**Check.** $\rho=\rho_{\text{Jacobi}}^2=0.08333$, so each sweep gains twice the exponent of a Jacobi step.

### Common mistake

claiming Gauss-Seidel is always faster; for some matrices the spectral radii coincide or Jacobi wins.
