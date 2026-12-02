# Distance in three dimensions

## Adding the third dimension

The distance formula extends to space by adding one more squared difference:

\[
d = \sqrt{(x_2-x_1)^2 + (y_2-y_1)^2 + (z_2-z_1)^2}.
\]

The argument is Pythagoras applied twice: first within one face of the box the two points span, and then across the diagonal. There is nothing new to prove, only one more term.

## A Pythagorean quadruple

The answer is a whole number when the three differences form a Pythagorean quadruple, such as 2, 3 and 6 with distance 7. Those are the choices worth recognising, because otherwise the distance is left as a square root rather than rounded.

Rounding is the mistake to avoid: a distance of \(\sqrt{53}\) is not 7.28, it is \(\sqrt{53}\).

## The same formula everywhere

The same construction gives distance in any number of dimensions, and it is the definition of distance in the coordinate model rather than a theorem about space. A vector's length is the distance from its tail to its head, so the formula is also how a vector's magnitude is computed.

That is why the formula and the Pythagorean theorem are the same fact in two languages, and why neither is really about triangles.

## Theorem (Distance in space)

The distance between (x₁,y₁,z₁) and (x₂,y₂,z₂) is √((Δx)² + (Δy)² + (Δz)²).

## Derivation

Apply the Pythagorean theorem twice: first to the horizontal displacement, then to that and the vertical. The result is the space diagonal of the box with those differences as edges.

## Worked example

Find the distance between (1,2,3) and (4,6,3). **Step 1.** Differences 3, 4, 0. **Step 2.** √(9+16) = 5. **Step 3.** The points share a z-coordinate, so the problem is planar. **Answer.** 5. **Check.** 3-4-5 forms a right triangle in the plane z = 3.
