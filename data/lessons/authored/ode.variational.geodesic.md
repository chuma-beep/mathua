# Geodesic equations

A geodesic is a curve of stationary length, and its equation follows from the Euler-Lagrange equation of the length functional. On a surface the geodesic equation expresses the acceleration in the coordinate basis.

## Length functional

The length of a curve is the integral of the square root of the metric applied to the tangent. Extremising length is equivalent to extremising energy, which removes the square root and simplifies the equation.

## The equation

The Euler-Lagrange equation of the energy functional produces an acceleration equal to minus a quadratic form in the velocities. The coefficients of that form are the Christoffel symbols.

## Christoffel symbols

The symbols are built from the metric and its first derivatives. They encode how the coordinate basis turns as the point moves, and they vanish in Cartesian coordinates on flat space.

To check your understanding, write the length integral, apply Euler-Lagrange and differentiate the metric.

The geodesic equation is the variational origin of the Christoffel symbols, and it reduces to a straight line when the metric is constant.

## Theorem (geodesic equations)

On a surface with metric $ds^2=E\,du^2+2F\,du\,dv+G\,dv^2$, geodesics are the stationary curves of the energy $\tfrac12\int(Eu'^2+2Fu'v'+Gv'^2)dt$, and they satisfy
$$\frac{d}{dt}\Bigl(\frac{\partial \mathcal E}{\partial u'}\Bigr)=\frac{\partial \mathcal E}{\partial u},\qquad \frac{d}{dt}\Bigl(\frac{\partial \mathcal E}{\partial v'}\Bigr)=\frac{\partial \mathcal E}{\partial v}.$$

## Proof

Apply the Euler–Lagrange equations to $\mathcal E$. Using the energy rather than the length is legitimate because for a curve parametrised proportionally to arc length the two functionals are related by $L^2\le 2(b-a)\mathcal E$ with equality exactly at constant speed, so minimising energy and then reparametrising by arc length gives the same curves.

## Worked example

On the unit sphere take $\theta$ (polar) and $\phi$ (azimuth), so $E=1$, $F=0$, $G=\sin^2\theta$.

**Step 1.** The energy is $\mathcal E=\tfrac12(\theta'^2+\sin^2\theta\,\phi'^2)$.

**Step 2.** $\phi$ is cyclic, so $\sin^2\theta\,\phi'=h$ is constant. A meridian has $\phi'=0$ and $\theta'=\text{const}$.

**Step 3.** The meridian from the north pole to the equator has $\theta$ running from 0 to $\pi/2$, so its length is $\pi/2=1.5708$.

**Answer.** Meridians are geodesics, and the shortest path from pole to equator measures $\pi/2$.

**Check.** A latitude circle at $\theta=\pi/4$ has $\phi'\neq0$ and $\theta'=0$, and it fails the $\theta$-equation since $\sin\theta\cos\theta\,\phi'^2\neq0$: latitudes are not geodesics.

### Common mistake

Minimising length directly and forgetting that reparametrisation leaves it unchanged, which makes the second variation degenerate. The energy functional has a nondegenerate second variation and is the safer object.
