# The triangle inequality

## The inequality

Any two sides of a triangle together are longer than the third:

\[
a + b > c
\]

for every assignment of the three sides. A set of three lengths that fails this for even one pairing cannot be assembled into a triangle at all.

## The smallest and largest sides

Given two sides, the inequality bounds the third from both directions. It must be shorter than their sum and longer than their difference. For sides of 5 and 8, the third side lies strictly between 3 and 13.

Working in whole numbers, the largest possible third side is 12 and the smallest is 4, and both bounds come from the single inequality read in the two directions.

## Why it holds

The shortest path between two points is the straight line, so going from one endpoint to the other by way of the third vertex can only be longer. That is the whole proof, and it is also why the inequality is strict: the equality case is a degenerate triangle whose vertices lie on one line.

The same reasoning gives the distance formula in the plane, and it is why a route through a waypoint is never shorter than the direct route.

## Theorem (Triangle inequality)

For any triangle, the sum of any two side lengths exceeds the third; conversely, three lengths satisfying all three inequalities form a triangle.

## Derivation

Place the two shorter sides end to end along the line of the longest: the broken path has length a + b, and the straight segment has length c. The straight path between two points is the shortest, so c < a + b. The other two inequalities follow by relabelling, and sufficiency follows by constructing the circle intersection.

## Worked example

Can sides 4, 7 and 12 form a triangle?

**Step 1.** Test the largest against the sum of the others: 4 + 7 = 11 < 12.

**Step 2.** One inequality fails, so no triangle exists.

**Step 3.** The two shorter sides cannot reach across the longest.

**Answer.** No.

**Check.** Trying to build it, the circles of radii 4 and 7 about the ends of a 12-segment do not meet, since 11 < 12.
