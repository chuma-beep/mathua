# Circle inversion

Inversion in a circle sends a point along the ray from the centre to a point whose distances multiply to the squared radius. Circles and lines transform into each other.

## The defining product

A point at distance d from the centre maps to a point at distance d prime on the same ray, with d times d prime equal to R squared.

## Lines and circles

A line not through the centre inverts to a circle through the centre, and a circle through the centre inverts to a line. A circle not through the centre inverts to another circle.

## Angles and distances

Inversion preserves angles but reverses orientation. Distances are not preserved, which is why the product of the two radial distances is the useful invariant.

To check your understanding, square the radius, invert a line and preserve the angle.

Inversion is governed by the product of radial distances.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Circle inversion)

Inversion in a circle of centre O and radius r sends P to P′ on ray OP with OP·OP′ = r². It maps circles through O to lines not through O, and other circles to circles.

## Derivation

The defining relation makes the map an involution and preserves angles. A circle through the centre becomes a line because points near O are sent far away, and the limiting image is a line; the general circle case follows by the same power relation applied to both intersection points.

## Worked example

Invert the point (4,0) in the circle of radius 2 centred at the origin. **Step 1.** OP = 4 and OP·OP′ = 4. **Step 2.** OP′ = 1. **Step 3.** The image is (1,0). **Answer.** (1,0). **Check.** Inverting again: 1 × 4 = 4, recovering the original point.
