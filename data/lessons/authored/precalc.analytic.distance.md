# Distance between two points

## The distance formula

The distance between two points is

\[
d = \sqrt{(x_2 - x_1)^2 + (y_2 - y_1)^2}.
\]

The two differences are the legs of a right triangle whose hypotenuse joins the points, and the formula is the Pythagorean theorem applied to that triangle.

For \((1,2)\) and \((4,6)\) the differences are 3 and 4, so the distance is \(\sqrt{9 + 16} = 5\).

## It is the Pythagorean theorem

Reading the formula as a theorem rather than as something to memorise is what makes it usable in three dimensions: adding a third squared difference gives the distance in space, and the same argument with one more leg applies.

The order of subtraction does not matter, because each difference is squared, which is why the formula is symmetric in the two points.

## Midpoints and the same idea

The midpoint of a segment is the average of the endpoints, \(\left(\frac{x_1+x_2}{2}, \frac{y_1+y_2}{2}\right)\), which is the same "add the coordinates" idea as the distance formula's differences, applied by averaging instead of subtracting.

Both are the plane's arithmetic: points are added and scaled coordinate by coordinate, and the distance formula is the length of a difference.

## Theorem (the distance formula)

For points $P(x_1,y_1)$ and $Q(x_2,y_2)$ in the plane, the distance is
$|PQ| = \sqrt{(x_2-x_1)^2 + (y_2-y_1)^2}$.

## Proof

Draw the horizontal segment from $P$ to $(x_2,y_1)$ and the vertical segment from there to $Q$. They meet at a right angle and have lengths $|x_2-x_1|$ and $|y_2-y_1|$, so the right triangle with hypotenuse $PQ$ has legs of those lengths. Pythagoras gives $|PQ|^2 = (x_2-x_1)^2+(y_2-y_1)^2$, and a squared length is non-negative, so taking the positive root gives the formula.

## Worked example

Find the distance from $P(3,-2)$ to $Q(-1,5)$.

**Step 1.** The horizontal change is $-1-3 = -4$ and the vertical change is $5-(-2) = 7$.

**Step 2.** Square both: $16$ and $49$.

**Step 3.** Add and take the root: $|PQ| = \sqrt{16+49} = \sqrt{65}$.

**Answer.** $\sqrt{65} \approx 8.062$.

**Check.** The estimate by eye: the point is about four left and seven up, and $\sqrt{4^2+7^2}$ is a little over seven, consistent with $8.06$.

### Common mistake

Subtracting the coordinates in different orders for the two squares. The formula squares each difference, so the order may differ but the pairing may not: mixing $x_2-x_1$ with $y_1-y_2$ still works because of the squares, but writing $(x_2-x_1)^2 + (y_2+y_1)^2$ does not.
