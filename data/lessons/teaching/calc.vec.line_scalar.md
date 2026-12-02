# Scalar Line Integrals

**Scalar line integral:** the integral of a scalar function along a curve, with the arc length element, giving the total of the function weighted by length.

## The arc length element

A scalar line integral accumulates the values of a function along a curve, weighting each small piece by its length. When the curve is given parametrically the arc length element is the length of the velocity vector times the differential of the parameter, so the integral becomes an ordinary one-variable integral of the function times that speed. Unlike the flux and work integrals, the scalar line integral does not care about the direction of travel, because it depends only on the arc length element, which is nonnegative.

## Computing along a segment

Along a straight segment from the origin the coordinates are constant multiples of the parameter and the speed is constant, so the integral of a coordinate reduces to the integral of a linear function over the unit parameter interval. The value is the arc length times the average of the coordinate along the segment. This is why the scalar integral of a coordinate over a straight segment is a simple product, and why the Pythagorean lengths of common segments reappear in the answers.

## Mass, average and arc length

Taking the function to be one gives the arc length of the curve, the simplest scalar line integral. Taking it to be a density per unit length gives the total mass of a wire, and dividing by the arc length gives the average density. The scalar line integral therefore generalises the length of a curve in the same way that the definite integral generalises the length of an interval, and it is the prerequisite for the work integral, which adds direction.

## Theorem (scalar line integral)

For a piecewise smooth curve $C$ parametrised by $r(t)$, $a \le t \le b$, and a continuous scalar field $f$,
$$\int_C f\,ds = \int_a^b f(r(t))\,|r'(t)|\,dt,$$
and the value does not depend on the parametrisation used, provided it traces $C$ once.

## Proof

Arc length is additive over a partition of $C$: the length of a small arc from $r(t_{i-1})$ to $r(t_i)$ is approximately $|r'(c_i)|\Delta t_i$. Choosing a sample point on each arc and forming $\sum f(r(c_i))\,|r'(c_i)|\Delta t_i$ gives Riemann sums for the stated integral. Reparametrising by $t = \phi(s)$ with $\phi' > 0$ multiplies $|r'|\,dt$ by $\phi'$ inside and outside, and the substitution rule makes the two integrals equal; a decreasing $\phi$ reverses orientation but $|r'|$ and $ds$ are both unsigned, so the value is unchanged.

## Worked example

Compute $\int_C (x + y)\,ds$ along the straight segment from $(0,0)$ to $(1,1)$.

**Step 1.** Parametrise $r(t) = (t,t)$ for $0 \le t \le 1$.

**Step 2.** $r'(t) = (1,1)$ and $|r'(t)| = \sqrt2$.

**Step 3.** $f(r(t)) = t + t = 2t$.

**Step 4.** $\int_0^1 2t\sqrt2\,dt = \sqrt2\,[t^2]_0^1 = \sqrt2$.

**Answer.** $\sqrt2 \approx 1.4142$.

**Check.** The segment has length $\sqrt2$ and $x + y$ runs linearly from $0$ to $2$, so its average along the segment is $1$; length times average gives $\sqrt2$. Reparametrising with $r(s) = (2s, 2s)$ on $0 \le s \le \tfrac12$ gives $|r'| = 2\sqrt2$ and $\int_0^{1/2} 4s \cdot 2\sqrt2\,ds = \sqrt2$, the same.

### Common mistake

Using $ds = dt$ instead of $ds = |r'|\,dt$, which drops the speed factor and makes the answer depend on the parametrisation. For this segment that error returns $1$ instead of $\sqrt2$.
