# Area in polar coordinates

## Half the square of the radius

The area swept by a polar curve between two angles is

\[
A = \frac{1}{2}\int_{\alpha}^{\beta} r^2\,d\theta.
\]

The half is the same half that appears in the area of a sector, and it is there because the area element in polar coordinates is a triangle with sides \(r\) and \(r\,d\theta\).

## Why the half

A thin wedge of angle \(d\theta\) has area approximately a triangle with base \(r\,d\theta\) and height \(r\), which is half the product. Summing the wedges gives the integral, and the squared radius is what makes the answer grow fast with distance.

For a constant radius the integral is just half the square of the radius times the angle, which is the fraction of the circle's area that the angle covers.

## Sweeping a region

The formula finds the area swept from the origin, so it applies to a region described by a radius as a function of the angle and not to a region bounded by straight lines. A circle, a cardioid or a rose fits the description; a square does not.

The most common mistake is to integrate the radius rather than its square, which gives a length instead of an area. Checking the units is enough to catch it.

## Theorem (area in polar coordinates)

If a region is bounded by the rays $\theta=\alpha$, $\theta=\beta$ and the curve $r=r(\theta)$, with $r$ continuous and $\beta-\alpha\le2\pi$, its area is
$$A=\frac12\int_\alpha^\beta r(\theta)^2\,d\theta .$$

## Proof

Partition $[\alpha,\beta]$ at $\alpha=\theta_0<\theta_1<\cdots<\theta_n=\beta$. On the subinterval $[\theta_{i-1},\theta_i]$ the region contains the circular sector of radius $m_i=\min r$ and is contained in the sector of radius $M_i=\max r$, where the extrema exist by continuity. A sector of radius $R$ and angle $\Delta\theta$ has area $\tfrac12R^2\Delta\theta$. Hence
$$\sum_i \tfrac12 m_i^2\Delta\theta_i\le A\le\sum_i\tfrac12 M_i^2\Delta\theta_i .$$
Both sums are Riemann sums for $\tfrac12r^2$ on $[\alpha,\beta]$, and refining the partition makes them converge to the same integral, because $r^2$ is continuous. The area is squeezed to that value.

## Worked example

Find the area enclosed by the cardioid $r=1+\cos\theta$.

**Step 1.** The curve closes after $\theta=2\pi$, so
$$A=\frac12\int_0^{2\pi}(1+\cos\theta)^2\,d\theta .$$

**Step 2.** Expand: $1+2\cos\theta+\cos^2\theta$.

**Step 3.** Integrate term by term:
$$\int_0^{2\pi}1\,d\theta=2\pi,\qquad \int_0^{2\pi}2\cos\theta\,d\theta=0,\qquad \int_0^{2\pi}\cos^2\theta\,d\theta=\pi .$$

**Step 4.** Sum inside the bracket: $3\pi$; halve it.

**Answer.** $A=\dfrac{3\pi}{2}\approx4.7124$.

**Check.** The cardioid lies inside the circle $r=2$ (area $4\pi\approx12.566$) and outside the origin, and it is visibly more than half that disc; $4.712$ is consistent. The known value for a cardioid is $\tfrac32\pi a^2$ with $a=1$.

### Common mistake

Integrating $r$ instead of $r^2$. The differential element is a thin triangle of area $\tfrac12r^2d\theta$; using $r\,d\theta$ gives the arc-length element instead and produces a length, not an area.
