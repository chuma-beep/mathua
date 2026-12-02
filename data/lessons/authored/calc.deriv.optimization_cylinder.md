# Optimization: cylinder dimensions

A cylinder optimization problem usually fixes the volume or the surface area. The constraint reduces the problem to one variable.

## Cylinder volume

The volume is pi r squared h. Fixing the volume expresses h in terms of r. The surface area or another quantity then becomes a function of r alone.

## The constraint

Substitute the constraint into the objective before differentiating. The resulting function has one variable. The feasible interval is determined by the physical dimensions.

## The optimal dimensions

Differentiate and set the derivative to zero. For a fixed volume and minimal surface area, the height equals twice the radius. The second derivative confirms the minimum.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (Minimal surface area of a closed cylinder)

Among all closed circular cylinders of fixed volume \(V>0\), the one of least surface area has
\[
r=\left(\frac{V}{2\pi}\right)^{1/3},\qquad h=2r,
\]
and minimum area \(A_{\min}=6\pi r^2\).

## Proof

With radius \(r>0\) and height \(h\), the volume constraint \(V=\pi r^2h\) gives \(h=V/(\pi r^2)\). The closed cylinder has two circular caps and a lateral surface:
\[
A(r)=2\pi r^2+2\pi rh=2\pi r^2+\frac{2V}{r}.
\]
Differentiate:
\[
A'(r)=4\pi r-\frac{2V}{r^2},\qquad A''(r)=4\pi+\frac{4V}{r^3}>0.
\]
Setting \(A'=0\) gives \(4\pi r^3=2V\), so \(r^3=V/(2\pi)\). Since \(A''>0\) everywhere, this critical point is the global minimum on \(r>0\). Then \(h=V/(\pi r^2)=2r\), and \(A=2\pi r^2+4\pi r^2=6\pi r^2\).

## Worked example

Take \(V=1000\ \text{cm}^3\). Then
\[
r=\left(\frac{1000}{2\pi}\right)^{1/3}\approx 5.419\ \text{cm},\qquad h\approx 10.839\ \text{cm}.
\]
The minimum area is \(6\pi r^2\approx 553.6\ \text{cm}^2\).

**Answer.** \(r\approx 5.419\) cm, \(h\approx 10.839\) cm and \(A_{\min}\approx 553.6\ \text{cm}^2\).

**Check.** At these dimensions \(2\pi r^2=184.5\) and \(2V/r=369.1\), whose sum is \(553.6\), matching \(6\pi r^2\). The height equals the diameter, the classical soda-can proportion.

### Common mistake

The formula changes if the cylinder is open at the top: the cap term becomes \(\pi r^2\), and the optimum is different. A second error is to treat \(h\) as independent of \(r\); the volume constraint ties them together, and ignoring it produces a two-variable problem with no interior critical point.
