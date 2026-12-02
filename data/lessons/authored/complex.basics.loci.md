# Loci in the complex plane

A condition on \(z\) selects a set of points, and the usual conditions are written with moduli: a fixed distance from one point gives a circle, and equal distances to two points give a line.

## A fixed distance from a point

The equation \(|z - z_0| = r\) says that the distance from \(z\) to \(z_0\) is \(r\). The set is the circle centred at \(z_0\) with radius \(r\), and it is a circle rather than a disc because the equality excludes both the interior and the exterior.

For \(|z - (2+3i)| = 4\) the centre is \(2 + 3i\) and the radius is four. The point \(2 + 3i\) is not a solution, its distance to itself is zero.

## Equal distances to two points

The equation \(|z - z_1| = |z - z_2|\) says that \(z\) is as far from \(z_1\) as from \(z_2\). The set is the perpendicular bisector of the segment joining them, because a point is equidistant from two points exactly when it lies on that perpendicular line.

For \(|z - 1| = |z - 5|\) the solution is the line \(\operatorname{Re} z = 3\): every point with real part three is equally far from one and five.

## Reading a description back

Going the other way, "the circle centred at \(i\) with radius two" is \(|z - i| = 2\), and "the perpendicular bisector of 0 and \(4i\)" is \(|z| = |z - 4i|\). Translating in both directions is the skill.

The general condition \(|z - z_1| = k|z - z_2|\) for \(k \neq 1\) gives a circle rather than a line, and the line is the limiting case \(k = 1\).

## Worked example

Describe the locus $|z - 1| = |z + 3i|$ and find its distance from the origin.

**Step 1.** Read it as equal distances to $A = 1$ and $B = -3i$.

**Step 2.** The locus is the perpendicular bisector of segment $AB$, whose midpoint is $\frac{1 - 3i}{2}$.

**Step 3.** The direction of $AB$ is $-3i - 1 = -1 - 3i$, so the bisector is perpendicular to that.

**Step 4.** Squaring: $(x-1)^2 + y^2 = x^2 + (y+3)^2$, giving $-2x + 1 = 6y + 9$, so $x + 3y = -4$.

**Answer.** The line $x + 3y = -4$, at distance $\frac{4}{\sqrt{10}} \approx 1.265$ from the origin.

**Check.** The midpoint $\left(\tfrac12, -\tfrac32\right)$ satisfies $0.5 + 3(-1.5) = 0.5 - 4.5 = -4$, so it lies on the line.

## Derivation

The equation $|z - a| = |z - b|$ says the squared distances are equal, and expanding gives a linear equation because the quadratic terms $x^2 + y^2$ cancel. The general locus $|z - a| = r$ is a circle, and $|z - a| = k|z - b|$ with $k \ne 1$ is an Apollonius circle whose centre lies on the line $ab$; the case $k = 1$ degenerates to the perpendicular bisector, a line, which can be regarded as a circle through the point at infinity.
