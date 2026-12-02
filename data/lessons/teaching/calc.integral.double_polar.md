# Double Integrals in Polar Coordinates

**Double integral in polar coordinates:** an integral over a region described by radius and angle, with area element the product of radius and the differentials of radius and angle.

## The area element

Describing a region by radius and angle changes the area element from the product of the coordinate differentials to the product of the radius, the differential of the radius and the differential of the angle. The extra factor of the radius is the length of the arc element: a small rectangle in Cartesian coordinates becomes a small sector in polar coordinates, and its area is proportional to the radius. Forgetting this factor is the single most common error in a polar integral, and it is why the area of a disk is not simply the product of its radius and its circumference without thought.

## The disk and other regions

For a disk centred at the origin the radius runs from zero to its maximum and the angle runs over a full turn, so the integral separates into two one-dimensional integrals and the standard area results follow immediately. For a region between two curves the radial limits are the two curves expressed in polar form and the angular limits are where they meet. For a region outside one circle and inside another the order of integration can be chosen to keep the limits simple, which is the reason polar coordinates exist.

## When to choose polar

Polar coordinates are chosen when the region or the integrand has rotational symmetry: circles, annuli, sectors, and integrands that depend only on the distance from the origin. A multiple of the square root of the sum of the squared coordinates is the standard signal, because it becomes the radius alone. The same factor of the radius appears in the triple-integral analogues for cylindrical and spherical coordinates, with different angular factors, and the largest single simplification in those systems is the same one of matching the coordinates to the symmetry.

## Theorem (double integrals in polar coordinates)

If $f$ is continuous on a region $D$ described in polar coordinates by $\alpha\le\theta\le\beta$, $0\le r_1(\theta)\le r\le r_2(\theta)$, then
$$\iint_D f(x,y)\,dA=\int_\alpha^\beta\!\!\int_{r_1(\theta)}^{r_2(\theta)} f(r\cos\theta,r\sin\theta)\,r\,dr\,d\theta .$$

## Proof

This is the change-of-variables formula with $x=r\cos\theta$, $y=r\sin\theta$ and Jacobian $r$. The map is one-to-one on the interior of the parameter region provided $r>0$ and the angular range has length at most $2\pi$, and $J=r$ is positive there, so no absolute value is needed. The angular bounds may depend on nothing and the radial bounds may depend on $\theta$; the type I form of Fubini then applies in the $(r,\theta)$ plane.

## Worked example

Evaluate $\displaystyle\iint_D e^{-(x^2+y^2)}\,dA$ over the disc $x^2+y^2\le4$.

**Step 1.** Convert: the integrand is $e^{-r^2}$ and the disc is $0\le r\le2$, $0\le\theta\le2\pi$.

**Step 2.** Write the integral with the polar element:
$$\int_0^{2\pi}\!\!\int_0^{2}e^{-r^2}r\,dr\,d\theta .$$

**Step 3.** Inner integral with $u=r^2$, $du=2r\,dr$:
$$\int_0^2 e^{-r^2}r\,dr=\frac12(1-e^{-4}).$$

**Step 4.** Multiply by $2\pi$: the value is $\pi(1-e^{-4})$.

**Answer.** $\pi(1-e^{-4})\approx3.1413$.

**Check.** The integrand lies between $e^{-4}\approx0.0183$ and $1$ on the disc, whose area is $4\pi\approx12.566$. So the answer must lie in $[0.230,\,12.566]$; $3.141$ does. As the radius grows the value tends to $\pi$, which is the known Gaussian integral in two dimensions.

### Common mistake

Omitting the factor $r$. Writing $\int e^{-r^2}dr\,d\theta$ computes an integral over a rectangle in the $(r,\theta)$ plane, not over the disc, and gives a value too large by the average of $r$ over the disc, namely $\tfrac23$.
