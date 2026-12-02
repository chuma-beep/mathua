# Volumes from known cross-sections

## Slicing the solid

When every cross-section perpendicular to an axis is known, the volume is the integral of that area along the axis:

\[
V = \int_a^b A(x)\,dx.
\]

A solid whose sections are squares of side \(x\) has sections of area \(x^2\), so its volume over an interval starting at zero is a third of the cube of the endpoint.

## The integral of the area

The formula is the same reasoning as for a solid of revolution, with the area supplied directly instead of being computed from a radius. Solids of revolution are the special case where every section is a disc, and the cross-section method is the general one.

The step worth slowing down for is expressing the cross-section's area in terms of the axis variable: the side or radius usually comes from a curve the problem gives, and it is a function of \(x\) rather than a constant.

## Choosing the axis

The sections decide which variable integrates. Slicing perpendicular to the \(x\)-axis integrates in \(x\), and a solid better described by horizontal slices integrates in \(y\). Both give the same volume, but one is usually far easier.

For a solid with known sections the choice is not free, though: the sections are given at a particular orientation, and the integral must run along the direction they are stacked in.

## Theorem (volume by slicing)

Let a solid occupy the region between $x=a$ and $x=b$, with cross-sectional
area $A(x)$ perpendicular to the $x$-axis. If $A$ is integrable, the volume is
$$ V=\int_a^b A(x)\,dx . $$

## Proof

Partition $[a,b]$ into $n$ pieces of length $\Delta x=(b-a)/n$. Between
$x_{i-1}$ and $x_i$ the solid lies inside a slab of volume at most
$M_i\Delta x$ and contains one of volume at least $m_i\Delta x$, where $M_i$
and $m_i$ are the maximum and minimum of $A$ on the piece. Summing,
$$ \sum m_i\Delta x\le V\le\sum M_i\Delta x . $$
Both sums converge to $\int_a^bA(x)dx$ because $A$ is integrable, and the
inequality is squeezed to equality.

## Worked example

Find the volume of the square pyramid with base $3\times3$ and height $4$,
apex above the centre of the base.

**Step 1.** Place the apex at height $y=0$ and the base at $y=4$. At height
$y$ the horizontal section is a square whose side is proportional to $y$:
side $= \frac34 y$.

**Step 2.** The cross-sectional area is $A(y)=\left(\frac34y\right)^2=\frac{9}{16}y^2$.

**Step 3.** Integrate:
$$ V=\int_0^4\frac{9}{16}y^2dy=\frac{9}{16}\cdot\frac{64}{3}=12 . $$

**Answer.** $V=12$ cubic units.

**Check.** The pyramid formula gives $\frac13(\text{base area})(\text{height}) =\frac13\cdot9\cdot4=12$.

### Common mistake

Using the full base area at every height, which gives $A\cdot h=9\cdot4=36$
and describes a prism, not a pyramid. The cross-section must scale with the
distance to the apex.
