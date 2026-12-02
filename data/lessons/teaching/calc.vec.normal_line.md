# Normal Lines to Surfaces

## The Direction of the Normal

The normal line to a surface at a point is the line through the point in the direction of a normal vector. For a graph \(z=f(x,y)\), the normal direction is \(\langle f_x,f_y,-1\rangle\). The tangent plane is perpendicular to this line, so the two objects share the same normal direction.

At a point \((x_0,y_0)\), the normal vector is obtained by evaluating the partial derivatives there. For \(f(x,y)=ax^2+by^2\), the normal is \(\langle 2ax_0,2by_0,-1\rangle\). The negative one in the third component reflects the choice of writing the surface as \(z-f(x,y)=0\).

## Parametric Equations

A line through \((x_0,y_0,z_0)\) with direction \(\langle A,B,C\rangle\) has parametric equations \(x=x_0+At\), \(y=y_0+Bt\), \(z=z_0+Ct\). Substituting the normal direction gives the normal line. Different values of \(t\) give different points on the line, and the point of tangency corresponds to \(t=0\).

The direction vector can be scaled by any nonzero constant without changing the line. A normal of \(\langle 2,4,-1\rangle\) and a normal of \(\langle -2,-4,1\rangle\) describe the same line with opposite orientation. The parametric equations change, but the set of points does not.

## Points Along the Line

To find a point on the normal line, substitute a value of \(t\) into all three equations. At \(t=1\), each coordinate has moved one full direction vector from the point of tangency. This is often the quickest way to answer a question about a specific point rather than the whole line.

The normal line is useful for measuring distance from a surface and for constructing the tangent plane. It is not the same as the normal vector: the vector gives direction and magnitude, while the line is the infinite set of points through the surface point. Keeping that distinction clear prevents sign and scaling errors.

## Theorem (tangent and normal lines)

At a point of a plane curve $r(t_0)$ with $r'(t_0) \neq 0$, the tangent line is $r(t_0) + s\,r'(t_0)$ and the normal line is $r(t_0) + s\,J r'(t_0)$, where $J(a,b) = (-b,a)$ rotates by $90^\circ$. For a level curve $F(x,y) = c$, the normal direction is $\nabla F$.

## Proof

The tangent direction is the derivative by definition of the derivative as a limit of secants. Rotating the tangent by $90^\circ$ gives a perpendicular direction, and $J r' \cdot r' = -b a + a b = 0$ verifies the orthogonality by direct computation. For a level curve, differentiating $F(r(t)) = c$ gives $\nabla F \cdot r' = 0$, so the gradient is perpendicular to every tangent direction and is therefore normal to the curve.

## Worked example

Find the tangent and normal lines to $y = x^2$ at $(1,1)$.

**Step 1.** Parametrise $r(t) = (t, t^2)$, so $r(1) = (1,1)$ and $r'(1) = (1, 2)$.

**Step 2.** Tangent: $(x,y) = (1,1) + s(1,2)$, that is $y - 1 = 2(x - 1)$, or $y = 2x - 1$.

**Step 3.** Normal direction: $J(1,2) = (-2, 1)$. Normal line: $(x,y) = (1,1) + s(-2,1)$, that is $y - 1 = -\tfrac12 (x-1)$, or $x + 2y = 3$.

**Answer.** Tangent $y = 2x - 1$; normal $x + 2y = 3$.

**Check.** Substituting $(1,1)$ satisfies both equations. The product of slopes is $2 \cdot (-\tfrac12) = -1$, as perpendicular lines require, and the level-curve route gives the same normal: with $F = y - x^2$, $\nabla F(1,1) = (-2, 1)$.

### Common mistake

Using $(-r'_2, r'_1)$ for the tangent instead of the normal, which swaps the two answers. Check one point on the claimed tangent against the curve: the tangent at $(1,1)$ must pass through $(1.1, 1.2)$, not $(0.9, 1.2)$.
