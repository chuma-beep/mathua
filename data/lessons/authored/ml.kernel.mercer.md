# Mercer's theorem

Mercer's theorem turns a continuous positive semidefinite kernel into an inner product in a feature space. The eigenfunctions of the integral operator supply the coordinates.

## The integral operator

The kernel defines an operator that maps a function to a weighted integral against the kernel. Positive semidefiniteness makes its eigenvalues non-negative.

## The expansion

The kernel equals a sum of eigenvalue-weighted eigenfunction products. Truncating the sum gives a finite approximation.

## The consequence

Every valid kernel is an inner product in some space. That is the licence behind the kernel trick.

To check your understanding, define the operator, write the sum and state the inner product.

Mercer's theorem is the bridge from a kernel function to a feature space.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Mercer's theorem turns a kernel into an inner product)

A continuous symmetric $k:X\times X\to\mathbb R$ is positive semidefinite, meaning $\sum_{i,j}c_ic_jk(x_i,x_j)\ge0$ for all finite sets, exactly when it has the expansion $k(x,y)=\sum_{m}\lambda_m\phi_m(x)\phi_m(y)$ with $\lambda_m\ge0$ and orthonormal $\phi_m$; the feature map $x\mapsto(\sqrt{\lambda_m}\phi_m(x))_m$ then gives $k(x,y)=\langle\phi(x),\phi(y)\rangle$.

## Proof

If the expansion holds with nonnegative coefficients, the quadratic form is $\sum_m\lambda_m(\sum_ic_i\phi_m(x_i))^2\ge0$. Conversely, the integral operator $T_kf(x)=\int k(x,y)f(y)dy$ is compact, self-adjoint and positive, so the spectral theorem gives an orthonormal eigenbasis with nonnegative eigenvalues, and the kernel is recovered from the spectral decomposition by the spectral theorem for compact operators.

## Worked example

**Step 1.** $k(x,y)=xy$ on $[0,1]$: the operator has eigenfunction $\phi_1(x)=\sqrt3x$ with eigenvalue $1/3$.
**Step 2.** Then $k(x,y)=3\cdot(\sqrt{1/3}x)(\sqrt{1/3}y)=xy$.
**Step 3.** The feature map is $x\mapsto x/\sqrt3$ in one dimension.

**Answer.** rank-one kernel with one nonzero eigenvalue $1/3$.

**Check.** The quadratic form $\sum c_ic_jx_ix_j=(\sum c_ix_i)^2\ge0$, consistent with positive semidefiniteness.

### Common mistake

using a kernel that is not positive semidefinite, such as a distance; the Gram matrix then has negative eigenvalues and the "feature space" has imaginary coordinates.
