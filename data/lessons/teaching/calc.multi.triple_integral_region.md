# Triple Integrals over General Regions

## Describing a General Region

A general three-dimensional region is usually described by inequalities rather than a single box. A common example is the tetrahedron cut from the first octant by a plane such as \(x/a+y/b+z/c=1\). The outer integral runs over the range of one variable, and the inner limits are functions of the variables that remain. Writing the region as a set of inequalities is the step that turns a picture into an iterated integral.

The order of integration is a choice. A region that is awkward in the order \(dz\,dy\,dx\) may become simple after projecting onto a different coordinate plane. Sketch the projection, identify the curved boundary, and let the inner variable run between the lower and upper surfaces above that projection.

## Setting Up the Integral

For a region between a lower surface \(z=g(x,y)\) and an upper surface \(z=h(x,y)\), the inner integral runs from \(g(x,y)\) to \(h(x,y)\). The remaining double integral runs over the projection of the region in the \(xy\)-plane. When the region is a tetrahedron, the projection is a triangle and the upper surface is the plane that cuts the tetrahedron from the box.

A volume is the triple integral of the constant function one. A mass is the triple integral of density, and an average value is the integral of the function divided by the volume. Keeping the meaning in view prevents the common mistake of integrating the wrong quantity after the limits have been set.

## Evaluating and Checking

Evaluate the inner integral first, treating the other variables as constants. The result is a double integral, which is then evaluated by the same procedure as before. Check the answer by comparing it with a simpler volume or by reversing the order of integration when both orders are possible. A negative volume, or a volume larger than a surrounding box, is a signal that a limit was reversed.

For a tetrahedron with intercepts \(a\), \(b\) and \(c\), the volume is \(abc/6\). That formula is useful as a check even when the exercise asks for a different integrand. If the integrand is a constant density, the mass is the density times the volume, so the two calculations should agree.

## Theorem (volume by iterated integration)

Let $E=\{(x,y,z):(x,y)\in D,\ h_1(x,y)\le z\le h_2(x,y)\}$ with $D$ a closed bounded region of the plane and $h_1,h_2$ continuous. If $f$ is continuous on $E$, then
$$\iiint_E f\,dV=\iint_D\left(\int_{h_1(x,y)}^{h_2(x,y)} f(x,y,z)\,dz\right)dA.$$

## Proof

Extend $f$ by zero outside $E$ and integrate over a box containing $E$. The extension is bounded, and its discontinuities lie in the union of the boundary surface of $D$ (a set of volume zero, since $D$ has zero area in the plane) and the graphs of $h_1$ and $h_2$ over $D$; graphs of continuous functions over a region of finite area have volume zero. A bounded function whose discontinuities form a set of volume zero is Riemann integrable. Fubini on the box, applied with the $z$ integration innermost, then gives the stated formula.

## Worked example

Let $E$ be the tetrahedron $x\ge0$, $y\ge0$, $z\ge0$, $x+y+z\le1$. Compute its volume and its centroid height $\bar z$.

**Step 1.** Describe $E$ with $z$ innermost: for $(x,y)$ in the triangle $D=\{x\ge0,\ y\ge0,\ x+y\le1\}$, $0\le z\le 1-x-y$.

**Step 2.** Volume:
$$V=\iint_D (1-x-y)\,dA=\int_0^1\!\!\int_0^{1-x}(1-x-y)\,dy\,dx=\int_0^1\frac{(1-x)^2}{2}\,dx=\frac16.$$

**Step 3.** First moment in $z$:
$$\iiint_E z\,dV=\iint_D\frac{(1-x-y)^2}{2}\,dA=\int_0^1\frac{(1-x)^3}{6}\,dx=\frac{1}{24}.$$

**Step 4.** Divide: $\bar z=\dfrac{1/24}{1/6}=\tfrac14$.

**Answer.** $V=\tfrac16$ and $\bar z=\tfrac14$; by symmetry $\bar x=\bar y=\tfrac14$ as well.

**Check.** The tetrahedron is the standard simplex scaled by $1$; its centroid is the average of its four vertices, $\frac{(0,0,0)+(1,0,0)+(0,1,0)+(0,0,1)}{4}=(\tfrac14,\tfrac14,\tfrac14)$, matching Step 4.

### Common mistake

Using $0\le z\le1$ and then restricting $x+y\le1$ separately. The upper limit of $z$ depends on $(x,y)$; a constant limit describes a cylinder, not the tetrahedron.
