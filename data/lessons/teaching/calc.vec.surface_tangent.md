# Tangent Planes to Parameterized Surfaces

## The Normal Vector

For a surface given as a graph \(z=f(x,y)\), a normal vector is \(\langle f_x,f_y,-1\rangle\). The first two components describe how the surface tilts in the coordinate directions, and the last component fixes the vertical scale. At a point \((x_0,y_0)\), substitute the point into the partial derivatives to obtain a numerical normal vector.

For a parameterized surface \(\mathbf r(u,v)\), the normal is the cross product \(\mathbf r_u\times\mathbf r_v\). The two tangent vectors span the tangent plane, and their cross product is perpendicular to both. The order of the cross product changes the sign of the normal but not the plane it defines.

## The Tangent Plane

The tangent plane at a point is the plane through that point with the normal vector just computed. For a graph, its equation can be written \(z=f(x_0,y_0)+f_x(x_0,y_0)(x-x_0)+f_y(x_0,y_0)(y-y_0)\). This is the linear approximation of the surface near the point, and it is the surface analogue of the tangent line.

The tangent plane is useful for estimation. Moving a small distance in the \(x\)-direction changes the height by approximately \(f_x\) times that distance, and similarly for \(y\). The approximation is exact only for a plane, and the error grows as the point moves away from the point of tangency.

## Parameterized Surfaces

A parameterized surface uses two parameters, often written \(u\) and \(v\). The partial derivatives with respect to those parameters are tangent to the surface, and their cross product gives a normal. If the cross product vanishes at a point, the parameterization is singular there and the tangent plane may not be defined by this method.

When the surface is given implicitly by \(F(x,y,z)=0\), a normal is the gradient \(\nabla F\). All three descriptions, graph, parameterization and implicit equation, lead to the same geometric plane. Choosing the description that makes the derivatives simplest is part of solving the problem efficiently.

## Theorem (tangent plane to a level surface)

If $F(x,y,z) = c$ defines a smooth surface and $\nabla F(P) \neq 0$ at a point $P$ of it, the tangent plane at $P$ is
$$\nabla F(P) \cdot \big((x,y,z) - P\big) = 0.$$

## Proof

Take any curve $r(t)$ on the surface with $r(0) = P$. Differentiating $F(r(t)) = c$ at $t = 0$ gives $\nabla F(P) \cdot r'(0) = 0$, so every tangent vector at $P$ is orthogonal to $\nabla F(P)$. The set of vectors orthogonal to a fixed nonzero vector is a plane through the origin, and translating it to $P$ gives the tangent plane. Nonvanishing of the gradient is what makes the surface smooth at $P$: by the implicit function theorem one coordinate can be solved for the others there.

## Worked example

Find the tangent plane to $z = x^2 + y^2$ at $(1, 1, 2)$.

**Step 1.** Write the surface as a level set: $F(x,y,z) = x^2 + y^2 - z = 0$ with $c = 0$.

**Step 2.** $\nabla F = (2x,\ 2y,\ -1)$, so $\nabla F(1,1,2) = (2,\ 2,\ -1)$.

**Step 3.** The plane is $2(x-1) + 2(y-1) - (z-2) = 0$, that is $2x + 2y - z = 2$.

**Step 4.** Check the point: $2 + 2 - 2 = 2$, so $(1,1,2)$ lies on the plane.

**Answer.** $2x + 2y - z = 2$.

**Check.** The plane meets the paraboloid where $z = 2x + 2y - 2$ equals $x^2 + y^2$, that is $(x-1)^2 + (y-1)^2 = 0$, a single point — the plane touches the surface only at the point of tangency, as it should for a strictly convex surface.

### Common mistake

Setting the plane to $\nabla F \cdot (x,y,z) = 0$ and forgetting to translate to $P$, which produces a parallel plane through the origin. Also note the gradient of $z - x^2 - y^2$ is the negative of the one used here; both give the same plane once the right-hand side is computed from $P$.
