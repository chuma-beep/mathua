# Interchange of Limits

**Interchange of limits:** the passage of a limit through a derivative, an integral or a second limit; it is valid under uniform convergence and fails in general without it.

## Which interchanges need care

Many operations in analysis are themselves limits, and asking whether two limits can be taken in either order is asking whether they commute. Differentiation is the delicate one: the derivative of the limit need not be the limit of the derivatives, even when the functions converge everywhere. Integration and continuity are more forgiving under uniform convergence. The general lesson is that an interchange of limits needs a hypothesis stronger than pointwise convergence, and uniform convergence supplies it for integrals, continuity and, with the derived series, for differentiation.

## Interchanging the integral

If a sequence of integrable functions converges uniformly on a closed bounded interval, then the integrals converge to the integral of the limit. The reason is that the error between each function and the limit is bounded by the uniform error over the whole interval, and the integral of a constant over a bounded interval is the constant times the length. Pointwise convergence gives no such bound, so the limit of the integrals can differ from the integral of the limit, and the standard counterexample is a tall narrow spike sliding toward an endpoint.

## Differentiating a series

To differentiate a series of functions term by term, it is not enough that the original series converge uniformly; the series of derivatives must converge uniformly. When it does, the derivative of the sum is the sum of the derivatives, because the mean value theorem lets the difference quotient of the original series be controlled by the derived series. This is the cleanest hypothesis for differentiating a power series inside its radius, and it is why power series behave so well.

## Theorem (Differentiation under the integral sign)

Let $f(x,t)$ and $\partial f/\partial x$ be continuous on $[a,b] \times I$ with $I$ an interval, and suppose $|\partial f/\partial x| \le g(t)$ with $\int_I g < \infty$. Then $F(x) = \int_I f(x,t)\,dt$ is differentiable with $F'(x) = \int_I \frac{\partial f}{\partial x}(x,t)\,dt$.

## Proof

For $h \ne 0$, $\frac{F(x+h) - F(x)}{h} = \int_I \frac{f(x+h,t) - f(x,t)}{h}dt$. By the mean value theorem the integrand equals $\frac{\partial f}{\partial x}(\xi_h, t)$ for some point between $x$ and $x+h$, bounded by $g(t)$ uniformly in $h$. As $h \to 0$ it converges pointwise to $\frac{\partial f}{\partial x}(x,t)$, so dominated convergence justifies passing the limit inside the integral.

## Worked example

Compute $F(x) = \int_0^{\infty} e^{-xt}\,dt$ for $x > 0$ and differentiate.

**Step 1.** The integral is $1/x$, so $F'(x) = -1/x^2$.

**Step 2.** Formally, $\int_0^\infty (-t)e^{-xt}dt$; check domination: $t e^{-xt} \le t e^{-\delta t}$ for $x \ge \delta$, which is integrable.

**Step 3.** The computed integral is $\int_0^\infty t e^{-xt}dt = 1/x^2$, matching.

**Answer.** $F'(x) = -1/x^2$, as the theorem predicts.

**Check.** Differentiating $1/x$ gives $-1/x^2$, and the integral of $te^{-xt}$ is $1/x^2$ by the gamma integral at $n = 1$ after substitution $u = xt$.

### Counterexample

Without domination the interchange can fail. Consider $f(x,t) = \frac{x}{x^2 + t^2}$ on $t \in [0,1]$ and near $x = 0$. Formally $\int_0^1 \frac{\partial f}{\partial x}dt$ evaluates to $\frac{1}{1+x^2}$ by direct differentiation of $\arctan(1/x)$, while $F(x) = \arctan(1/x)$ has derivative $-\frac{1}{1+x^2}$ for $x \ne 0$; the sign discrepancy shows the derivative integral does not equal $F'$ when a dominating function fails to exist as $t \to 0$.
