# The curl of a planar field

## The cross-partial difference

For a planar field with components \(P\) and \(Q\), the scalar curl is

\[\frac{\partial Q}{\partial x} - \frac{\partial P}{\partial y}.\]

It is a single number at each point in the plane, unlike the vector curl of a field in space, because a plane has only one axis about which a rotation can turn.

## What non-zero curl means

A field with zero curl everywhere on a simply connected region is the gradient of some function. A field with non-zero curl cannot be one, and the value measures how strongly the field turns: for \(\mathbf{F} = (y, x)\) the curl is \(1 - 1 = 0\), a shear that does not turn, while for \(\mathbf{F} = (-y, x)\) the curl is \(1 - (-1) = 2\), the field that circles the origin.

## Curl and circulation

The curl is a density of circulation. Integrating it over a region gives the circulation of the field around that region's boundary, which is Green's theorem, and it is why a small paddle wheel placed in a field with non-zero curl spins.

## Theorem (curl is the circulation density of a field)

Let $F=(P,Q,R)$ be $C^1$ on an open set containing $p$. For a small disc $D_\varepsilon$ in the plane with unit normal $n$ and boundary circle $C_\varepsilon$,
$$\lim_{\varepsilon\to0}\frac{1}{\pi\varepsilon^2}\oint_{C_\varepsilon}F\cdot dr=(\nabla\times F)(p)\cdot n .$$
So the component of the curl along $n$ is the limiting circulation per unit area about the axis $n$.

## Proof

Write the planar case $F=(P,Q,0)$ first. By Green's theorem, $\oint_{C_\varepsilon}P\,dx+Q\,dy=\iint_{D_\varepsilon}(Q_x-P_y)\,dA$. The integrand is continuous at $p$, so its average over the disc tends to $Q_x(p)-P_y(p)$ as $\varepsilon\to0$; divide by the area $\pi\varepsilon^2$. For a general unit normal $n$, rotate coordinates so that $n$ is the third basis vector; the same argument applies in the plane orthogonal to $n$, and the three components reassemble into $(\nabla\times F)\cdot n$ because both sides are rotation-equivariant and agree on the three coordinate normals.

## Worked example

Take $F(x,y,z)=(-y,z,x)$ and $p=(1,0,2)$.

**Step 1.** Identify the components: $P=-y$, $Q=z$, $R=x$.

**Step 2.** First component: $R_y-Q_z=0-1=-1$.

**Step 3.** Second component: $P_z-R_x=0-1=-1$.

**Step 4.** Third component: $Q_x-P_y=0-(-1)=1$.

**Step 5.** Assemble: $\nabla\times F=(-1,-1,1)$, a constant field.

**Answer.** $\nabla\times F(1,0,2)=(-1,-1,1)$.

**Check.** The circulation about the vertical axis through $p$ is positive, as $Q$ increases with $x$ while $P$ decreases with $y$; the sign pattern matches.

### Common mistake

Using $R_x-Q_z$ for the first component. The rule is *later index minus earlier index*: $R_y-Q_z$, $P_z-R_x$, $Q_x-P_y$.
