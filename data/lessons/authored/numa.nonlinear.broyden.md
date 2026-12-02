# Broyden's method

Broyden's method updates an approximate Jacobian by a rank-one correction instead of recomputing it. It keeps superlinear convergence at a fraction of the cost per step.

## The update

\(B_{k+1}=B_k+\frac{(y_k-B_ks_k)s_k^{T}}{s_k^{T}s_k}\), where \(s_k\) is the step and \(y_k\) the change in the residual. The new matrix satisfies the secant condition.

## Cost

One matrix-vector product and one rank-one update per step, so the step costs \(O(n^{2})\). A dense Newton step costs \(O(n^{3})\).

## Trade-off

Convergence is superlinear rather than quadratic. The method is attractive when the Jacobian is expensive and n is moderate.

To check your understanding, form the residual change, count the products and state the convergence order.

Broyden replaces a derivative computation with a rank-one guess.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Broyden updates the Jacobian by a rank-one secant condition)

The good Broyden update is
$$B_{k+1}=B_k+\frac{(y_k-B_ks_k)s_k^{\mathsf T}}{s_k^{\mathsf T}s_k},\qquad y_k=F(x_{k+1})-F(x_k),$$
which satisfies the secant equation $B_{k+1}s_k=y_k$ and costs $O(n^2)$ instead of forming a new Jacobian.

## Proof

Applying the update to $s_k$: $B_{k+1}s_k=B_ks_k+(y_k-B_ks_k)(s_k^{\mathsf T}s_k)/(s_k^{\mathsf T}s_k)=y_k$, so the secant equation holds by construction. On the orthogonal complement of $s_k$ the update changes nothing, which is the minimal-change property that makes it the rank-one update closest to $B_k$ in Frobenius norm subject to the secant condition.

## Worked example

**Step 1.** $f(x)=x^2-2$, $x_0=1$, $B_0=2$.
**Step 2.** $s_0=-f(x_0)/B_0=0.5$, $x_1=1.5$, $y_0=f(1.5)-f(1)=1.25$.
**Step 3.** $B_1=2+(1.25-2\cdot0.5)\cdot0.5/0.25=2+0.5=2.5$.

**Answer.** $B_1=2.5$ against the true slope $3$ at $x_1$.

**Check.** The secant condition holds: $B_1s_0=2.5\cdot0.5=1.25=y_0$.

### Common mistake

using the bad Broyden update, which enforces the secant condition on the inverse and does not preserve the correct scaling of the model.
