# The Jacobian of a linear change of variables

## The determinant

A linear change of variables \(x = au + bv\), \(y = cu + dv\) has a constant matrix of partials, and its determinant

\[\frac{\partial(x,y)}{\partial(u,v)} = ad - bc\]

is the factor by which the transformation multiplies every area. For \(x = 2u + 3v\), \(y = u + 4v\) the determinant is \(8 - 3 = 5\).

## Area scaling

A unit square in the \((u,v)\) plane maps to a parallelogram whose area is the absolute value of the determinant. That is why an integral changes by exactly this factor: \(dx\,dy = \left|ad - bc\right| du\,dv\).

A determinant of zero collapses the plane onto a line, and the change of variables is then not invertible, which is the algebraic statement that a whole dimension of information has been lost.

## Composition

Composing two changes of variables multiplies their Jacobians, because the matrices multiply and the determinant is multiplicative. That property is what lets a change be broken into two simpler ones, which is how polar coordinates are often applied after a translation.

## Theorem (change of variables in the plane)

Let $T(u,v)=(x(u,v),y(u,v))$ be continuously differentiable and one-to-one on the interior of a region $S$, with Jacobian determinant
$$J=\frac{\partial(x,y)}{\partial(u,v)}=x_u y_v-x_v y_u$$
never zero there. If $f$ is continuous on $T(S)$, then
$$\iint_{T(S)} f(x,y)\,dx\,dy=\iint_S f(T(u,v))\,|J(u,v)|\,du\,dv.$$

## Proof

The idea is that $T$ is locally affine: near $(u_0,v_0)$, $T(u,v)\approx T(u_0,v_0)+D T(u_0,v_0)(u-u_0,v-v_0)$. The linear map $DT$ sends a small rectangle of area $\Delta u\,\Delta v$ to a parallelogram of area $|\det DT|\,\Delta u\,\Delta v=|J|\,\Delta u\,\Delta v$. Partition $S$ into small rectangles on which $T$ is within $\varepsilon$ of its affine approximation; the images are small curvilinear parallelograms whose areas differ from $|\det DT|\Delta u\Delta v$ by at most $\varepsilon$ times the area. Summing and letting the mesh go to zero gives the formula, since the two Riemann sums converge to the two integrals.

## Worked example

Let $T(u,v)=\left(\frac{u+v}{2},\frac{u-v}{2}\right)$ and $S=[0,1]\times[0,1]$. Find the area of $T(S)$.

**Step 1.** Compute the Jacobian:
$$x_u=\tfrac12,\quad x_v=\tfrac12,\quad y_u=\tfrac12,\quad y_v=-\tfrac12,\quad J=\tfrac12\cdot(-\tfrac12)-\tfrac12\cdot\tfrac12=-\tfrac12.$$

**Step 2.** Apply the formula with $f=1$:
$$\text{area}=\iint_S |J|\,du\,dv=\tfrac12\cdot 1=\tfrac12.$$

**Answer.** The image has area $\tfrac12$.

**Check.** The vertices of $S$ map to $(0,0)$, $(\tfrac12,\tfrac12)$, $(1,0)$, $(\tfrac12,-\tfrac12)$. These are the vertices of a diamond whose diagonals are both $1$, so its area is $\tfrac12\cdot1\cdot1=\tfrac12$, matching.

### Common mistake

Forgetting the absolute value. With $J=-\tfrac12$ the signed factor is negative; the area is $\int |J|$, never $\int J$, which would give a negative area.
