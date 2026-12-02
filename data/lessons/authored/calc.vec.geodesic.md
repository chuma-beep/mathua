# Geodesics

A geodesic is a curve that locally minimises length. In the plane the geodesics are straight lines, and on a sphere they are great circles.

## Shortest path in the plane

The straight-line distance between two points is the square root of the sum of the squared coordinate differences. A Pythagorean displacement gives an integer length. Any other path is longer.

## A scaled metric

For the metric ds squared equal to a squared dx squared plus b squared dy squared, coordinate directions have lengths a and b. The diagonal segment has length the square root of a squared plus b squared. The metric determines the geodesic length.

## The geodesic equation

The geodesic equation is a second-order differential equation. Its solutions are the locally length-minimising curves. In a flat metric the equation reduces to straight lines.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (the geodesic equation)

On a surface with a local coordinate expression $ds^2=E\,du^2+2F\,du\,dv+G\,dv^2$, a critical curve of the energy $\tfrac12\int(Eu'^2+2Fu'v'+Gv'^2)\,dt$ satisfies

$$u''+\Gamma^1_{11}u'^2+2\Gamma^1_{12}u'v'+\Gamma^1_{22}v'^2=0,\qquad v''+\Gamma^2_{11}u'^2+2\Gamma^2_{12}u'v'+\Gamma^2_{22}v'^2=0 .$$

Energy-critical curves are exactly length-critical curves, and both are parametrised proportionally to arclength.

## Proof

Apply the Euler-Lagrange equations to the energy integrand. The coefficients of $u'^2$, $u'v'$ and $v'^2$ that appear after differentiating $E,F,G$ with respect to $u$ and $v$ are exactly the Christoffel symbols, which are defined as the unique functions making the equation true. The length functional has the same critical curves because $\int|r'|$ and $\int|r'|^2$ differ by a reparametrisation when the curve is critical; the energy is strictly convex in the speed, so its critical points have constant speed and the two functionals agree up to a factor there.

## Worked example

On the unit sphere, take $u=\theta$, $v=\varphi$ with $E=1$, $F=0$, $G=\sin^2\theta$. Show the meridians $\varphi=\text{const}$ are geodesics.

**Step 1.** With $\varphi'=0$, the second equation becomes $\varphi''+\tfrac{\cos\theta}{\sin\theta}\theta'\varphi'=0$, which holds identically.

**Step 2.** The first equation is $\theta''-\sin\theta\cos\theta\,\varphi'^2=0$, so $\theta''=0$ and $\theta=at+b$.

**Step 3.** With $\theta$ from $0$ to $\pi$ and $a=1$: the curve is a meridian, and its length is $\int_0^\pi d\theta=\pi$.

**Answer.** Every meridian is a geodesic, with length $\pi$ between poles on the unit sphere.

**Check.** The great circle through both poles has radius 1, so its semicircular length is indeed $\pi$; and latitude circles $\theta=\text{const}\ne\pi/2$ fail Step 2 because then $\theta''=0$ but $\varphi'\ne0$ forces $-\sin\theta\cos\theta\,\varphi'^2\ne0$.

### Common mistake

Using the length functional and then forgetting that the parametrisation is free: a geodesic admits any constant-speed parametrisation, but a non-constant-speed reparametrisation of a geodesic no longer satisfies the energy equation. Both describe the same point set; only the parametrised equations distinguish them.
