# Volumes by known cross sections

## Slicing a solid

A solid is sliced by planes perpendicular to an axis. Each slice has a known area \(A(x)\). A block of length 3 with square sections of side 2 has area 4 at every slice, so its volume is 12. Summing thin slabs and taking the limit turns that count into an integral.

## The volume integral

The volume is \(V = \int_a^b A(x)\,dx\). For a solid on the interval from 0 to 2 with square sections of side \(x\), the area is \(x^2\), so \(V = \int_0^2 x^2 dx = 8/3 \approx 2.667\). The unit check is a length cubed, here \(2^3/3\).

## Square cross sections

A square-section solid on the region between \(y = x\) and \(y = x^2\) has side \(x - x^2\). The volume is \(\int_0^1 (x-x^2)^2 dx = 1/3 - 1/2 + 1/5 = 1/30 \approx 0.0333\). The small value is right, since the widest slice has side 0.25 at \(x = 1/2\).

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

The base of a solid is the region between $y=x$ and $y=x^2$ for $0\le x\le 1$. Cross sections perpendicular to the $x$-axis are equilateral triangles with one side in the base.

At position $x$ the side length is the vertical gap $s(x)=x-x^2$. The area of an equilateral triangle of side $s$ is $\frac{\sqrt3}{4}s^2$, so

$$A(x)=\frac{\sqrt3}{4}(x-x^2)^2.$$

Then

$$V=\frac{\sqrt3}{4}\int_0^1 (x-x^2)^2\,dx=\frac{\sqrt3}{4}\left(\frac13-\frac12+\frac15\right)=\frac{\sqrt3}{4}\cdot\frac{1}{30}=\frac{\sqrt3}{120}\approx 0.01443.$$

The solid is thin because the base region is thin: the largest gap is $1/4$ at $x=1/2$.

## Derivation

Slice the solid by planes perpendicular to the $x$-axis at $a=x_0<x_1<\dots<x_n=b$. On the slab between $x_{i-1}$ and $x_i$, the cross-sectional area varies, but it is bounded between the minimum $m_i$ and the maximum $M_i$ on that interval. The slab volume therefore lies between $m_i\Delta x_i$ and $M_i\Delta x_i$, and

$$\sum m_i\Delta x_i\le V\le \sum M_i\Delta x_i.$$

When the area function is continuous, both Riemann sums converge to $\int_a^b A(x)\,dx$ as the mesh shrinks. The volume is therefore the integral of the cross-sectional area, whatever the shape of the section, because only its area enters the bound.
