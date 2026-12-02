# Surface measure

Surface measure is the area element on a parametrised surface. It is the length of the cross product of the parameter derivatives times the parameter area element.

## The area element

For r(u,v), the area element is the length of r_u cross r_v du dv. The cross product is normal to the surface. Its length converts parameter area into surface area.

## Area of a graph

For a graph z equal to f(x,y), the area element is the square root of one plus the squared partial derivatives. Integrating it over the domain gives the surface area. The formula is the graph version of the general area element.

## Scaling

Rescaling the parameters changes the cross product and the area element. A linear scaling by c in one direction and d in another multiplies area by c d. The geometric surface area is unchanged when the parametrisation is reparameterised without stretching.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (area element for a graph)

If a surface is the graph $z=g(x,y)$ over a region $D$ with $g$ continuously differentiable, its area is
$$A=\iint_D\sqrt{1+g_x^2+g_y^2}\,dA .$$

## Proof

Parametrise the surface by $\mathbf r(x,y)=(x,y,g(x,y))$. Then
$$\mathbf r_x\times\mathbf r_y=(1,0,g_x)\times(0,1,g_y)=(-g_x,-g_y,1),$$
whose length is $\sqrt{1+g_x^2+g_y^2}$. The area of a small coordinate rectangle is approximately the area of the parallelogram spanned by $\mathbf r_x\Delta x$ and $\mathbf r_y\Delta y$, which is $|\mathbf r_x\times\mathbf r_y|\Delta x\Delta y$. Summing over a partition of $D$ and refining gives the integral, because the approximation error tends to zero uniformly on a compact region where the partials are continuous.

## Worked example

Find the area of the cone $z=\sqrt{x^2+y^2}$ above the disc $x^2+y^2\le1$.

**Step 1.** Compute the partials away from the origin: $g_x=\frac{x}{r}$, $g_y=\frac{y}{r}$ with $r=\sqrt{x^2+y^2}$.

**Step 2.** Then $g_x^2+g_y^2=\frac{x^2+y^2}{r^2}=1$, so the element is $\sqrt{1+1}=\sqrt2$.

**Step 3.** Integrate over the unit disc: $A=\sqrt2\cdot\pi$.

**Answer.** $A=\pi\sqrt2\approx4.4429$.

**Check.** Cut the cone along a generator and unroll it: it becomes a sector of radius $\sqrt2$ (the slant height) with arc length $2\pi$ (the base circumference), so the sector angle is $2\pi/\sqrt2$ and its area is $\tfrac12\cdot(\sqrt2)^2\cdot\frac{2\pi}{\sqrt2}=\pi\sqrt2$. The two computations agree.

### Common mistake

Using $\iint_D 1\,dA=\pi$, the area of the shadow. A tilted surface has more area than its projection; the factor $\sqrt{1+g_x^2+g_y^2}$ is exactly the tilt correction.
