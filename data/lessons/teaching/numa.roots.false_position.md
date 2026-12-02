# The Method of False Position

**False position:** like the secant method, but the new point is chosen to keep the root bracketed, so convergence is guaranteed and often faster than bisection.

## Interpolating inside a bracket

False position starts with two points whose function values have opposite signs. It takes the intercept of the line joining them as a trial point, then keeps the half of the bracket that still contains the sign change. The interpolation uses the sizes of the function values, unlike bisection, which ignores them.

## Worked: why it can be slow

If the function is very curved, the interpolated point can land very close to one endpoint, so that endpoint barely moves for many iterations while the other creeps toward the root. The bracket stays valid, but one side may take a long time to close. The method is therefore dependable but can stall when the curve is far from a line.

## Compared with its cousins

Bisection converges linearly but ignores the function values; false position uses them and usually beats it. The secant method uses them too but drops the bracket, gaining speed and losing the guarantee. Newton is faster still but needs the derivative. Each method trades a guarantee for speed, and false position sits in the middle.

## Theorem (the false position (regula falsi) update)

The secant through $(a,f(a))$ and $(b,f(b))$ meets the axis at
$$c=\frac{af(b)-bf(a)}{f(b)-f(a)},$$
and replacing the endpoint whose sign matches $f(c)$ keeps a bracket; the method converges superlinearly but may stall on one side.

## Proof

The formula is the linear interpolation of the two function values set to zero: solving $f(a)+(f(b)-f(a))(c-a)/(b-a)=0$ for $c$ gives the displayed expression. Keeping the subinterval on which the sign changes preserves a bracket by the intermediate value theorem, and the error of linear interpolation is $O(h^2)$ in the bracket width, giving faster than bisection when the function is smooth.

## Worked example

One step for $x^3-x-2$ on $[1,2]$.
**Step 1.** $f(1)=-2$, $f(2)=4$.
**Step 2.** $c=(1\cdot4-2\cdot(-2))/(4-(-2))=8/6=1.3333$.
**Step 3.** $f(1.3333)=2.3704-1.3333-2=-0.9629<0$, so the new bracket is $[1.3333,2]$.

**Answer.** first iterate $c=1.3333$, bracket $[1.3333,2]$.

**Check.** The estimate moved $0.33$ toward the root $1.5214$ in one step, where bisection moves $0.5$ but without using the values.

### Common mistake

Updating the same endpoint every time, which happens when the function is convex and makes one side converge to the boundary; a modified rule switches sides.
