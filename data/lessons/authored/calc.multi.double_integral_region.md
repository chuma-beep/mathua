# Double integrals over a general region

## Describing the region

A double integral over a region that is not a rectangle is computed by letting one variable's limits depend on the other. A region of type I is one where \(a \le x \le b\) and, for each \(x\), \(g_1(x) \le y \le g_2(x)\).

The inner integral's limits are then functions rather than numbers, and they are evaluated in the variable the outer integral has already fixed.

## Setting the limits

For the triangle \(0 \le y \le x \le 4\), integrating in \(y\) first runs from 0 to \(x\), and then \(x\) runs from 0 to 4. With the integrand 1 the value is the area, \(16/2 = 8\).

Writing the region down as inequalities before integrating is the step that prevents a wrong answer, because a limit of integration that is a constant where it should be a function is the usual mistake.

## Choosing an order that fits

A region can usually be described either way, and one description often gives simpler limits. A triangle bounded by the axes and a line is easy in both, but a region bounded by a parabola and a line is usually easier in the variable whose limits are constant.

The order does not change the value, by Fubini's theorem, but it changes how much work the inner integral is.

## Theorem (iterated integrals over a type I region)

Let $D=\{(x,y):a\le x\le b,\ g_1(x)\le y\le g_2(x)\}$ with $g_1,g_2$ continuous and $g_1\le g_2$. If $f$ is continuous on $D$, then
$$\iint_D f\,dA=\int_a^b\!\!\int_{g_1(x)}^{g_2(x)} f(x,y)\,dy\,dx.$$

## Proof

Enclose $D$ in a rectangle $R=[a,b]\times[c,d]$ and extend $f$ by zero off $D$. The extension is bounded and its discontinuities lie on the graphs of $g_1$ and $g_2$, which have area zero as graphs of continuous functions. A bounded function whose discontinuities form a set of area zero is Riemann integrable, so $\iint_R f=\iint_D f$. On each vertical line the inner integral equals the integral of the extended function, and Fubini on the rectangle gives the stated formula. The same argument with the roles of $x$ and $y$ interchanged gives the type II version.

## Worked example

Let $D$ be the triangle $0\le x\le 1$, $0\le y\le x$. Compute $\iint_D xy\,dA$.

**Step 1.** Integrate in $y$ at fixed $x$:
$$\int_0^x xy\,dy=x\cdot\frac{x^2}{2}=\frac{x^3}{2}.$$

**Step 2.** Integrate in $x$:
$$\int_0^1 \frac{x^3}{2}\,dx=\frac{1}{8}.$$

**Answer.** $\iint_D xy\,dA=\tfrac18$.

**Check.** In type II form $D$ is $0\le y\le 1$, $y\le x\le 1$:
$$\int_0^1\!\!\int_y^1 xy\,dx\,dy=\int_0^1 y\cdot\frac{1-y^2}{2}\,dy=\frac12\left(\frac12-\frac14\right)=\frac18.$$

### Common mistake

Writing constant limits on the inner integral. The inner limits must be functions of the outer variable; constants describe a rectangle, not the triangle.
