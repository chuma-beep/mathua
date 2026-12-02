# Area of a polygon from coordinates

The shoelace formula uses the coordinates of a polygon directly. It avoids splitting the figure into triangles.

## The shoelace formula

List the vertices in order and repeat the first vertex. Sum the cross products of consecutive coordinates. Half the absolute value of the difference is the area.

## Triangles and rectangles

For a triangle the formula reduces to half the absolute determinant. For a rectangle aligned with the axes it reduces to width times height. The general formula handles every simple polygon.

## Missing coordinates

A missing coordinate can be recovered from a known area. Substitute the known vertices into the shoelace expression and solve the resulting linear equation. Check that the recovered point keeps the polygon simple.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (the shoelace formula)

For a simple polygon with vertices $(x_1,y_1),\dots,(x_n,y_n)$ listed in order, the area is
$\frac{1}{2}\left|\sum_{i=1}^{n}(x_iy_{i+1} - x_{i+1}y_i)\right|$ with $(x_{n+1},y_{n+1})=(x_1,y_1)$.

## Proof

Each term $x_iy_{i+1}-x_{i+1}y_i$ is the signed area of the triangle with vertices at the origin and at the two consecutive vertices, because the cross product of the two position vectors has that magnitude and sign. Summing over the edges counts the polygon once with a positive sign when the origin lies inside or the traversal is counterclockwise about it, and cancels the excess when the origin lies outside, since the triangles beyond the boundary are traversed twice in opposite directions. The absolute value removes the dependence on the traversal direction.

## Worked example

Find the area of the triangle with vertices $(0,0)$, $(4,0)$ and $(1,3)$.

**Step 1.** List the products: $0\cdot0 - 4\cdot0 = 0$; $4\cdot3 - 1\cdot0 = 12$; $1\cdot0 - 0\cdot3 = 0$.

**Step 2.** Sum: $12$.

**Step 3.** Halve and take the absolute value: $6$.

**Answer.** $6$ square units.

**Check.** The base is four and the height is three, so $\frac{1}{2}\cdot4\cdot3 = 6$ by the elementary formula.

### Common mistake

Halving twice, or forgetting that the vertex list must be cyclic. Listing the vertices in an order that crosses itself produces a signed sum that is not the area.
