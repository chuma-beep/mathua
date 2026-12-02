# Tangent lines to conics

A tangent line touches a conic at exactly one point, and its slope is the slope of the curve there. For circles and parabolas the tangent has a compact algebraic form that avoids a full derivative calculation.

## A tangent to a circle

For the circle \(x^2 + y^2 = r^2\), the tangent at a point \((x_0, y_0)\) on the circle is \(x_0 x + y_0 y = r^2\). Rearranging gives the slope \(-x_0/y_0\).

The formula follows from the radius being perpendicular to the tangent. The radius from the center to \((x_0, y_0)\) has slope \(y_0/x_0\), so the tangent slope is its negative reciprocal.

At \((3, 4)\) on the circle \(x^2 + y^2 = 25\), the tangent is \(3x + 4y = 25\). Its slope is \(-3/4\), and it meets the x-axis at \(25/3\).

## A tangent to a parabola

For the parabola \(y = x^2\), the derivative is \(2x\). The tangent at \(x = a\) therefore has slope \(2a\), and its equation is \(y = 2ax - a^2\).

The point of tangency is \((a, a^2)\). The constant term is negative because the tangent meets the y-axis below the vertex.

At \(a = 3\) the point is \((3, 9)\), the slope is 6, and the tangent is \(y = 6x - 9\). Substituting \(x = 3\) returns 9, which checks the point.

## The intercept of a tangent

For the parabola \(y^2 = 4px\), a point with parameter \(t\) is \((pt^2, 2pt)\). The tangent there is \(ty = x + pt^2\), so its x-intercept is \(-pt^2\).

The parameter form keeps the algebra short. The slope is \(1/t\), and the intercept records where the tangent crosses the axis of symmetry.

For \(p = 2\) and \(t = 3\), the point is \((18, 12)\). The tangent is \(3y = x + 18\), and its x-intercept is -18. The intercept is negative because the tangent meets the axis behind the vertex.

## Theorem (tangent to a circle)

The tangent to $x^2+y^2=r^2$ at $(x_0,y_0)$ on the circle is $x_0x+y_0y=r^2$; it is perpendicular to the radius at the point of contact.

## Proof

The radius vector $(x_0,y_0)$ is normal to the tangent, so the tangent consists of points $(x,y)$ with $(x-x_0,y-y_0)\cdot(x_0,y_0)=0$. Expanding gives $x_0x+y_0y=x_0^2+y_0^2=r^2$, using that the point lies on the circle.

## Worked example

Find the tangent to $x^2+y^2=25$ at $(3,4)$.

**Step 1.** Substitute into $x_0x+y_0y=r^2$: $3x+4y=25$.

**Step 2.** Check the point: $9+16=25$.

**Step 3.** The radius slope is $4/3$, so the tangent slope is $-3/4$, consistent with $3x+4y=25$.

**Answer.** $3x+4y=25$.

**Check.** At $x=3$: $9+4y=25$ gives $y=4$, the point of contact; at $y=0$: $x=25/3$.

### Common mistake

Using the point-slope form with the radius slope instead of its negative reciprocal.
