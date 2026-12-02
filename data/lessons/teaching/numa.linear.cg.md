# The Conjugate Gradient Method

## Quadratic Forms

A symmetric positive definite system is equivalent to minimizing a quadratic function. The gradient of that function is the residual of the linear system.

The level sets of the quadratic are ellipses whose axes are the eigenvectors of the matrix. The condition number measures how stretched those ellipses are.

Conjugate gradient chooses search directions that are orthogonal with respect to the matrix. That condition prevents the method from undoing work done in earlier directions.

## Conjugate Directions

Two directions are conjugate when their inner product through the matrix is zero. A set of conjugate directions can be followed one at a time without revisiting earlier components of the solution.

The method builds these directions from residuals. Each new direction is a combination of the current residual and the previous direction, which keeps storage to a few vectors.

In exact arithmetic the method reaches the solution in at most n steps for an n by n matrix. Rounding errors usually require a few extra iterations.

## The Algorithm

Each iteration computes a step length, updates the solution and residual, and then computes a new direction. The cost is one matrix-vector product plus a few vector operations.

The residual norm decreases monotonically, which gives a practical stopping test. A preconditioner can be applied to improve the distribution of eigenvalues and reduce the iteration count.

Conjugate gradient is the method of choice for large sparse symmetric positive definite systems. It never forms a factorization, so memory use stays linear in the number of nonzeros.

## Theorem (conjugate gradients terminates in at most n steps)

For SPD $A$, conjugate gradients builds $A$-orthogonal directions $p_k$ and minimises $\|x-x^*\|_A$ over the Krylov space $x_0+K_k(A,r_0)$; in exact arithmetic it terminates in at most $n$ steps, with error bound
$$\|x_k-x^*\|_A\le2\Bigl(\frac{\sqrt\kappa-1}{\sqrt\kappa+1}\Bigr)^k\|x_0-x^*\|_A.$$

## Proof

The search directions are chosen $A$-orthogonal, which makes the minimisation separable along each direction and yields the short recurrence for the residual. The Krylov spaces are nested, so the iterates minimise over an increasing family of subspaces and must reach the exact solution when the space fills $\mathbb R^n$. The bound follows by comparing with the best polynomial approximation of degree $k$ to $1$ on the spectrum, whose extremal is a shifted Chebyshev polynomial.

## Worked example

**Step 1.** $A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $b=(1,2)$, $x_0=0$.
**Step 2.** $p_0=b$, $\alpha_0=\frac{b^{\mathsf T}b}{b^{\mathsf T}Ab}=\frac{5}{11}=0.45455$, so $x_1=(0.45455,\,0.90909)$.
**Step 3.** One more step reaches $x_2=(0.09091,\,0.63636)$ exactly.

**Answer.** $x_2=(0.09091,\,0.63636)$, the exact solution, in two steps for $n=2$.

**Check.** $Ax_2=(0.36364+0.63636,\,0.09091+1.90909)=(1,2)$, exact.

### Common mistake

using CG on an indefinite matrix; the $A$-norm is not a norm there and the minimisation is meaningless.
