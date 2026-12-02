# Residuals of iterative solvers

The residual of an approximate solution measures how far the system is from being satisfied. It is computable without knowing the error.

## Definition

For an approximate solution x, the residual is b minus Ax. Its norm bounds the error through the condition number of A.

## Recursion

Iterative methods often update the residual recursively. This avoids a fresh matrix-vector product at every step but accumulates rounding error.

## Stopping

A relative residual below a tolerance is the usual stopping rule. The tolerance must be read against the scale of b and A.

To check your understanding, compute b minus Ax, update the residual and set a tolerance.

The residual is the only error measure an iterative solver can see directly.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (residual versus error)

For an invertible $A$ and any approximate solution $x$, the error satisfies $\|x-x^*\|=\|A^{-1}r\|$ with $r=b-Ax$, hence $\|x-x^*\|\le\|A^{-1}\|\,\|r\|$ and $\|x-x^*\|/\|x^*\|\le\kappa(A)\|r\|/\|b\|$.

## Proof

Since $b=Ax^*$ and $r=b-Ax=A(x^*-x)$, we get $x^*-x=A^{-1}r$ and the first identity. Taking norms gives the bound, and dividing by $\|x^*\|\ge\|b\|/\|A\|$ produces the relative form with $\kappa=\|A\|\|A^{-1}\|$.

## Worked example

$A=\begin{pmatrix}1&0\\0&10^{-3}\end{pmatrix}$, $b=(1,0)$, $x=(0.999,0)$.

**Step 1.** $r=(0.001,0)$, so $\|r\|=10^{-3}$ looks tiny.

**Step 2.** $x^*-x=(0.001,0)$ since $x^*=(1,0)$.

**Answer.** Absolute error $10^{-3}$, which is $100\%$ of the true $x_2$ component: small residual, large error.

**Check.** $\kappa(A)=10^{3}$, and $\kappa\|r\|/\|b\|=1$, consistent with the bound being tight here.

### Common mistake

Stopping on $\|r\|<\tau$ alone. A small residual says nothing about the error when the matrix is ill-conditioned.
