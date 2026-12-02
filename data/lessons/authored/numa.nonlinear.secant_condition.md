# The secant condition

The secant condition requires the updated model to reproduce the observed change along the last step. It is one equation for a whole matrix, so many updates satisfy it.

## Statement

\(B_{k+1}s_k=y_k\), with \(s_k=x_{k+1}-x_k\) and \(y_k=F(x_{k+1})-F(x_k)\). In one dimension it determines the slope exactly.

## Underdetermined in higher dimensions

The condition fixes one direction of an \(n\times n\) matrix. A minimum-change principle selects the rank-one update among all solutions.

## Role in convergence

Satisfying the condition at every step is what produces superlinear convergence. Without it the iteration can stall.

To check your understanding, write the step and change, count equations and unknowns and enforce the condition.

One scalar equation leaves most of the approximate Jacobian free.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (secant methods need a good model of the Jacobian)

Broyden-type methods replace $J$ by an updated matrix $B_k$ and converge superlinearly when the updates satisfy the Dennis-More condition $\frac{\|(B_k-J(x^*))s_k\|}{\|s_k\|}\to0$ along the iterates.

## Proof

The error recursion is $e_{k+1}=(I-B_k^{-1}J(x^*))e_k+O(\|e_k\|^2)$ to first order, so convergence depends on the matrix $I-B_k^{-1}J$ having small norm along the directions actually taken. The Dennis-More condition says exactly that the model becomes asymptotically exact in those directions, which gives superlinear convergence without requiring the full Jacobian to converge.

## Worked example

**Step 1.** One-dimensional $f(x)=x^2-2$, $x_0=1$, $B_0=f'(1)=2$.
**Step 2.** $s_0=-f/B=-(-1)/2=0.5$, so $x_1=1.5$; $y=f(1.5)-f(1)=0.25+1=1.25$.
**Step 3.** $B_1=B_0+\frac{(y-B_0s)s}{s^2}=2+\frac{(1.25-1)0.5}{0.25}=2.5$.

**Answer.** $B_1=2.5$ against the true derivative $2x_1=3$.

**Check.** The next step $s_1=-0.25/2.5=-0.1$ gives $x_2=1.4$, closer to $\sqrt2=1.41421$, and the model improves each time.

### Common mistake

using the same secant slope for a vector problem without a rank-one update; a scalar secant applied coordinate by coordinate ignores the coupling.
