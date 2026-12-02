# Connection forms and curvature

Connection forms are the components of a connection in a moving frame whose derivatives are the curvature forms.

## The connection one-form

In an orthonormal frame the connection is a matrix of one-forms. Metric compatibility makes it antisymmetric, so in two dimensions one form carries everything.

The connection form records how the frame turns as the point moves. In a coordinate frame the symbols play that role. For the plane in polar coordinates the form is \(d\phi\), whose integral around the unit circle is \(2\pi\).

## The curvature two-form

The curvature form is the derivative of the connection plus the wedge of the connection with itself. The quadratic term makes the result a two-form.

For the plane in polar coordinates the connection form is \(d\phi\). Its derivative and its wedge with itself are zero, so the curvature is 0.

## Cartan's structure equations

The first equation gives the torsion and the second gives the curvature. The Levi-Civita connection has no torsion.

On the unit sphere the frame forms are \(d\theta\) and \(\sin\theta\,d\phi\). The connection form is \(-\cos\theta\,d\phi\). The curvature form is \(\sin\theta\,d\theta\wedge d\phi\), the area form itself.

At the equator the coefficient is 1, so the curvature is 1. The frame computation and the tensor computation agree.

The equations compute curvature on a surface and scale to any dimension.

## Theorem (Cartan's structure equations give the curvature from an orthonormal coframe)

For an orthonormal coframe $e^i$ with connection one-forms $\omega^i{}_j$ defined by
$de^i+\omega^i{}_j\wedge e^j=0$ and $\omega_{ij}=-\omega_{ji}$, the curvature two-forms are
$\Omega^i{}_j=d\omega^i{}_j+\omega^i{}_k\wedge\omega^k{}_j$, and for a surface
$\Omega^1{}_2=-K\,e^1\wedge e^2$.

## Proof

The first equation is the torsion-free condition of the Levi-Civita connection written in the
coframe. Differentiating it and substituting again expresses the exterior derivative of $e$ in
terms of $\omega$, which yields the second equation after using $d^2=0$. Comparing
$\Omega^1{}_2$ with the coordinate definition of the Riemann tensor identifies the proportionality
constant with minus the Gauss curvature.

## Worked example

Recover the curvature of the unit sphere from its coframe.

**Step 1.** On $S^2$ take $e^\theta=d\theta$ and $e^\phi=\sin\theta\,d\phi$; then
$de^\phi=\cos\theta\,d\theta\wedge d\phi=\cot\theta\,e^\theta\wedge e^\phi$.

**Step 2.** The first structure equation forces $\omega^\phi{}_\theta=\cos\theta\,d\phi$ so that
$de^\phi+\omega^\phi{}_\theta\wedge e^\theta=0$; antisymmetry gives
$\omega^\theta{}_\phi=-\cos\theta\,d\phi$.

**Step 3.** $d\omega^\theta{}_\phi=\sin\theta\,d\theta\wedge d\phi$, and the wedge product term
vanishes because there is a single connection form. So $\Omega^\theta{}_\phi
=\sin\theta\,d\theta\wedge d\phi$.

**Step 4.** But $e^\theta\wedge e^\phi=\sin\theta\,d\theta\wedge d\phi$, hence
$\Omega^\theta{}_\phi=e^\theta\wedge e^\phi$ and therefore $K=1$.

**Answer.** The unit sphere has constant Gauss curvature $K=1$, obtained without a single
Christoffel symbol.

**Check.** By Gauss–Bonnet $\int K\,dS=4\pi$ for a sphere of radius 1, consistent with $K\equiv1$
and area $4\pi$.

### Common mistake

Dropping the antisymmetry $\omega_{ij}=-\omega_{ji}$. Without it the coframe equations have many
spurious solutions and the curvature is wrong.
