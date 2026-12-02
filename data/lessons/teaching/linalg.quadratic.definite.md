# Quadratic Forms and Definiteness

**Quadratic form:** For a symmetric matrix $A$, the quadratic form is $q(x) = x^T A x = \sum_i a_{ii} x_i^2 + 2\sum_{i<j} a_{ij} x_i x_j$. Definiteness describes its sign: positive definite if $q(x) > 0$ for every nonzero $x$, negative definite if $q(x) < 0$, indefinite if it takes both signs, and semidefinite if it can be zero away from the origin.

## From a symmetric matrix to a quadratic form

The symmetric part of a matrix determines the quadratic form, because the skew part cancels in $x^T A x$. In an orthonormal eigenbasis the form becomes $\lambda_1 y_1^2 + \dots + \lambda_n y_n^2$, so the signs of the eigenvalues decide the definiteness.

## Worked: classifying 2x2 forms

1. $q(x,y) = x^2 + y^2$ is positive definite: it is a sum of squares and vanishes only at the origin.
2. $q(x,y) = x^2 - y^2$ is indefinite: positive at $(1,0)$ and negative at $(0,1)$.
3. The form with matrix $[[2,1],[1,2]]$ has eigenvalues 3 and 1, both positive, so it is positive definite.

## Sylvester's criterion

A symmetric matrix is positive definite exactly when all its leading principal minors are positive. For $[[a,b],[b,c]]$ that means $a > 0$ and $ac - b^2 > 0$. The determinant test is the 2x2 case of the same rule, and it is why a positive determinant alone is not enough: the leading entry must also be positive.

## Theorem (Sylvester's criterion)

A real symmetric $A$ is positive definite if and only if all leading principal minors $\Delta_k$ are positive; negative definite if the signs alternate with $\Delta_1<0$; and indefinite otherwise.

## Proof

If $A$ is positive definite, restrict the quadratic form to the coordinate subspace spanned by $e_1,\dots,e_k$: the restriction's matrix is the leading $k\times k$ block, and a positive definite form on that subspace forces $\Delta_k>0$. Conversely, Gaussian elimination without row exchanges writes $A=LDL^{\mathsf T}$ with $D=\mathrm{diag}(\Delta_1,\Delta_2/\Delta_1,\dots)$, so positive pivots follow by induction when every $\Delta_k>0$, and then $x^{\mathsf T}Ax=\sum d_i(L^{\mathsf T}x)_i^2>0$ for $x\neq0$.

## Worked example

Test $A=\begin{pmatrix}2&1\\1&3\end{pmatrix}$.

**Step 1.** $\Delta_1=2>0$ and $\Delta_2=6-1=5>0$.

**Step 2.** The eigenvalues are $\tfrac{5\pm\sqrt{5}}{2}$, namely $1.382$ and $3.618$, both positive.

**Step 3.** The form $2x^2+2xy+3y^2$ is therefore positive definite.

**Answer.** Positive definite, with $\Delta_1=2$, $\Delta_2=5$.

**Check.** At $(x,y)=(1,-1)$: $2-2+3=3>0$; completing the square, $2(x+y/2)^2+\tfrac52y^2$ shows positivity directly.

### Common mistake

Checking the diagonal entries only. The matrix $[[1,2],[2,1]]$ has positive diagonal and eigenvalues $3,-1$, so it is indefinite.
