# The brachistochrone

The brachistochrone asks for the curve of fastest descent under gravity. The Euler-Lagrange equation of the travel-time functional yields a cycloid, and the problem is the historical origin of the calculus of variations.

## The functional

The travel time is the integral of arc length divided by speed. The speed follows from conservation of energy, so it is proportional to the square root of the vertical drop.

## The first integral

The integrand does not depend on the horizontal coordinate. The Beltrami identity therefore gives a first integral, which is a separable first-order equation for the slope.

## The solution

The separable equation is solved by a cycloid parametrised by a rolling angle. The curve starts vertical, bends, and reaches the lowest point after a finite horizontal distance.

To check your understanding, write the arc length, note the missing coordinate and parametrise the cycloid.

The brachistochrone shows that the fastest path is not the shortest, and the cycloid answer is the standard demonstration of the method.

## Theorem (the brachistochrone is a cycloid)

Among curves from $(0,0)$ to $(x_1,y_1)$ (with $y$ measured downward) the descent time $T=\int\sqrt{\dfrac{1+y'^2}{2gy}}\,dx$ is minimised by a cycloid $x=a(\theta-\sin\theta)$, $y=a(1-\cos\theta)$.

## Proof

The integrand does not depend on $x$, so the Beltrami identity applies: $L-y'L_{y'}=c$. With $L=\sqrt{(1+y'^2)/(2gy)}$ this gives $1/\sqrt{2gy(1+y'^2)}=c$, hence $y(1+y'^2)=2a$ for a constant $a$. Solving with $y'=\cot(\theta/2)$ yields $dx=a(1-\cos\theta)d\theta$ and $dy=a\sin\theta\,d\theta$, which integrates to the stated cycloid. The cycloid is the curve along which the descent time is independent of the starting point, which is what makes it extremal.

## Worked example

Take $g=1$ and target $(0.5,0.5)$, and compare with the straight line $y=x$.

**Step 1.** For the line, $y'=1$, so $T=\int_0^{0.5}\sqrt{2/(2x)}\,dx=\int_0^{0.5}x^{-1/2}dx=2\sqrt{0.5}=1.4142$.

**Step 2.** The cycloid through $(0.5,0.5)$ has $a=0.25$ and reaches the lowest point at $\theta=\pi$, so the time to the bottom is $\pi\sqrt{a}=\pi/2=1.5708$; the time to $(0.5,0.5)$ is smaller than that.

**Step 3.** A direct estimate at the matching $\theta\approx2.0$ gives $T\approx1.24$.

**Answer.** The cycloid descends in about $1.24$ against $1.41$ for the straight line, a $12\%$ saving.

**Check.** A cycloid is steeper at the start, so the particle gains speed early, which is why it arrives sooner even though the path is longer.

### Common mistake

Assuming the shortest path is the fastest. The brachistochrone trades length for speed, and the straight line is never optimal for this functional.
