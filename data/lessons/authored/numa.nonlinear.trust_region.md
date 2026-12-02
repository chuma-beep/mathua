# Trust-region methods

A trust-region method minimises a local model inside a ball whose radius it controls. The radius grows when the model predicts well and shrinks when it does not.

## The ratio

The agreement ratio is the actual reduction divided by the predicted reduction. A ratio above 0.75 suggests a larger radius; below 0.25 suggests a smaller one.

## The subproblem

Minimising a quadratic inside a ball is a constrained problem solved by a dogleg or conjugate-gradient iteration. The solution lies on the boundary when the model is unbounded below.

## Robustness

Because every step is bounded, convergence can be proved from remote starting points. A line search needs more care to achieve the same guarantee.

To check your understanding, compute actual reduction, solve in the ball and bound every step.

The trust radius is a measured claim about how far the model can be believed.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the trust-region ratio decides the radius)

At $x_k$ with model $m_k(p)=f_k+\nabla f_k^{\mathsf T}p+\frac12p^{\mathsf T}B_kp$, the step solves $\min m_k(p)$ subject to $\|p\|\le\Delta_k$; the ratio $\rho_k=\frac{f(x_k)-f(x_k+p_k)}{m_k(0)-m_k(p_k)}$ governs the update: accept and expand if $\rho_k>\frac34$, shrink if $\rho_k<\frac14$.

## Proof

When $\rho$ is close to 1 the model predicts the true decrease accurately, so the region can be enlarged; when it is small or negative the model is unreliable there and the radius must shrink. The thresholds 1/4 and 3/4 give a geometric control that converges under mild conditions, since the model gradient equals the true gradient, guaranteeing that a sufficiently small step always gives a positive ratio.

## Worked example

**Step 1.** $f(x)=x^2-2$ at $x=1$: $f=-1$, $g=2$, $B=2$, so $m(p)=-1+2p+p^2$.
**Step 2.** The unconstrained minimiser is $p=-1$; with $\Delta=1$ the constrained solution is also $p=-1$.
**Step 3.** $f(0)=-2$, so the actual decrease is 1 and the predicted decrease is 1, giving $\rho=1$.

**Answer.** $\rho=1$: accept the step and expand the radius.

**Check.** The model is exact for a quadratic, so the ratio is exactly 1 at every step, which is the ideal case.

### Common mistake

shrinking the radius whenever the step fails to reduce $f$; a failed step with a good model indicates a bad radius, but the decision needs the ratio, not the sign of the change.
