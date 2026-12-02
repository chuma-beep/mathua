# Green's theorem

## Boundary and interior

Green's theorem equates an integral around a closed curve with an integral over the region it encloses:

\[\oint_C P\,dx + Q\,dy = \iint_R \left(\frac{\partial Q}{\partial x} - \frac{\partial P}{\partial y}\right) dA.\]

The left side is a measurement on the boundary and the right side one on the interior, and the theorem says the two agree when the boundary is traversed counterclockwise.

## Area from a boundary integral

Choosing \(P = 0\) and \(Q = x\) makes the integrand on the right equal 1, so the double integral is just the area of the region and the boundary integral computes it. For a rectangle from the origin to \((4, 3)\) that gives \(4 \times 3 = 12\).

The same idea computes the area of a region whose boundary is easy to parametrise and whose shape is not.

## Orientation

Reversing the direction of travel reverses the sign of the boundary integral, so the counterclockwise convention is part of the statement rather than a detail. For a region with holes the outer boundary is traversed counterclockwise and each inner one clockwise, which keeps the enclosed area positive.

## Theorem (Green)

Let $D$ be a bounded region whose boundary $\partial D$ is a finite union of piecewise smooth simple closed curves, positively oriented, and let $P,Q$ be $C^1$ on $D$. Then
$$\oint_{\partial D}P\,dx+Q\,dy=\iint_D\left(Q_x-P_y\right)dA.$$

## Proof

First take $D=\{(x,y):a\le x\le b,\ \phi(x)\le y\le\psi(x)\}$ (type I). Then
$\iint_D Q_x\,dA=\int_a^b\big(Q(x,\psi(x))-Q(x,\phi(x))\big)dx$, which is exactly $\oint_{\partial D}Q\,dy$ with the vertical sides contributing nothing. Similarly, for a type II region, $\iint_D(-P_y)\,dA=\oint P\,dx$. Splitting a general region into finitely many pieces that are simultaneously type I and II and adding the boundary integrals (interior edges cancel in opposite orientations) gives the result.

## Worked example

Let $D$ be the unit disc and $F=(-y,\;x)$.

**Step 1.** $Q_x=1$, $P_y=-1$, so $Q_x-P_y=2$.

**Step 2.** The double integral is $\iint_D 2\,dA=2\pi$.

**Step 3.** Parametrise the boundary $r(t)=(\cos t,\sin t)$, so $dx=-\sin t\,dt$, $dy=\cos t\,dt$.

**Step 4.** Then $P\,dx+Q\,dy=(-\sin t)(-\sin t)+(\cos t)(\cos t)=1$, and $\int_0^{2\pi}1\,dt=2\pi$.

**Answer.** Both sides equal $2\pi$.

**Check.** They agree, and the value is twice the enclosed area, which is what $F=(-y,x)$ should give.

### Common mistake

Forgetting the positive orientation. With the circle traversed clockwise every sign flips and the integral is $-2\pi$.
