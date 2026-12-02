# Surface area of a graph

## The area element

For a surface given as \(z = f(x,y)\) above a region in the plane, a small rectangle \(dx\,dy\) in the plane covers a tilted patch whose area is larger by a factor of

\[\sqrt{1 + f_x^2 + f_y^2}.\]

The factor is the length of the cross product of the two tangent vectors, which is why it depends on both partial derivatives: a surface that tilts in two directions stretches in both.

## A tilted plane

For \(z = 2x + 2y\) over a rectangle of sides \(p\) and \(q\), the factor is \(\sqrt{1 + 4 + 4} = 3\), a constant. The area is therefore \(3pq\), three times the area of the rectangle it sits above.

A flat surface with \(f_x = f_y = 0\) gives the factor 1, which recovers the ordinary area, the surface integral over the plane \(z = 0\) is just a double integral.

## When the factor varies

For a curved surface the factor varies from point to point and stays inside the integral. For \(z = x^2\) the factor is \(\sqrt{1 + 4x^2}\), which grows with \(x\), so equal rectangles in the plane cover larger patches as \(x\) grows.

That is the difference between the surface integral and the double integral: the surface integral counts the tilted area, and the double integral counts the shadow.

## Theorem (the area element of a parametrised surface)

For a regular parametrisation $r(u,v)$ the area is
$A=\iint_D|r_u\times r_v|\,du\,dv$, and $|r_u\times r_v|$ is the Jacobian factor of the map.

## Proof

Partition $D$ into small rectangles of side $\Delta u,\Delta v$. The image of one rectangle is
approximately the parallelogram spanned by $r_u\Delta u$ and $r_v\Delta v$, whose area is
$|r_u\times r_v|\Delta u\Delta v$. Summing and passing to the limit gives the integral. Regularity
($r_u\times r_v\ne0$) ensures the linear approximation is nondegenerate.

## Worked example

Find the area of the sphere of radius $R$.

**Step 1.** Parametrise $r(\theta,\phi)=R(\sin\theta\cos\phi,\sin\theta\sin\phi,\cos\theta)$ with
$0\le\theta\le\pi$, $0\le\phi\le2\pi$.

**Step 2.** $r_\theta=R(\cos\theta\cos\phi,\cos\theta\sin\phi,-\sin\theta)$ and
$r_\phi=R\sin\theta(-\sin\phi,\cos\phi,0)$.

**Step 3.** $|r_\theta\times r_\phi|=R^2\sin\theta$, since the cross product has magnitude
$R^2\sin\theta$ and points radially.

**Step 4.** $A=\int_0^{2\pi}\int_0^{\pi}R^2\sin\theta\,d\theta\,d\phi
=2\pi R^2\cdot2$.

**Answer.** $A=4\pi R^2$.

**Check.** For $R=1$ the answer is $4\pi$, and the same surface described by
$z=\pm\sqrt{1-x^2-y^2}$ gives $\iint 2/\sqrt{1-x^2-y^2}\,dA=4\pi$ as well.

### Common mistake

Integrating $|r_u|\,|r_v|$ instead of $|r_u\times r_v|$. The two agree only when the parameter
curves are perpendicular; for the sphere the naive product is $R^2\sin\theta$ too, which is why the
error goes unnoticed there, but for a sheared parametrisation it overcounts.
