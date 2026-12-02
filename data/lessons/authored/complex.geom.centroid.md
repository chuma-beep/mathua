# Centroids and averages

The centroid of a triangle is the average of its vertices, and in complex notation that is a single arithmetic mean.

## Average

The centroid of vertices \(a,b,c\) is \((a+b+c)/3\).

## Coordinates

The real and imaginary parts average separately, so the coordinates of the centroid are the coordinate averages.

## Invariance

Affine maps send centroids to centroids, which is why the centroid is independent of the chosen origin.

To check your understanding, sum the vertices, average the real parts and apply an affine map.

A centroid is an average, and complex addition performs the average coordinate by coordinate.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (centroid of a triangle)

The centroid of the triangle with vertices $z_1,z_2,z_3$ is
$$g=\frac{z_1+z_2+z_3}{3}.$$

## Proof

The centroid is the average of the vertices, a definition that is linear, so complex addition applies coordinatewise: $\tfrac13\sum z_k=\tfrac13\sum x_k+i\tfrac13\sum y_k$, which is the point whose coordinates are the averages. Averaging is preserved by the map $z\mapsto x+iy$, so the formula transfers from the real plane unchanged.

## Worked example

Vertices $z_1=0$, $z_2=3+i$, $z_3=1+2i$.

**Step 1.** Add: $0+(3+i)+(1+2i)=4+3i$.

**Step 2.** Divide by three: $g=\tfrac43+i$.

**Answer.** The centroid is $\tfrac43+i$.

**Check.** The centroid lies two thirds of the way from a vertex to the opposite midpoint. The midpoint of $z_2,z_3$ is $\tfrac12(4+3i)=2+\tfrac32 i$, and $z_1+\tfrac23\bigl((2+\tfrac32 i)-0\bigr)=\tfrac43+i$. Agreement.

### Common mistake

Dividing by the number of distinct values instead of three when a vertex is zero. Three vertices contribute three terms; $0$ is one of them.
