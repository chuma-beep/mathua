# Line search

A line search chooses a step length along a search direction. An exact search minimizes the one-dimensional restriction of the objective.

## The exact step for a quadratic

For \(f(x)=(x-c)^2\) and direction \(d\), the exact step is \(\alpha=(c-x_0)d\). It reaches the minimum in one step.

The derivative along the line is zero at the minimum. For a quadratic, that condition is linear in \(\alpha\).

A negative direction reverses the sign of the step.

## Inexact line searches

Large problems rarely afford an exact line search. The Armijo condition requires a sufficient decrease in the objective.

The curvature condition prevents a step that is too short. Together they form the Wolfe conditions.

The two conditions bracket a useful range of step lengths without solving a one-dimensional problem exactly.

## Strong Wolfe and cost

The strong Wolfe conditions add a bound on the magnitude of the directional derivative. They consist of two inequalities.

A line search trades extra function evaluations for a better step. The best choice depends on the cost of evaluating the objective.

Cheap objectives favor tighter searches, while expensive simulations favor looser ones.

## Theorem (Wolfe conditions bracket a good step)

A step length satisfies the Wolfe conditions if it gives sufficient decrease (Armijo) and sufficient curvature $\nabla f(x+\alpha d)^{\mathsf T}d\ge c_2\nabla f(x)^{\mathsf T}d$ with $0<c_1<c_2<1$; such a step exists for every descent direction and guarantees that quasi-Newton updates remain positive definite.

## Proof

The function $\phi(\alpha)=f(x+\alpha d)$ has $\phi'(0)<0$ and is bounded below along a descent direction, so it must flatten; the Armijo condition holds for small $\alpha$ while the curvature condition fails only while the slope is still strongly negative. A bracketing search locates an interval containing a point satisfying both, and the curvature condition is what makes the secant pairs used by BFGS give a positive definite update.

## Worked example

**Step 1.** $f(x)=x^2$ at $x=1$, $d=-2$, $c_1=10^{-4}$, $c_2=0.9$.
**Step 2.** At $\alpha=0.5$: $f=0$, decrease satisfied; the slope $\phi'(\alpha)=2(x+\alpha d)d=2(0)(-2)=0\ge c_2(-4)=-3.6$.
**Step 3.** So $\alpha=0.5$ satisfies both conditions.

**Answer.** $\alpha=0.5$ passes Armijo and curvature.

**Check.** At $\alpha=1$ the point is $x=-1$: Armijo fails, so the full step is rejected despite the slope condition being met.

### Common mistake

using only the decrease condition; without curvature control the accepted step can be arbitrarily short and the quasi-Newton model degrades.
