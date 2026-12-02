# The circle in general form

## Completing the square

A circle written as \(x^2 + y^2 + Dx + Ey + F = 0\) does not show its centre or its radius, and completing the square in \(x\) and in \(y\) puts it in the form

\[
(x - h)^2 + (y - k)^2 = r^2,
\]

where the centre is \((h,k)\). The centre is \((-D/2, -E/2)\) and \(r^2 = (D/2)^2 + (E/2)^2 - F\).

## Reading the radius

For \(x^2 + y^2 + 6x + 8y + 9 = 0\) the centre is \((-3,-4)\) and \(r^2 = 9 + 16 - 9 = 16\), so the radius is 4.

The right-hand side has to be positive for the equation to describe a circle: zero gives a single point, and a negative value gives nothing at all in the real plane.

## From the general form to the standard one

Every conic has a general form and a standard one, and completing the square converts between them. For an ellipse or a hyperbola the same step is applied in both variables after the coefficients are normalised, which is why the coefficients matter and not only the constants.

For a circle the \(x^2\) and \(y^2\) coefficients are equal, and that equality is what distinguishes a circle from the other conics when they are written in general form.

## Theorem (standard form of a circle)

$x^2+y^2+Dx+Ey+F=0$ is a circle exactly when $\frac{D^2+E^2}{4}-F>0$, with centre $\left(-\frac{D}{2},-\frac{E}{2}\right)$ and radius $\sqrt{\frac{D^2+E^2}{4}-F}$.

## Proof

Completing both squares, $x^2+Dx=(x+D/2)^2-D^2/4$ and likewise in $y$, turns the equation into $(x+D/2)^2+(y+E/2)^2=\frac{D^2+E^2}{4}-F$. A real radius exists only when the right side is positive, and zero gives a single point.

## Worked example

$x^2+y^2+4x-6y-12=0$.

**Step 1.** Complete: $(x+2)^2-4+(y-3)^2-9=12$.

**Step 2.** $(x+2)^2+(y-3)^2=25$, so the centre is $(-2,3)$ and $r=5$.

**Step 3.** Test $(3,3)$: $25+0+12-18-12=7$; from the standard form, $(3+2)^2+0=25$, so the point is on the circle.

**Answer.** Centre $(-2,3)$, radius $5$.

**Check.** The topmost point $(-2,8)$ satisfies $4+64-8-48-12=0$.

### Common mistake

Taking the radius as $25$ instead of $5$: the standard form has $r^2$ on the right.
