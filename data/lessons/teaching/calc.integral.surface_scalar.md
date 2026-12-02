# Scalar Surface Integrals

**Scalar surface integral:** the integral of a scalar function over a curved surface, with the surface area element, used for mass, average value and charge on a surface.

## The surface element

A scalar surface integral adds up the values of a function over a surface, weighting each contribution by the local surface area. For a surface given by a height over a plane region, the surface element is the area element of the plane multiplied by the magnification factor, which is the square root of one plus the squares of the two partial derivatives. For a surface given parametrically the surface element is the length of the cross product of the two tangent vectors. Both formulas encode how much a small patch of the surface stretches a small patch of the parameter domain.

## Working in spherical coordinates

A sphere or hemisphere is the standard example, and spherical coordinates make the surface element a product of the square of the radius, the sine of the polar angle and the angular differentials. An integral of the vertical coordinate over a hemisphere reduces to a single angular integral, because the radius is constant and the outer angular integral contributes a full factor of twice pi. The result is a power of the radius times pi, which matches the geometric intuition that the integral should scale with the cube of the size.

## Physical readings

If the function is a density per unit area, the scalar surface integral is the total mass; if it is a charge density, it is the total charge. Dividing by the total surface area gives the average value of the function on the surface, exactly as in the one-variable case. The scalar integral is the prerequisite for the flux integral, which adds a direction by dotting a vector field with the unit normal before integrating.

## Theorem (scalar surface integral)

If $\Sigma$ is a smooth surface parametrised by $\mathbf r(u,v)$ over a parameter region $S$, and $f$ is continuous on $\Sigma$, then
$$\iint_\Sigma f\,dS=\iint_S f(\mathbf r(u,v))\,|\mathbf r_u\times\mathbf r_v|\,du\,dv .$$

## Proof

A small parameter rectangle of sides $\Delta u,\Delta v$ maps to a curvilinear patch whose area is approximately $|\mathbf r_u\times\mathbf r_v|\Delta u\Delta v$, since the tangent plane is the best linear approximation to the surface there. The value of $f$ on that patch is within $\varepsilon$ of $f(\mathbf r(u,v))$ by continuity on a compact set. Summing $f$ times patch area over a partition and refining therefore converges to the integral of $f|\mathbf r_u\times\mathbf r_v|$ over $S$; the error in each term is bounded by $\varepsilon$ times the patch area, and the total patch area is bounded.

## Worked example

Compute $\displaystyle\iint_\Sigma z\,dS$ over the upper hemisphere of radius $1$.

**Step 1.** Parametrise by spherical angles: $\mathbf r(\varphi,\theta)=(\sin\varphi\cos\theta,\sin\varphi\sin\theta,\cos\varphi)$ with $0\le\varphi\le\pi/2$, $0\le\theta\le2\pi$.

**Step 2.** The element is $\sin\varphi\,d\varphi\,d\theta$ (the standard sphere element), and $z=\cos\varphi$.

**Step 3.** Integrate:
$$\int_0^{2\pi}\!\!\int_0^{\pi/2}\cos\varphi\sin\varphi\,d\varphi\,d\theta=2\pi\cdot\frac12=\pi .$$

**Answer.** The integral equals $\pi\approx3.1416$.

**Check.** The upper hemisphere has area $2\pi$ and $z$ ranges over $[0,1]$ with average $\tfrac12$ by symmetry of $\cos\varphi\sin\varphi$ over $[0,\pi/2]$, so the integral should be $2\pi\cdot\tfrac12=\pi$. Also, if $f=1$ the formula returns $2\pi$, the hemisphere area.

### Common mistake

Using $dA$ from the projection instead of $dS$. Projecting the hemisphere onto the disc gives $\iint z\,dA$ over the unit disc, which is $0$ by symmetry, whereas the true integral is $\pi$; the projection loses the tilt factor $1/\cos$ of the surface to the plane.
