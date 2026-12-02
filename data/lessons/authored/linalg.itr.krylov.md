# Krylov subspaces

The Krylov subspace of order k is spanned by the first k images of a vector under a matrix. Krylov methods search for approximate solutions inside it.

## Definition

The subspace is spanned by v, Av, A squared v and so on up to A to the k minus one v. Its dimension is at most k and can be smaller when an invariant subspace appears.

## Nestedness

Each Krylov subspace contains the previous one. The dimensions increase until the sequence becomes dependent, which happens at the degree of the minimal polynomial of v.

## Methods

Conjugate gradients, GMRES and Arnoldi all build bases of these subspaces. They differ in the inner product and the optimality condition they impose.

To check your understanding, list the images, nest the subspaces and build a basis.

Krylov subspaces are the natural search spaces for matrix-free iterative methods.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Krylov subspace and its dimension)

$K_m(A,b)=\mathrm{span}\{b,Ab,\dots,A^{m-1}b\}$. Its dimension is the degree of the minimal polynomial of $A$ with respect to $b$, and it stops growing once $A^mb\in K_m$; at that point $K_m$ is invariant.

## Proof

A linear dependence $\sum_{j<m}c_jA^jb=0$ with $c_{m-1}\neq0$ expresses $A^{m-1}b$ in earlier vectors, and multiplying by $A$ shows every higher power also lies in $K_m$; this is the definition of invariance. The smallest such $m$ is the degree of the polynomial $p$ with $p(A)b=0$ of least degree, that is, the minimal polynomial relative to $b$.

## Worked example

$A=\begin{pmatrix}1&1\\0&1\end{pmatrix}$, $b=(0,1)$.

**Step 1.** $b=(0,1)$, $Ab=(1,1)$, so $K_2$ has dimension 2.

**Step 2.** $A^2b=(2,1)=2Ab-b$, so $K_3=K_2$.

**Answer.** Dimension 2, and the relative minimal polynomial is $\lambda^2-2\lambda+1$.

**Check.** $A$ is a single Jordan block of size 2, so no smaller invariant subspace can contain $b$.

### Common mistake

Assuming the dimension always equals the number of distinct eigenvalues, or that it equals the matrix size for a non-cyclic $b$.
