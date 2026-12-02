# The Laplacian

The Laplacian of a scalar field is the sum of its pure second partial derivatives.

## The sum of second partials

The two-dimensional Laplacian is \(f_{xx}+f_{yy}\), written \(\Delta f\), with a third term \(f_{zz}\) in three dimensions.

Each term differentiates in one variable and holds the others fixed. A value above its surrounding average has a negative Laplacian.

For \(f(x,y)=x^{3}y^{2}\) the second derivatives are \(6xy^{2}\) and \(2x^{3}\), so at \((1,2)\) the sum is 24 plus 2, which is 26.

## The Laplacian in polar coordinates

In polar coordinates the sum becomes \(f_{rr}+\frac{1}{r}f_{r}+\frac{1}{r^{2}}f_{\theta\theta}\).

The middle term carries the curvature of the coordinate lines, so a radial function still has a nonzero Laplacian. For \(f=r^{2}\) the formula gives 2 plus 2, which is 4, matching \(\Delta(x^{2}+y^{2})\).

For \(f=\ln r\) the terms cancel and the Laplacian is zero at every radius.

## A worked computation

Take the upward bowl \(f(x,y)=x^{2}+3y^{2}\), whose second derivatives are 2 and 6.

The Laplacian is their sum, so it is 8 at every point. At \((2,1)\) the value is still 8. The function \(x^{2}-y^{2}\) is harmonic instead, since 2 and -2 cancel.

The Laplacian is the divergence of the gradient, which is why it governs every quantity that spreads out.

## Theorem (the Laplacian in polar coordinates)

For a $C^2$ function $u$ on a domain in the plane,

$$\Delta u = u_{rr} + \frac{1}{r}u_r + \frac{1}{r^2}u_{\theta\theta},$$

where $x = r\cos\theta$ and $y = r\sin\theta$. The operator is rotation invariant: if $R$ is a rotation then $\Delta(u\circ R) = (\Delta u)\circ R$.

## Proof

Apply the chain rule twice. From $x = r\cos\theta$, $y = r\sin\theta$ one gets $r_x = \cos\theta$, $r_y = \sin\theta$, $\theta_x = -\sin\theta/r$, $\theta_y = \cos\theta/r$, and differentiating once more gives $r_{xx} + r_{yy} = 1/r$ and $\theta_{xx} + \theta_{yy} = 0$. Collecting the second derivative terms yields

$$\Delta u = u_{rr}(r_x^2 + r_y^2) + 2u_{r\theta}(r_x\theta_x + r_y\theta_y) + u_{\theta\theta}(\theta_x^2 + \theta_y^2) + u_r(r_{xx}+r_{yy}),$$

and the coefficients simplify to $1$, $0$, $1/r^2$ and $1/r$ respectively. Rotation invariance follows because a rotation is an isometry and the Laplacian is defined from the Euclidean inner product.

## Worked example

Test the formula on $u = r^2$ and on $u = \log r$.

**Step 1.** For $u = r^2$: $u_r = 2r$, $u_{rr} = 2$, $u_\theta = 0$. Then $\Delta u = 2 + \frac{1}{r}(2r) = 4$, matching $\Delta(x^2+y^2) = 4$.

**Step 2.** For $u = \log r$: $u_r = 1/r$, $u_{rr} = -1/r^2$, $u_\theta = 0$. Then $\Delta u = -\frac{1}{r^2} + \frac{1}{r^2} = 0$.

**Answer.** $r^2$ is not harmonic, while $\log r$ is harmonic on the punctured plane.

**Check.** In Cartesian coordinates $\log r = \tfrac12\log(x^2+y^2)$ and a direct computation gives $\frac{y^2-x^2}{2(x^2+y^2)^2} + \frac{x^2-y^2}{2(x^2+y^2)^2} = 0$.

### Common mistake

The middle term $\frac{1}{r}u_r$ is the one most often dropped. Without it $r^2$ would appear harmonic, because $u_{rr} = 2$ and $u_{\theta\theta} = 0$.
