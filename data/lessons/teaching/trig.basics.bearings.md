# Bearings and Navigation

**Bearing:** a direction given as an angle measured clockwise from north, always between 0 and 360 degrees, so a course can be stated without reference to a coordinate grid.

## Measuring from north

A bearing fixes the starting direction at north and measures clockwise, so north is 0 degrees, east is 90, south is 180 and west is 270. The clockwise convention means a bearing is never negative and never exceeds 360, which makes two courses easy to compare. A bearing names a ray from the observer, so it describes a direction of travel rather than a position, and the return journey from the destination has a different bearing.

## Converting from a described course

Many problems describe a course as a turn from north or south toward east or west, such as thirty degrees east of north. That description converts to a bearing by measuring from north clockwise: a course east of north keeps the angle, a course east of south is 180 minus the angle, a course west of south is 180 plus the angle, and a course west of north is 360 minus the angle. Each case places the ray in one quadrant, and the four formulas are the four quadrants written out.

## Bearings in triangle problems

Bearings turn navigation into trigonometry because a course and a distance form a side of a triangle. Two legs of a journey with known bearings give the included angle between them, and the law of cosines then gives the direct distance back, while the law of sines gives the bearing of the return leg. The return bearing is the outbound bearing plus or minus 180 degrees, reduced into the first full turn, which is the same reversal that coterminal angles describe.

## Theorem (Bearings and the resolution of displacement)

A three-figure bearing measures clockwise from north. A displacement of length $d$ at bearing $\beta$ has components $d\sin\beta$ east and $d\cos\beta$ north. Composing displacements at bearings adds vectors, and the resulting bearing is recovered by $\arctan$ with quadrant correction.

## Proof

The north direction is the reference axis, and the angle is measured clockwise from it, so the component along north is $\cos\beta$ and along east is $\sin\beta$ by the right-triangle definitions with the complementary angle. Displacements are free vectors and add componentwise, and the resultant's bearing is found from its components with the signs selecting the quadrant.

## Worked example

A walker goes $5$ km on bearing $030^\circ$ then $3$ km on bearing $120^\circ$.

**Step 1.** First leg: $(2.5, 4.330)$ east and north.

**Step 2.** Second leg: $(2.598, -1.5)$.

**Step 3.** Resultant $(5.098, 2.830)$, distance $\sqrt{25.99 + 8.01} = \sqrt{34} \approx 5.83$ km, bearing $\arctan(5.098/2.830) \approx 061^\circ$.

**Answer.** Net displacement $5.83$ km on bearing about $061^\circ$.

**Check.** Both legs have positive east component and the resultant is northeast, consistent with the bearing between $30^\circ$ and $120^\circ$.

### Counterexample

Bearings and standard angles run in opposite directions, so using a bearing as if it were measured counterclockwise from east reverses the map. A displacement on bearing $090^\circ$ goes due east, whereas a polar angle of $90^\circ$ also points north; treating them as the same sends the walker in the wrong direction. Mixing the conventions is a frequent navigational error.
