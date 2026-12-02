# Least-squares objectives

A least-squares problem minimises the squared distance between a model and data. Its normal equations are linear.

## The objective

The residual is the data minus the model, and the objective is the sum of squared residuals. Squaring makes the objective smooth and convex.

## The normal equations

Setting the gradient to zero gives a linear system with the transpose times the matrix on the left. The right-hand side is the transpose times the data.

## Residual at the solution

At the optimum the residual is orthogonal to the columns of the matrix. That orthogonality is the geometric content of the normal equations.

To check your understanding, evaluate a residual, form the left side and compute the residual.

Least squares is the meeting point of linear algebra and optimisation.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Fit \(y=ax\) to the points \((1,2)\) and \((2,3)\) by least squares.

**Step 1. Write the residual sum.** \(S(a)=(2-a)^2+(3-2a)^2\).

**Step 2. Differentiate.** \(S'(a)=-2(2-a)-4(3-2a)=10a-16\).

**Step 3. Solve.** \(a=1.6\).

**Answer.** The fitted line is \(y=1.6x\), with residuals \(0.4\) and \(-0.2\).

**Check.** The residuals are orthogonal to the input: \(1(0.4)+2(-0.2)=0\), which is the normal equation.

## Derivation

The normal equations \(A^\top A x=A^\top b\) follow by setting the gradient of \(\|Ax-b\|^2\) to zero. Geometrically they say the residual is orthogonal to every column of \(A\), so the projection of \(b\) onto the column space is the fitted value.

### Common mistake

Solving \(A^\top A x=A^\top b\) when \(A\) is badly conditioned. The condition number is squared by the normal equations, so a QR factorisation is preferred in that case.
