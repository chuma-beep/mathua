# Green functions for the Laplacian

A Green function is the response of a boundary value problem to a unit point source.

## The defining property

The Green function of a region satisfies \(-\Delta G=\delta\) inside and \(G=0\) on the boundary.

The delta is a unit source at one point, so \(G\) is the field that source produces while the boundary stays at zero. The solution of \(-\Delta u=f\) is then \(u(x)=\int G(x,y)f(y)\,dy\).

In the plane a source of strength 4 at the origin gives \(u=-(2/\pi)\ln r\), since the kernel is \(-\frac{1}{2\pi}\ln r\).

## The fundamental solution

On the whole plane the fundamental solution is \(-\frac{1}{2\pi}\ln r\). In space it is \(\frac{1}{4\pi r}\).

Both are singular at the origin and harmonic elsewhere. The constant is fixed by the flux through a small sphere.

For the space kernel the gradient has length \(\frac{1}{4\pi r^{2}}\) while the sphere of radius \(r\) has area \(4\pi r^{2}\), so the product is 1.

## A Green function on a disk

On the unit disk the Green function is the fundamental solution minus a correction that vanishes on the circle.

At the centre the kernel is \(-\frac{1}{2\pi}\ln r\), which at \(r=0.5\) equals 0.1103. The problem \(-\Delta u=1\) has the solution \(u=(1-r^{2})/4\), equal to 0.25 at the centre.

A Green function is the continuous analogue of an inverse matrix.

## Theorem (Green's function for the Dirichlet problem)

Let $\Omega$ be a bounded domain with smooth boundary. The Green's function is

$$G(x,y) = \Phi(x - y) - h_x(y),$$

where $\Phi$ is the fundamental solution and $h_x$ is the harmonic function on $\Omega$ with boundary values $h_x = \Phi(x-\cdot)$ on $\partial\Omega$. Then $G = 0$ on the boundary, $\Delta_y G = \delta_x$, and the solution of $\Delta u = 0$ with $u = f$ on $\partial\Omega$ is

$$u(x) = \int_{\partial\Omega} f(y)\,\partial_{\nu_y}G(x,y)\,dS_y.$$

## Proof

Fix $x \in \Omega$. In $y$ the function $h_x$ is harmonic, so $\Delta_y G = \Delta\Phi(\cdot - x) = \delta_x$. On the boundary $G(x,y) = \Phi(x-y) - \Phi(x-y) = 0$. Apply Green's second identity on $\Omega$ minus a small ball about $x$ to $u$ and $G$: the boundary term on the small ball tends to $u(x)$ by the normalisation of the fundamental solution, and the term on $\partial\Omega$ is $\int f\,\partial_{\nu}G$ because $G$ vanishes there.

## Worked example

On the unit disc, $G(z,\zeta) = \frac{1}{2\pi}\log\left|\frac{z - \zeta}{1 - \bar\zeta z}\right|$. Take boundary data $f \equiv 1$ and evaluate at the centre.

**Step 1.** At $z = 0$ the formula reduces to $G(0,\zeta) = \frac{1}{2\pi}\log|\zeta| = \frac{1}{2\pi}\log 1 = 0$ on the circle, as required.

**Step 2.** The representation gives $u(0) = \int_{\partial\Omega} 1\cdot\partial_\nu G(0,\zeta)\,dS$, which evaluates to the mean of the boundary data by the normalisation of the kernel.

**Answer.** $u(0) = 1$, and by the maximum principle $u \equiv 1$ in the disc.

**Check.** A constant is harmonic and matches the boundary data, and uniqueness forces this to be the answer.

### Common mistake

$G$ is symmetric in its two arguments for the Dirichlet problem, so the normal derivative can be taken in either variable. Taking it in the wrong variable while keeping the boundary data attached to the other one produces a sign error rather than an error of principle.
