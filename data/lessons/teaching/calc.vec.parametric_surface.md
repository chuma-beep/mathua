# Parametric Surface Area

**Parametric surface:** a surface described by a map of two parameters, with area element the length of the cross product of the two tangent vectors.

## The two tangent vectors

A parametric surface is the image of a rectangle in the parameter plane under a map of two variables. Holding one parameter fixed gives a curve on the surface, and its velocity is one tangent vector; holding the other fixed gives the other tangent vector. The two tangents span the tangent plane at the point, and a tiny rectangle in the parameter plane maps to a tiny parallelogram on the surface whose sides are the two tangents scaled by the parameter steps. The local area is the length of the cross product of the tangents.

## The area element and integration

The area of the surface is the integral, over the parameter rectangle, of the length of the cross product of the two tangent vectors. When the tangent vectors are constant, as for a flat parallelogram, the cross product has constant length and the area is that length times the area of the parameter rectangle. The cross product is perpendicular to the surface, so its direction also gives the unit normal, which the flux integral reuses. Each degree of freedom in the parametrisation contributes one tangent vector and a factor in the area.

## Choosing a parametrisation

A graph given as a height over a plane region is the special case in which the parameter map is the identity on the plane and the two tangents come from the two partial derivatives, recovering the magnification formula for graphs. A surface of revolution or a sphere is parametrised by angles, and the tangent vectors are orthogonal, which makes the cross product length the product of their lengths. Choosing orthogonal parameters is the standard way to keep the area computation short.

## Theorem (tangent plane and area element of a parametric surface)

For a smooth parametrisation $r(u,v)$ with $r_u \times r_v \neq 0$, the tangent plane at $r(u_0,v_0)$ is spanned by $r_u$ and $r_v$, the unit normal is
$$n = \frac{r_u \times r_v}{|r_u \times r_v|},$$
and the area element is $dS = |r_u \times r_v|\,du\,dv$.

## Proof

The curves $u \mapsto r(u,v_0)$ and $v \mapsto r(u_0,v)$ lie on the surface and have derivatives $r_u$ and $r_v$, so both directions are tangent. Their cross product is perpendicular to both and nonzero precisely when the parametrisation is regular, giving the normal. A small parameter rectangle of sides $du$ and $dv$ maps to a parallelogram spanned by $r_u\,du$ and $r_v\,dv$, whose area is $|r_u \times r_v|\,du\,dv$; summing over a partition and passing to the limit gives the surface area integral.

## Worked example

For the paraboloid $r(u,v) = (u,\ v,\ u^2 + v^2)$, find the normal and the area element at $(u,v) = (1,1)$.

**Step 1.** $r_u = (1,\ 0,\ 2u)$ and $r_v = (0,\ 1,\ 2v)$.

**Step 2.**
$$r_u \times r_v = \begin{vmatrix} i & j & k \\ 1 & 0 & 2u \\ 0 & 1 & 2v\end{vmatrix} = (-2u,\ -2v,\ 1).$$

**Step 3.** At $(1,1)$ the normal is $(-2,-2,1)$ with length $\sqrt{4+4+1} = 3$, so $n = \tfrac13(-2,-2,1)$.

**Step 4.** $dS = \sqrt{1 + 4u^2 + 4v^2}\,du\,dv$, which at $(1,1)$ is $3\,du\,dv$.

**Answer.** Normal direction $(-2,-2,1)$, $dS = \sqrt{1+4u^2+4v^2}\,du\,dv$.

**Check.** The tangent plane there is $-2(x-1) - 2(y-1) + (z-2) = 0$, that is $z = 2x + 2y - 2$, matching the level-surface computation for the same point. The area element agrees with the general surface $z = f(x,y)$ formula $\sqrt{1 + f_x^2 + f_y^2}\,dx\,dy$ because $f_x = 2u$ and $f_y = 2v$.

### Common mistake

Using $|r_u|\,|r_v|$ for the area element. That product equals $|r_u \times r_v|$ only when the parameter directions are perpendicular; for this paraboloid at $(1,1)$ it gives $\sqrt5 \cdot \sqrt5 = 5$ instead of $3$, overstating the area by two thirds.
