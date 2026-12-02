# The shoelace formula

The shoelace formula computes a polygon's area from its vertex coordinates by summing cross products around the boundary.

## The formula

Sum x_i y_{i+1}-x_{i+1} y_i around the vertices, then halve the absolute value.

## Orientation

Reversing the vertex order changes the sign of the sum but not the area, so the absolute value removes the orientation.

## Triangles

For a triangle the shoelace sum is twice the area, which matches the determinant formula.

To check your understanding, list the vertices in order, reverse the order and take three vertices.

The formula works for any simple polygon whose vertices are listed in order.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Shoelace formula)

The area of a polygon with vertices (x₁,y₁),…,(xₙ,yₙ) in order is ½|x₁y₂ + x₂y₃ + … + xₙy₁ − y₁x₂ − … − yₙx₁|.

## Derivation

The sum of trapezoid areas under each edge telescopes, and the signed version subtracts the regions below the axis. The absolute value handles orientation.

## Worked example

Find the area of the triangle (0,0), (4,0), (0,3). **Step 1.** Shoelace sum: 0 + 12 + 0 = 12. **Step 2.** Reverse sum: 0 + 0 + 0 = 0. **Step 3.** Half the difference is 6. **Answer.** 6 square units. **Check.** The right triangle has legs 4 and 3, and ½·4·3 = 6.
