# Equations of a Plane

## A normal vector

A plane in three-dimensional space is determined by a point on it and a nonzero normal vector perpendicular to it. Every direction vector inside the plane has zero dot product with the normal, which is the geometric source of the plane equation.

This section develops the idea and connects it to the surrounding linear algebra.

- Identify a normal from a plane equation
- Check that a direction lies in the plane
- Use the dot product test

## Point-normal form

The point-normal form writes the equation as n dot (r - r0) = 0. Expanding the dot product gives an equation of the form ax + by + cz = d, where the coefficients a, b, c are the components of the normal and d is their dot product with the known point.

This section develops the idea and connects it to the surrounding linear algebra.

- Build the equation from a point and normal
- Evaluate the constant term
- Test whether a point satisfies the equation

## Distance from a point

The constant term controls how far the plane sits from the origin. The distance from the origin to the plane is the absolute value of d divided by the length of the normal, and intercepts can be found by setting the other coordinates to zero.

This section develops the idea and connects it to the surrounding linear algebra.

- Write the distance formula
- Compute a distance from the origin
- Interpret the constant term geometrically

## Theorem (normal form of a plane)

The plane through $r_0$ with normal $n\neq0$ is $\{r:n\cdot(r-r_0)=0\}$, equivalently $n\cdot r=d$ with $d=n\cdot r_0$. The distance from a point $p$ is $|n\cdot p-d|/\|n\|$.

## Proof

$n\cdot(r-r_0)$ is zero exactly when $r-r_0$ is orthogonal to $n$, and the set of such vectors is a two-dimensional subspace because $n$ has rank-one annihilator; adding $r_0$ gives the affine plane. For the distance, write $p=r_\perp+tn$ with $r_\perp$ in the plane; then $|n\cdot p-d|=|t|\|n\|^2$, and the distance is $|t|\|n\|=|n\cdot p-d|/\|n\|$.

## Worked example

Take the plane through $(1,1,1)$ with normal $(2,-1,3)$.

**Step 1.** $d=2(1)-1(1)+3(1)=4$, so the plane is $2x-y+3z=4$.

**Step 2.** Distance from the origin: $|0-4|/\sqrt{4+1+9}=4/\sqrt{14}=1.0690$.

**Step 3.** Distance from $(3,1,1)$: $|6-1+3-4|/\sqrt{14}=4/\sqrt{14}=1.0690$, so the point lies on the parallel plane at the same offset.

**Answer.** $2x-y+3z=4$; distance $1.0690$ from the origin.

**Check.** $(1,1,1)$ satisfies $2-1+3=4$; and moving by $n$ from a point on the plane changes $n\cdot r$ by $\|n\|^2=14$, consistent with the normalisation.

### Common mistake

Forgetting to normalise $n$ in the distance formula, which reports $|n\cdot p-d|$ instead of a length.
