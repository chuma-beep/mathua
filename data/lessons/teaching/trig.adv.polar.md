# Polar Coordinates

**Polar coordinates:** a way to name a point by its distance from the origin and the angle of the ray to it, instead of by horizontal and vertical distances.

## The two coordinate systems

A polar coordinate pair gives a radius and an angle, and the point lies that far along the ray at that angle. The radius is measured from the origin and the angle from the positive horizontal axis, counterclockwise. The same point has infinitely many polar names, because adding a whole turn to the angle changes nothing, and a negative radius points the opposite way along the ray. Cartesian coordinates are unique, so the passage between the systems needs care.

## Converting to Cartesian

The horizontal coordinate is the radius times the cosine of the angle and the vertical coordinate is the radius times the sine of the angle, which is just the definition of the sine and cosine on a circle of that radius. Converting back, the radius is the square root of the sum of the squares and the angle is the inverse tangent of the ratio, placed in the correct quadrant by the signs of the two coordinates. The inverse tangent alone loses the quadrant, so the signs must be used as well.

## Exact values

At the special angles the cosine and sine are exact fractions, so a polar point converts without a calculator. An angle of sixty degrees has a cosine of one half, so a radius of six gives a horizontal coordinate of three, and an angle of one hundred twenty degrees has a cosine of minus one half, giving minus three for the same radius. Choosing the radius to clear the denominator keeps the answer an integer, which is why the exercises use multiples that divide evenly.

## Theorem (Polar coordinates and conversion)

A point with polar coordinates $(r, \theta)$ has Cartesian coordinates $(r\cos\theta, r\sin\theta)$. Conversely, $r = \sqrt{x^2+y^2}$ and $\theta$ is the angle of the point, with the sign of $r$ allowing a point to be represented by more than one pair.

## Proof

The definitions are the component formulas of a vector of length $|r|$ along the ray at angle $\theta$, with negative $r$ pointing in the opposite direction. The conversion back uses the distance formula for $r$ and the arctangent with quadrant correction for $\theta$. Non-uniqueness follows because adding $2\pi$ to $\theta$, or replacing $(r,\theta)$ by $(-r, \theta+\pi)$, gives the same point.

## Worked example

Convert $(-2, 2\sqrt3)$ to polar form.

**Step 1.** $r = \sqrt{4 + 12} = 4$.

**Step 2.** The point is in the second quadrant with reference angle $\arctan(\sqrt3) = \pi/3$.

**Step 3.** So $\theta = 2\pi/3$.

**Answer.** The polar form is $(4, 2\pi/3)$.

**Check.** $4\cos(2\pi/3) = -2$ and $4\sin(2\pi/3) = 2\sqrt3$, matching the Cartesian point.

### Counterexample

Polar representation is not unique, and a single angle range is a convention rather than a mathematical fact. The point $(1,0)$ is $(1,0)$, $(1,2\pi)$ and $(-1,\pi)$, and equations in polar form can have duplicate solutions for this reason. A solver that assumes uniqueness will overcount or misstate the solution set.
