# Distance from a point to a line

The distance from a point to a line is the length of the perpendicular segment from the point to the line. A formula computes it directly from the line equation.

## The formula

For the line with equation a x + b y + c = 0, the distance from a point is the absolute value of the left side at that point divided by the square root of a squared plus b squared.

## Why the denominator

The denominator normalises the coefficient vector, so the formula measures length rather than an arbitrary scaled quantity.

## Perpendicular construction

The same distance can be found by writing the perpendicular through the point, intersecting it with the line and applying the distance formula.

To check your understanding, write the line in general form, collect coefficients and build the perpendicular.

Take the absolute value last, because the signed value only says which side of the line the point lies on.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (distance from a point to a line)

The distance from $(x_0,y_0)$ to the line $Ax+By+C=0$ is $\frac{|Ax_0+By_0+C|}{\sqrt{A^2+B^2}}$.

## Proof

The vector $(A,B)$ is normal to the line, since for two points on it the difference $(x_1-x_2, y_1-y_2)$ satisfies $A(x_1-x_2)+B(y_1-y_2)=0$. Take any point $P$ on the line. The perpendicular from the query point $Q$ to the line meets it at $Q - t(A,B)$ for the $t$ that puts the point on the line, and solving $A(x_0-tA)+B(y_0-tB)+C = 0$ gives $t = \frac{Ax_0+By_0+C}{A^2+B^2}$. The distance is $|t|\sqrt{A^2+B^2}$, which is the stated formula.

## Worked example

Find the distance from $(1,2)$ to $3x+4y-5=0$.

**Step 1.** Evaluate the left side at the point: $3(1)+4(2)-5 = 6$.

**Step 2.** The normal length is $\sqrt{9+16} = 5$.

**Step 3.** Divide: $\frac{6}{5} = 1.2$.

**Answer.** $\frac{6}{5}$.

**Check.** The line crosses the axes at $\left(\frac{5}{3},0\right)$ and $\left(0,\frac{5}{4}\right)$, and the point $(1,2)$ sits just above it; a distance of about one unit is plausible.

### Common mistake

Forgetting the absolute value and reporting a negative distance, or dividing by $A^2+B^2$ instead of its square root.
