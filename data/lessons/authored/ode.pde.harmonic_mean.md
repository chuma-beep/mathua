# The harmonic mean value property

A harmonic function equals its average over every sphere centred inside its domain. The mean value property is equivalent to harmonicity and gives the maximum principle without any differentiability argument.

## Average over a circle

For a point inside the domain, the average of the function over a circle centred at that point equals the value at the centre. The radius must be small enough that the whole circle stays in the domain.

## Consequence for maxima

An average cannot exceed the largest value on the circle. If a harmonic function attained a strict interior maximum, a small circle around it would average to something smaller, which contradicts the property.

## The converse

If the mean value property holds for every sufficiently small sphere then the function is harmonic. Expanding the average in powers of the radius isolates the Laplacian as the first non-vanishing coefficient.

To check your understanding, write the circular average, bound the average by the maximum and expand the average in the radius.

The property converts a differential equation into an averaging rule, and the averaging rule is what makes harmonic functions so rigid.

## Theorem (mean value property)

A harmonic function $u$ satisfies $u(a)=\frac{1}{2\pi r}\oint_{|x-a|=r}u\,dS$ and $u(a)=\frac{1}{\pi r^2}\int_{|x-a|\le r}u\,dA$ for every disc inside its domain.

## Proof

Let $A(r)$ be the circle average. Using the divergence theorem, $A'(r)=\frac{1}{2\pi r}\int_{|x-a|\le r}\Delta u\,dA=0$, so $A$ is constant, and continuity gives $A(r)\to u(a)$ as $r\to0$. The area form follows by integrating the circle averages with weight $2\pi r$ and dividing by the area.

## Worked example

For $u(x,y)=x^2-y^2$ on the unit disc centred at the origin.

**Step 1.** $u_{xx}=2$ and $u_{yy}=-2$, so $\Delta u=0$: harmonic.

**Step 2.** On the circle $r=1$, $u=\cos^2\theta-\sin^2\theta=\cos2\theta$.

**Step 3.** The average $\frac{1}{2\pi}\int_0^{2\pi}\cos2\theta\,d\theta=0$, matching $u(0,0)=0$.

**Answer.** The circle average is 0 for every radius, equal to the value at the centre.

**Check.** At $r=\frac12$ the average of $\frac14\cos2\theta$ is again 0.

### Common mistake

Applying the property to a function that is merely continuous, or outside the domain of harmonicity. Near a singularity, as with $\log r$ at the origin, it fails.
