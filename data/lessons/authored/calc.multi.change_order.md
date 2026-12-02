# Changing the order of integration

## Two ways to describe a region

A region in the plane can be written as limits in two orders. A triangle below the line \(y = x\) is described from \(y = 0\) to \(y = x\) with \(x\) running over an interval, or from \(x = y\) to \(x\) up to the widest point with \(y\) running over its own interval.

The value of the integral is the same either way, but the work is not: one order often gives an inner integral that can be evaluated and the other does not.

## Writing the other limits

The way to swap is to draw the region and read off the new limits from the picture, not to manipulate the old ones algebraically. For a triangle the swapped limits turn a constant upper limit into a variable one and vice versa, which is the whole content of the change.

Getting the new limits right is the entire difficulty, and the check is that the two descriptions cover the same region: a point inside one is inside the other.

## Why the value does not change

Fubini's theorem says that for a continuous function on the region the two iterated integrals agree, so the order is a matter of convenience rather than correctness. The theorem needs the function to be reasonable on the region, which is why a discontinuity inside would have to be handled by splitting the region.

The practical use is not to change the answer but to find the order in which the inner integral is doable, and a region whose first order gives an impossible antiderivative is the standard reason to swap.

## Theorem (reversing the order of integration)

If $f$ is continuous on $D=\{(x,y):a\le x\le b,\ g_1(x)\le y\le g_2(x)\}$ and $D$ can also be written $\{(x,y):c\le y\le d,\ h_1(y)\le x\le h_2(y)\}$, then
$$\int_a^b\!\!\int_{g_1(x)}^{g_2(x)} f\,dy\,dx=\int_c^d\!\!\int_{h_1(y)}^{h_2(y)} f\,dx\,dy.$$

## Proof

Both iterated integrals equal $\iint_D f\,dA$ by the type I and type II forms of Fubini over a region, and the double integral over $D$ does not depend on the description of $D$. The hypotheses needed are exactly that $f$ is continuous on the closed region and that both descriptions have continuous bounding functions, which is what makes each iterated integral exist.

## Worked example

Evaluate $\displaystyle\int_0^1\!\!\int_x^1 e^{y^2}\,dy\,dx$, which has no elementary antiderivative in $y$.

**Step 1.** Sketch $D$: $0\le x\le1$ and $x\le y\le1$, the triangle with vertices $(0,0)$, $(1,1)$, $(0,1)$.

**Step 2.** Rewrite as type II: $0\le y\le1$ and $0\le x\le y$.

**Step 3.** Reverse:
$$\int_0^1\!\!\int_0^y e^{y^2}\,dx\,dy=\int_0^1 y e^{y^2}\,dy.$$

**Step 4.** Substitute $u=y^2$, $du=2y\,dy$:
$$\int_0^1 y e^{y^2}\,dy=\frac12\left[e^{u}\right]_0^1=\frac{e-1}{2}.$$

**Answer.** The integral equals $\dfrac{e-1}{2}\approx0.85914$.

**Check.** The integrand is positive and the triangle has area $\tfrac12$, while $1\le e^{y^2}\le e$ on $D$, so the value must lie in $[\tfrac12,\tfrac{e}{2}]\approx[0.5,1.359]$; $0.859$ does.

### Common mistake

Reversing the limits without reversing the inequalities. Writing $\int_0^1\int_0^y$ while keeping $y$ as the inner variable produces a meaningless expression; after the swap the inner variable is $x$.
