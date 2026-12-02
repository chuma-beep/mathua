# The curl in three dimensions

## Three cross-partial differences

For a field \((P, Q, R)\) in space, the curl is the vector

\[\left(\frac{\partial R}{\partial y} - \frac{\partial Q}{\partial z},\ \frac{\partial P}{\partial z} - \frac{\partial R}{\partial x},\ \frac{\partial Q}{\partial x} - \frac{\partial P}{\partial y}\right).\]

Each component is the planar curl of the field's behaviour in the plane perpendicular to that axis, which is why the formula is cyclic: the \(z\) component is the one from the plane.

## Reading one component

For \((ay, bz, cx)\) the components are \(-b\), \(-c\) and \(-a\). Checking the \(x\) component: the \(y\)-derivative of the third component is zero and the \(z\)-derivative of the second is \(b\), so the component is \(-b\).

The pattern is worth noticing rather than memorising: each component pairs one derivative of a later component against one of an earlier one.

## What the curl measures

The curl at a point is the axis and rate of the local rotation, which is why its direction matters in three dimensions where the planar curl was a single number. A field with zero curl is a gradient, on a simply connected region, and a field with zero divergence is incompressible; a field can have either property without the other.

## Theorem (a gradient field has zero curl)

If $F=\nabla f$ with $f$ twice continuously differentiable, then $\nabla\times F=0$; conversely on a simply connected domain a $C^1$ field with zero curl is a gradient.

## Proof

Compute the first component: $R_y-Q_z=\partial_y\partial_z f-\partial_z\partial_y f=0$ by equality of mixed partials (Clairaut). The other two components vanish for the same reason with the appropriate variable pairs. The converse is the conservative-field theorem proved from Stokes' theorem.

## Worked example

Let $F=(yz,\;xz,\;xy)$ and test whether it is a gradient.

**Step 1.** $R_y-Q_z=x-x=0$.

**Step 2.** $P_z-R_x=y-y=0$.

**Step 3.** $Q_x-P_y=z-z=0$.

**Step 4.** All components vanish, and indeed $F=\nabla(xyz)$.

**Answer.** $\nabla\times F=(0,0,0)$; $F$ is conservative with potential $f=xyz$.

**Check.** The potential was verified by direct differentiation in the previous lesson.

### Common mistake

Concluding "curl zero therefore conservative" without checking the domain. On $\mathbb{R}^3\setminus\{z\text{-axis}\}$ the field $(-y,x,0)/(x^2+y^2)$ has zero curl but circulation $2\pi$ around the axis.
