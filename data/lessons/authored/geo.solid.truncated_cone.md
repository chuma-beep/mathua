# Truncated cones

A truncated cone is the part of a cone between two parallel planes. Its volume depends on the two radii and the height between them.

## The volume formula

A frustum with radii R and r and height h has volume pi h over 3 times R squared plus R r plus r squared.

## The quadratic factor

The factor R squared plus R r plus r squared is the average of the three pairwise products of the two radii. It reduces to three r squared when the radii are equal.

## Slant height

The slant height is the hypotenuse of a right triangle with legs equal to the height and the difference of the radii.

To check your understanding, square both radii, set the radii equal and form the right triangle.

A frustum volume interpolates between two cylinders.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Truncated cone by slicing)

A cone cut by a plane parallel to its base yields a smaller similar cone on top and a frustum below, with linear dimensions in the ratio of the distances from the apex.

## Derivation

Similarity of the two cones fixes every length ratio, so the top radius and height are proportional to the distance from the apex. Volumes then follow from the cone formula and the difference rule.

## Worked example

A cone of height 12 and radius 4 is cut 3 units from the apex. Find the top radius. **Step 1.** The ratio is 3/12 = 1/4. **Step 2.** Radius 4·1/4 = 1. **Step 3.** The top cone has height 3. **Answer.** Radius 1. **Check.** The small cone is similar with scale 1/4, so its volume is 1/64 of the original.
