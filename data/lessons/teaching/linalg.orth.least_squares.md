# Least-Squares Solutions

## When a system has no solution

An overdetermined system usually has no exact solution, because the right-hand side does not lie in the column space of the coefficient matrix. Least squares replaces the impossible exact solution with the vector in the column space that is closest to the data.

This section develops the idea and connects it to the surrounding linear algebra.

- Recognise an inconsistent overdetermined system
- Describe the least-squares goal
- Distinguish exact and approximate solutions

## The normal equations

The normal equations express the optimality condition that the residual is orthogonal to the column space. Solving them gives the projection of the data onto the column space and the coefficient vector of the best-fitting model.

This section develops the idea and connects it to the surrounding linear algebra.

- Write the normal equations
- Solve a small normal system
- Interpret the projection onto the column space

## Residuals and fit

Residuals measure the vertical distance between observed and predicted values. The sum of squared residuals is minimised by the least-squares solution, and comparing this sum across candidate models shows which one fits the data better.

This section develops the idea and connects it to the surrounding linear algebra.

- Compute a residual
- Sum squared residuals
- Compare candidate lines by residual size

## Theorem (normal equations)

For $A\in\mathbb R^{m\times n}$ with full column rank and $b\in\mathbb R^m$, the least-squares problem $\min\|Ax-b\|$ has the unique solution of $A^{\mathsf T}Ax=A^{\mathsf T}b$, and the residual $b-Ax$ is orthogonal to the column space.

## Proof

Let $r(x)=\|Ax-b\|^2=x^{\mathsf T}A^{\mathsf T}Ax-2x^{\mathsf T}A^{\mathsf T}b+b^{\mathsf T}b$, a strictly convex quadratic because $A^{\mathsf T}A$ is positive definite when $A$ has full column rank. Setting the gradient $2A^{\mathsf T}Ax-2A^{\mathsf T}b$ to zero gives the normal equations, and strict convexity makes the stationary point the unique global minimiser. Orthogonality follows by multiplying the equations by a test vector: $\langle b-Ax,Az\rangle=z^{\mathsf T}(A^{\mathsf T}b-A^{\mathsf T}Ax)=0$.

## Worked example

Fit $y=a+bx$ to $(0,1)$, $(1,2)$, $(2,4)$.

**Step 1.** $A=\begin{pmatrix}1&0\\1&1\\1&2\end{pmatrix}$, $b=(1,2,4)^{\mathsf T}$.

**Step 2.** $A^{\mathsf T}A=\begin{pmatrix}3&3\\3&5\end{pmatrix}$, $A^{\mathsf T}b=(7,10)^{\mathsf T}$.

**Step 3.** Solving: $3a+3b=7$, $3a+5b=10$, so $b=1.5$ and $a=7/3-1.5=0.8333$.

**Answer.** $y=0.8333+1.5x$, predicting $0.8333$, $2.3333$, $3.8333$.

**Check.** Residuals $-0.1667,0.3333,-0.1667$ sum to zero and their dot with the column $(0,1,2)$ is $0+0.3333-0.3333=0$, the orthogonality condition.

### Common mistake

Solving $Ax=b$ when it is inconsistent, or minimising the vertical instead of the orthogonal distance. The normal equations are the geometric statement that the residual is perpendicular to the fit.
