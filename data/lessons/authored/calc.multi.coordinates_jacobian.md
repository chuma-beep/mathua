# Volume elements in cylindrical and spherical coordinates

## Cylindrical

Cylindrical coordinates replace the plane's polar coordinates and keep the height:

\[dV = r\,dr\,d\theta\,dz.\]

The factor \(r\) is the same one the polar area element carries, because moving through a small angle traces an arc whose length grows with the radius. At \(r = 4\) the factor is 4.

## Spherical

Spherical coordinates use a radius and two angles, and the volume element is

\[dV = \rho^2 \sin\varphi\,d\rho\,d\varphi\,d\theta.\]

The factor contains a sine because a small change in the polar angle sweeps an arc of length proportional to \(\sin\varphi\): it is largest at the equator and vanishes at the poles. At \(\rho = 3\) and \(\varphi = \pi/2\) the factor is 9.

## Choosing coordinates

The coordinates are chosen so the region's boundary is constant in them. A cylinder is easy in cylindrical coordinates, a ball or a cone in spherical, and a box in rectangular, and the volume element carries whatever distortion the choice introduces.

Getting the element wrong is the usual mistake, since the limits can be right and the answer still wrong by the missing factor.

## Theorem (Jacobians of polar, cylindrical and spherical coordinates)

The volume elements are
$$dA=r\,dr\,d\theta,\qquad dV=r\,dr\,d\theta\,dz,\qquad dV=\rho^2\sin\varphi\,d\rho\,d\varphi\,d\theta .$$

## Proof

Each is the absolute Jacobian determinant of the corresponding map. Polar: $x=r\cos\theta$, $y=r\sin\theta$, so $J=r\cos^2\theta+r\sin^2\theta=r$. Cylindrical adds $z=z$ as an unchanged coordinate, so the determinant multiplies by $1$ and remains $r$. Spherical: $x=\rho\sin\varphi\cos\theta$, $y=\rho\sin\varphi\sin\theta$, $z=\rho\cos\varphi$. Expanding the determinant along the $z$ row gives $J=\rho^2\sin\varphi$, which is non-negative for $0\le\varphi\le\pi$, so no absolute value is needed on that range. Change of variables then converts $\iiint f\,dV$ into the stated element.

## Worked example

Find the volume of the unit ball using spherical coordinates.

**Step 1.** Bounds: $0\le\rho\le1$, $0\le\varphi\le\pi$, $0\le\theta\le2\pi$.

**Step 2.** Integrate the element:
$$V=\int_0^{2\pi}\!\!\int_0^{\pi}\!\!\int_0^{1}\rho^2\sin\varphi\,d\rho\,d\varphi\,d\theta.$$

**Step 3.** Separate the factors:
$$\left(\int_0^{2\pi}d\theta\right)\left(\int_0^{\pi}\sin\varphi\,d\varphi\right)\left(\int_0^{1}\rho^2\,d\rho\right)=2\pi\cdot2\cdot\tfrac13.$$

**Answer.** $V=\dfrac{4\pi}{3}$.

**Check.** For radius $R$ the same computation gives $\tfrac{4\pi R^3}{3}$; differentiating in $R$ returns the surface area $4\pi R^2$, which is the correct sphere area.

### Common mistake

Forgetting the factor $\rho^2\sin\varphi$ and integrating $d\rho\,d\varphi\,d\theta$. That computes the volume of a box in parameter space, not of the ball; the result $\pi$ is wrong by a factor of $4/3$.
