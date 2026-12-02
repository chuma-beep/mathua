# Polar spherical triangles

The polar triangle of a spherical triangle has its vertices at the poles of the original sides, so its angles are the supplements of the original sides.

## The polar construction

For a triangle with vertices \(A\), \(B\) and \(C\), take the pole of side \(BC\) that lies on the
same side of that side as \(A\), naming it \(A'\). Do the same for the other two sides. Every side
of the polar triangle is the supplement of an angle of the original, so an angle of 60 degrees
produces a side of 120 degrees.

## Sides from angles

The correspondence runs both ways, so \(a' = 180 - A\) in degrees always. A triangle with angles
70, 80 and 90 has polar sides 110, 100 and 90. The polar triangle of a triangle with a right angle
therefore has a side of 90 degrees, so the polar of a right triangle is again right.

## Summing the polar sides

Adding the three relations gives \(a' + b' + c' = 540 - (A + B + C)\). For the triangle with
angles 70, 80 and 90 the polar sides sum to 300, which is 540 - 240. The polar angle sum runs the
other way: if the original sides are 60, 70 and 80, summing to 210, the polar angles are 120, 110
and 100 and sum to 330, which is 540 - 210.

The two triangles carry exactly the same information with sides and angles exchanged.

## Theorem (Polar triangles)

Given a spherical triangle with sides $a, b, c$ and angles $A, B, C$, its polar triangle has sides $\pi - A$, $\pi - B$, $\pi - C$ and angles $\pi - a$, $\pi - b$, $\pi - c$. Every identity for sides corresponds to one for angles.

## Proof

Take the poles of the three sides, choosing the hemisphere containing the triangle. The arc between two poles is the supplement of the angle between the sides, by the geometry of great circles and their poles, so the sides of the polar triangle are the supplements of the original angles. Applying the same construction to the polar triangle returns the original, which gives the angle statement.

## Worked example

A spherical triangle has angles $A = 70^\circ$, $B = 80^\circ$, $C = 90^\circ$. Give its polar triangle.

**Step 1.** Polar sides: $110^\circ$, $100^\circ$, $90^\circ$.

**Step 2.** The sum of the original angles is $240^\circ$, so the polar sides sum to $540 - 240 = 300^\circ$.

**Step 3.** This exceeds $180^\circ$ but is below $540^\circ$, as required for a spherical triangle.

**Answer.** The polar triangle has sides $110^\circ$, $100^\circ$ and $90^\circ$.

**Check.** The polar sides must sum between $180^\circ$ and $540^\circ$, and $300^\circ$ lies in that range, confirming validity.

### Counterexample

The polar triangle is not the antipodal triangle, and replacing vertices by antipodes gives a congruent copy rather than the dual. The antipodal map sends every side to its supplement only in special cases; in general the polar sides are supplements of the angles, not of the sides. Conflating the two constructions breaks the duality between the sine and cosine laws.
