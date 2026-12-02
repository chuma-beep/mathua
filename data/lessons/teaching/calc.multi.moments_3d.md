# Moments and Centers of Mass in Three Dimensions

## Density and Mass

A solid with density \(\rho(x,y,z)\) has mass equal to the triple integral of density over its volume. When the density is constant, the mass is density times volume. A box with side lengths \(a\), \(b\) and \(c\) therefore has mass \(\rho abc\), which is the simplest case and a useful check on a more complicated integral.

Density can vary from point to point, so the mass is not always the product of a single density and a volume. The integral adds the contributions of small pieces, each with mass approximately density times volume. This is the same limiting process that defines the triple integral itself.

## First Moments

The first moments measure where the mass is located. The moment with respect to the \(xy\)-plane is the integral of \(z\rho\), and the centre of mass has \(z\)-coordinate equal to that moment divided by the total mass. The other two coordinates are defined analogously with \(x\) and \(y\).

For a box with constant density, the centre of mass is the geometric centre. The \(z\)-coordinate is half the height, so the first moment is the mass times half the height. This agrees with the integral and gives a quick way to check a computation before moving to a more general solid.

## Moments of Inertia

The moment of inertia about an axis measures resistance to rotation. About the \(z\)-axis it is the integral of \((x^2+y^2)\rho\), because each piece contributes in proportion to its squared distance from the axis. For a constant-density box, the result is \(\rho abc(a^2+b^2)/12\).

The factor twelve comes from averaging the squared distance over the box. The moment of inertia grows with the square of the side lengths, so doubling every dimension multiplies the moment by four when the density is fixed. These scaling checks catch many algebra errors in the final answer.

## Theorem (moments of inertia of a solid)

For a solid $E$ with continuous density $\rho$, the moment of inertia about the $z$-axis is
$$I_z=\iiint_E (x^2+y^2)\,\rho\,dV,$$
and the centre of mass is $(\bar x,\bar y,\bar z)$ with $\bar x=\frac1m\iiint_E x\rho\,dV$, and similarly for $y$ and $z$.

## Proof

The moment of inertia about an axis is the sum over mass elements of mass times squared distance to the axis. A small cell at $(x,y,z)$ with volume $\Delta V$ has mass approximately $\rho(x,y,z)\Delta V$ and squared distance $x^2+y^2$ from the $z$-axis, so its contribution is $(x^2+y^2)\rho\,\Delta V$. Summing over a partition and refining gives the integral, by the same squeeze argument that produces mass: $\rho$ is continuous, so on each cell the contribution is trapped between the values at the extremes. The centre-of-mass formula follows identically by weighting each cell's coordinate by its mass.

## Worked example

A solid cylinder has radius $1$, height $2$, density $\rho=1$, and sits on $z=0$. Find its mass, $\bar z$ and $I_z$.

**Step 1.** Mass: volume times density, $V=\pi\cdot1^2\cdot2=2\pi$, so $m=2\pi$.

**Step 2.** Height average: density is uniform in $z$ over $[0,2]$, so $\bar z=1$.

**Step 3.** Moment about $z$:
$$I_z=\int_0^{2\pi}\!\!\int_0^1\!\!\int_0^{2} r^2\cdot r\,dz\,dr\,d\theta=2\pi\cdot2\cdot\frac14=\pi.$$

**Answer.** $m=2\pi$, $\bar z=1$, $I_z=\pi$.

**Check.** A uniform solid cylinder of mass $m$ and radius $R$ has $I_z=\tfrac12 mR^2$; here $\tfrac12\cdot2\pi\cdot1=\pi$. For the $x$-axis the formula would give $I_x=\tfrac14mR^2+\tfrac{1}{12}mh^2=\tfrac{\pi}{2}+\tfrac{2\pi}{3}=\tfrac{7\pi}{6}$, which is larger, as expected since the axis is farther from the mass on average.

### Common mistake

Using $r$ instead of $r^2$ for the moment. Distance squared is required; integrating $r\cdot r\,dr$ instead of $r^2\cdot r\,dr$ silently changes the power and gives a wrong result that still looks plausible.
