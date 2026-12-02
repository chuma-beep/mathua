# Area of a spherical polygon

On a sphere of unit radius the area of a spherical polygon equals its angle excess, the amount by which its angle sum exceeds the plane value.

## Excess of a polygon

For a polygon with \(n\) sides the plane angle sum is \((n-2)180\) degrees; the excess is the
difference. A quadrilateral on the unit sphere with angles 100, 110, 120 and 130 degrees has sum
460, against a plane sum of 360, so its excess is 100 degrees. In radians that is
\(100\pi/180 \approx 1.745\). The area is 1.745 square units.

## Equal-angle polygons

When every angle is equal the excess is easy to read. A regular pentagon with each angle 120
degrees has sum 600 against a plane sum of 540, so the excess is 60 degrees, which is about 1.047
radians. A regular hexagon would need each angle above 120 degrees to enclose any area, since 120
is the plane value.

## From excess to area

On a sphere of radius \(R\) the area is \(R^{2}\) times the excess in radians. The quadrilateral
above, on a sphere of radius 2, has area \(4(1.745) \approx 6.981\). A lune with angle 60 degrees
has excess 120 degrees, because both of its angles count. Its area on the unit sphere is
\(4\pi(60/360) \approx 2.094\).

Measure the excess in radians before multiplying by the square of the radius.

## Theorem (Area of a spherical polygon)

A spherical $n$-gon on a sphere of radius $R$ has area $R^2\left(\sum_{i=1}^{n} A_i - (n-2)\pi\right)$, where $A_i$ are its interior angles. The bracket is the spherical excess of the polygon.

## Proof

Triangulate the polygon from one vertex into $n-2$ spherical triangles. Each triangle has area $R^2(A+B+C-\pi)$ by the excess formula, and the sum of all the triangle angles equals the sum of the polygon's interior angles plus the angles at the interior diagonals, which cancel in pairs since each diagonal contributes a straight angle $\pi$ at each of its two sides. Adding the $n-2$ triangle excesses gives the stated expression.

## Worked example

A spherical quadrilateral on the unit sphere has angles $90^\circ$, $100^\circ$, $110^\circ$ and $120^\circ$. Find its area.

**Step 1.** The angle sum is $420^\circ = 7\pi/3$.

**Step 2.** For $n = 4$ the subtracted term is $(n-2)\pi = 2\pi$.

**Step 3.** The excess is $7\pi/3 - 2\pi = \pi/3$.

**Answer.** The area is $\pi/3 \approx 1.047$ square units.

**Check.** The quadrilateral splits into two triangles, each with a positive excess, and their excesses sum to $\pi/3$, consistent with the formula.

### Counterexample

The formula fails for a polygon whose edges are not great-circle arcs, so convexity on the sphere is part of the setting. A quadrilateral bounded by small circles, such as a latitude rectangle near the pole, has area governed by the curvature of the boundary, not by the angle excess. The Gauss–Bonnet theorem with a geodesic curvature term is needed there, and the excess formula assumes geodesic edges.
