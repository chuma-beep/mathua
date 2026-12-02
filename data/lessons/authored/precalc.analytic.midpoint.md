# The midpoint formula

The midpoint of a segment averages the coordinates of its endpoints. It is the point halfway along the segment in both directions.

## The formula

The midpoint coordinates are the averages of the corresponding endpoint coordinates.

## Missing endpoint

Doubling the midpoint and subtracting the known endpoint recovers the other endpoint.

## Three dimensions

The same average applies to each coordinate, so the formula extends to space without a new idea.

To check your understanding, average the x values, double the midpoint and average each coordinate.

A midpoint is an average, so it always lies between the endpoints coordinate by coordinate.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the midpoint formula)

The midpoint of $P(x_1,y_1)$ and $Q(x_2,y_2)$ is $\left(\frac{x_1+x_2}{2}, \frac{y_1+y_2}{2}\right)$.

## Proof

Let $M$ be that point. Then $x_M - x_1 = \frac{x_2-x_1}{2}$ and $x_2 - x_M = \frac{x_2-x_1}{2}$, so $M$ is horizontally equidistant from $P$ and $Q$; the same computation holds vertically. Since the two displacements from $P$ to $M$ are exactly half the displacements from $P$ to $Q$, $M$ lies on the segment at its halfway point, and the halfway point is unique.

## Worked example

Find the midpoint of $(-3,4)$ and $(7,-2)$.

**Step 1.** Average the $x$-coordinates: $\frac{-3+7}{2} = 2$.

**Step 2.** Average the $y$-coordinates: $\frac{4+(-2)}{2} = 1$.

**Answer.** $(2,1)$.

**Check.** The displacement from $(-3,4)$ to $(2,1)$ is $(5,-3)$, and from $(2,1)$ to $(7,-2)$ is also $(5,-3)$. Equal steps, so the point is the midpoint.

### Common mistake

Subtracting instead of adding: the midpoint is an average, and averaging means adding then halving. Subtracting gives a displacement, not a location.
