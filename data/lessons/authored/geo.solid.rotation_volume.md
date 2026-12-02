# Volumes of revolution

Rotating a region about an axis produces a solid whose volume can be computed by adding up thin discs. Each disc has area pi r squared and thickness dx.

## The disc method

A slice of thickness dx at distance x from the axis has radius r(x). Its volume is pi r(x) squared dx, and the solid volume is the integral.

## Constant radius

When the radius is constant over a height h, the integral gives pi r squared h, the volume of a cylinder.

## The washer method

A region between two curves produces washers. The area of a washer is pi times the difference of the squared outer and inner radii.

To check your understanding, take a thin slice, pull out the constant and subtract squared radii.

A solid of revolution is a stack of discs.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Volumes of revolution)

Rotating a region about an axis produces a solid whose volume is found by slicing into discs, V = π∫ y² dx, or shells, V = 2π∫ x y dx.

## Derivation

Each thin slice perpendicular to the axis is a disc of radius y and thickness dx, with volume πy²dx. Summing gives the integral. The shell method accumulates cylindrical shells of radius x and height y instead.

## Worked example

The region under y = x from 0 to 3 is rotated about the x-axis. Find the volume. **Step 1.** V = π∫₀³ x² dx. **Step 2.** That is π·9. **Step 3.** Volume 9π. **Answer.** 9π cubic units. **Check.** The solid is a cone of radius 3 and height 3, whose volume is ⅓π·9·3 = 9π.
