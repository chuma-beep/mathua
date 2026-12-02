# Residual bounds

A residual bound converts a computable residual into a bound on the error. The conversion uses the inverse of the matrix or its smallest singular value.

## Basic bound

The error norm is at most the norm of the inverse times the residual norm. This follows directly from multiplying the residual by the inverse.

## Relative form

Dividing by the solution norm gives a relative error bound in terms of the relative residual and the condition number.

## Backward stability

A backward stable solver makes the residual small relative to the data. The bound then explains the observed accuracy.

To check your understanding, multiply by the inverse, divide by the solution and bound the residual.

The residual is computable; the error is not, and the bound is the bridge.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (residual to error, relative form)

For nonsingular $A$, any $x$ and $b\neq0$,
$$\frac{\|x-x^*\|}{\|x^*\|}\le\kappa(A)\frac{\|r\|}{\|b\|},$$
and this bound is sharp for some right-hand sides.

## Proof

$r=A(x^*-x)$ gives $\|x^*-x\|\le\|A^{-1}\|\|r\|$, while $\|b\|=\|Ax^*\|\le\|A\|\|x^*\|$. Multiplying the first by $\|A\|/\|A\|$ and dividing by $\|x^*\|$ yields the bound with $\kappa=\|A\|\|A^{-1}\|$. Sharpness comes from taking $b$ nearly parallel to the left singular vector of the smallest singular value, where $\|A^{-1}b\|=\|b\|/\sigma_{\min}$.

## Worked example

$A=\begin{pmatrix}1&0\\0&10^{-3}\end{pmatrix}$, $b=(1,0)$, $x=(1,10^{-3})$.

**Step 1.** $r=b-Ax=(0,-10^{-6})$, so $\|r\|/\|b\|=10^{-6}$.

**Step 2.** $\kappa=10^{3}$, so the bound predicts a relative error at most $10^{-3}$.

**Answer.** The actual error is $10^{-3}$ in the second component relative to $x_2^*=0$; in relative norm it is $10^{-3}/\sqrt2$, consistent.

**Check.** Halving $\|r\|$ halves the bound, as the formula requires.

### Common mistake

Using $\|r\|/\|x\|$ or dropping $\kappa$; the residual is a property of the equation, the error of the answer, and only $\kappa$ connects them.
