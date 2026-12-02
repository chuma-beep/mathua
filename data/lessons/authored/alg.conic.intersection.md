# Line and conic intersections

A line and a parabola can meet in zero, one or two points. Substituting the line into the parabola turns the geometry into a quadratic equation, and the discriminant decides how many real intersections exist.

## Substitution

Take the parabola \(y = x^2\) and the line \(y = mx + b\). Replacing \(y\) gives
\[
x^2 = mx + b,
\]
or
\[
x^2 - mx - b = 0.
\]
Every intersection point has an \(x\)-coordinate that satisfies this quadratic. Once an \(x\)-coordinate is known, the line gives the corresponding \(y\)-coordinate.

## The discriminant

For a quadratic \(Ax^2 + Bx + C = 0\), the discriminant is \(B^2 - 4AC\). Here \(A = 1\), \(B = -m\) and \(C = -b\), so
\[
D = m^2 + 4b.
\]
If \(D > 0\), the line cuts the parabola twice. If \(D = 0\), the line is tangent and touches it once. If \(D < 0\), there is no real intersection.

## Sums of intersection coordinates

When there are two intersections, their \(x\)-coordinates are the two roots of \(x^2 - mx - b = 0\). By Vieta, their sum is \(m\) and their product is \(-b\). The sum does not depend on the discriminant, but the points are real only when \(D \ge 0\). The midpoint of the two intersections has \(x\)-coordinate \(m/2\).

## Theorem (line meeting a conic)

Substituting a line $y=mx+b$ into a conic gives a quadratic in $x$ whose discriminant decides the number of intersections: two when positive, one when zero (tangency), none when negative.

## Proof

The substitution eliminates $y$ and leaves an equation of degree at most two in $x$. Each real root gives exactly one point on the line, and the discriminant of a quadratic counts its real roots, so the sign of the discriminant counts the intersection points.

## Worked example

Intersect $y=x+1$ with $x^2+y^2=25$.

**Step 1.** Substitute: $x^2+(x+1)^2=25$.

**Step 2.** Expand: $2x^2+2x-24=0$, that is $x^2+x-12=0$.

**Step 3.** Factor: $(x+4)(x-3)=0$, so $x=-4$ or $x=3$.

**Answer.** The points $(-4,-3)$ and $(3,4)$.

**Check.** Both satisfy $x^2+y^2=16+9=25$ and $y=x+1$.

### Common mistake

Solving for $x$ and forgetting to compute the matching $y$ from the line, which reports half of each point.
